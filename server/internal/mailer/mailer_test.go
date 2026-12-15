package mailer

import (
	"context"
	"errors"
	"testing"

	"paylix/server/internal/config"
)

// With no relay, a production server cannot deliver recovery mail and says so,
// rather than reporting a success nobody will ever receive.
func TestSendWithoutRelayInProduction(t *testing.T) {
	service := NewService(config.Config{Env: "production"})
	if service.Configured() {
		t.Fatal("a mailer with no relay reported itself as configured")
	}
	if err := service.Send(context.Background(), "someone@example.test", "subject", "body"); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("sending without a relay returned %v, want ErrNotConfigured", err)
	}
}

// In development the same call succeeds by writing the message to the log, which
// is what lets the reset flow be tested without a mailbox.
func TestSendWithoutRelayInDevelopmentLogs(t *testing.T) {
	service := NewService(config.Config{Env: "development"})
	if err := service.Send(context.Background(), "someone@example.test", "subject", "body with link"); err != nil {
		t.Fatalf("development send returned %v", err)
	}
}

// A relay that is configured but unreachable must fail the send rather than
// pretend: the token stays valid and the caller can offer a resend.
func TestSendToUnreachableRelayFails(t *testing.T) {
	service := NewService(config.Config{
		Env:      "production",
		SMTPHost: "127.0.0.1",
		SMTPPort: 1,
		MailFrom: "paylix@example.test",
	})
	if !service.Configured() {
		t.Fatal("a host and sender were not reported as configured")
	}
	if err := service.Send(context.Background(), "someone@example.test", "subject", "body"); err == nil {
		t.Fatal("sending through an unreachable relay reported success")
	}
}

// Header injection: a newline in the recipient or the subject would let a caller
// forge extra headers or a second message.
func TestSendRefusesHeaderInjection(t *testing.T) {
	service := NewService(config.Config{
		Env:      "production",
		SMTPHost: "smtp.example.test",
		SMTPPort: 587,
		MailFrom: "paylix@example.test",
	})
	if err := service.Send(context.Background(), "a@example.test\r\nBcc: victim@example.test", "subject", "body"); err == nil {
		t.Fatal("a recipient with CRLF was accepted")
	}
	if err := service.Send(context.Background(), "a@example.test", "subject\r\nX-Evil: 1", "body"); err == nil {
		t.Fatal("a subject with CRLF was accepted")
	}
}

// MAIL FROM takes an address, not a header value. The documented form of
// PAYLIX_MAIL_FROM has a display name, so the envelope has to be unwrapped.
func TestEnvelopeFromStripsDisplayName(t *testing.T) {
	for input, want := range map[string]string{
		"paylix@example.test":                 "paylix@example.test",
		"Paylix <paylix@example.test>":        "paylix@example.test",
		"  Paylix  < paylix@example.test >  ": "paylix@example.test",
		"Paylix <broken":                      "Paylix <broken",
		"":                                    "",
	} {
		if got := envelopeFrom(input); got != want {
			t.Errorf("envelopeFrom(%q) = %q, want %q", input, got, want)
		}
	}
}

// A body line beginning with a dot must be escaped, or it would end the DATA
// phase early and silently truncate the message.
func TestDotStuff(t *testing.T) {
	got := string(dotStuff([]byte("line one\r\n.hidden\r\nnormal\r\n")))
	want := "line one\r\n..hidden\r\nnormal\r\n"
	if got != want {
		t.Fatalf("dotStuff = %q, want %q", got, want)
	}
}
