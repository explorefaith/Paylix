// Package mailer sends the account-recovery mail: proving an inbox, and
// letting its owner back in after a forgotten password.
//
// There was no mailer in this project at all, so every recovery-shaped feature
// (team invites included) shared a code by hand. This is the one place that
// changes. It speaks plain SMTP with the standard library — any relay works,
// including the operator's own mailbox — and it is deliberately boring: one
// message type, one recipient, a timeout, and no queue. Recovery mail is rare
// and latency-tolerant; a queue would be machinery for a problem this size
// does not have.
package mailer

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/smtp"
	"strings"
	"time"

	"paylix/server/internal/config"
)

// Sender is the one outbound capability the API needs. Handlers depend on this
// interface so tests can capture mail instead of talking to a relay.
type Sender interface {
	Send(ctx context.Context, to, subject, text string) error
}

// ErrNotConfigured is returned when no relay was set up. Callers treat it as
// "the token exists but cannot travel" rather than as a request failure, because
// a forgot-password answer must not change based on mail configuration.
var ErrNotConfigured = errors.New("mail relay is not configured")

const sendTimeout = 10 * time.Second

// Service sends through a configured SMTP relay.
type Service struct {
	cfg config.Config
}

// NewService builds the sender. When no relay is configured it still returns a
// usable Service whose Send reports ErrNotConfigured (and logs the message in
// development, so the flow can be tested without a relay).
func NewService(cfg config.Config) *Service {
	return &Service{cfg: cfg}
}

func (s *Service) Configured() bool {
	return s.cfg.SMTPConfigured() || s.cfg.MailRelayConfigured()
}

// Send delivers one plain-text message. The context bounds the whole exchange;
// a relay that stalls fails the send rather than holding the HTTP request.
func (s *Service) Send(ctx context.Context, to, subject, text string) error {
	if !s.Configured() {
		if s.cfg.Env != "production" {
			// Development has nowhere to deliver to, and a link that only exists
			// in a log is exactly what a developer needs to test the flow.
			log.Printf("mail (not configured, dev only) to=%s subject=%q body:\n%s", to, subject, text)
			return nil
		}
		return ErrNotConfigured
	}
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return errors.New("invalid recipient or subject")
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	result := make(chan error, 1)
	go func() {
		if s.cfg.MailRelayConfigured() {
			result <- s.sendRelay(ctx, to, subject, text)
			return
		}
		result <- s.sendSMTP(to, subject, text)
	}()
	select {
	case <-ctx.Done():
		return fmt.Errorf("send mail: %w", ctx.Err())
	case err := <-result:
		return err
	}
}

// sendRelay posts the message to the HTTPS mail relay (the Vercel route). The
// API host may block outbound SMTP ports, so this is the path that still works
// there; direct SMTP remains for hosts that allow it.
func (s *Service) sendRelay(ctx context.Context, to, subject, text string) error {
	payload, err := json.Marshal(struct {
		To      string `json:"to"`
		Subject string `json:"subject"`
		Text    string `json:"text"`
	}{To: to, Subject: subject, Text: text})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.MailRelayURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.MailRelaySecret)
	resp, err := (&http.Client{Timeout: sendTimeout}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return fmt.Errorf("mail relay answered %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
	return nil
}

func (s *Service) sendSMTP(to, subject, text string) error {
	host := s.cfg.SMTPHost
	port := s.cfg.SMTPPort
	addr := net.JoinHostPort(host, fmt.Sprint(port))

	from := s.cfg.MailFrom
	message := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
		from, to, subject, text)

	var auth smtp.Auth
	if s.cfg.SMTPUsername != "" {
		auth = smtp.PlainAuth("", s.cfg.SMTPUsername, s.cfg.SMTPPassword, host)
	}

	// Port 465 is implicit TLS; everything else negotiates STARTTLS when offered,
	// and refuses to send credentials over a plaintext connection. A relay that
	// cannot do either is not a relay to send password-reset mail through.
	if port == 465 {
		tlsConfig := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return err
		}
		client, err := smtp.NewClient(conn, host)
		if err != nil {
			conn.Close()
			return err
		}
		defer client.Close()
		if auth != nil {
			if err := client.Auth(auth); err != nil {
				return err
			}
		}
		return sendVia(client, from, to, []byte(message))
	}

	client, err := smtp.Dial(addr)
	if err != nil {
		return err
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	} else if auth != nil {
		// Never present a password on a connection that is not encrypted.
		return errors.New("mail relay does not offer STARTTLS; refusing to send credentials in cleartext")
	}
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	return sendVia(client, from, to, []byte(message))
}

// envelopeFrom is the bare address for MAIL FROM. SMTP does not accept a display
// name there, but PAYLIX_MAIL_FROM is written as `SwipPay <paylix@example.com>`
// (the setup docs show exactly that) so the From header can carry a name.
// Passing that string to MAIL FROM would send `MAIL FROM:<SwipPay <...>>`, which
// a relay rejects as malformed.
func envelopeFrom(from string) string {
	from = strings.TrimSpace(from)
	if open := strings.LastIndex(from, "<"); open >= 0 {
		if close := strings.Index(from[open:], ">"); close > 0 {
			if address := strings.TrimSpace(from[open+1 : open+close]); address != "" {
				return address
			}
		}
	}
	return from
}

func sendVia(client *smtp.Client, from, to string, message []byte) error {
	if err := client.Mail(envelopeFrom(from)); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	// textproto dot-stuffing: a body line starting with "." would otherwise end
	// the DATA phase early. smtp's writer does not do this for us.
	if _, err := writer.Write(dotStuff(message)); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

// dotStuff escapes lines beginning with a dot, as RFC 5321 requires for DATA.
func dotStuff(message []byte) []byte {
	text := string(message)
	lines := strings.SplitAfter(text, "\n")
	var b strings.Builder
	for _, line := range lines {
		if strings.HasPrefix(line, ".") {
			b.WriteByte('.')
		}
		b.WriteString(line)
	}
	return []byte(b.String())
}
