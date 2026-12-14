package httpx

import (
	"bytes"
	"crypto/subtle"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"paylix/server/internal/crypto"
	"paylix/server/internal/device"
	"paylix/server/internal/store"
)

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Pragma", "no-cache")
		if s.cfg.CookieSecure {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) cors(next http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, origin := range s.cfg.CORSOrigins {
		allowed[origin] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if !allowed[origin] {
				writeError(w, http.StatusForbidden, "origin is not allowed")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Add("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-CSRF-Token, X-Device-Id, X-Timestamp, X-Nonce, X-Signature")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, recorder.status, time.Since(start).Round(time.Millisecond))
	})
}

func (s *Server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("panic: %v\n%s", recovered, debug.Stack())
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) session(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("paylix_session")
		if err != nil || cookie.Value == "" {
			writeError(w, http.StatusUnauthorized, "sign in required")
			return
		}
		authSession, err := s.store.SessionByToken(r.Context(), crypto.SHA256(cookie.Value))
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusUnauthorized, "sign in required")
				return
			}
			log.Printf("read session: %v", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		state := sessionState{
			ID:                authSession.ID,
			MerchantID:        authSession.MerchantID,
			MemberID:          authSession.MemberID,
			Role:              authSession.Role,
			Email:             authSession.Email,
			CSRF:              authSession.CSRFToken,
			MerchantCreatedAt: authSession.MerchantCreatedAt,
		}
		// Recorded at most every few minutes, so a busy dashboard does not write
		// to the sessions table on every request.
		if err := s.store.TouchSession(r.Context(), authSession.ID, s.clientIP(r), r.UserAgent()); err != nil {
			log.Printf("touch session: %v", err)
		}
		next.ServeHTTP(w, r.WithContext(withSession(r.Context(), state)))
	})
}

func (s *Server) web(next http.Handler) http.Handler {
	return s.session(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			session, _ := sessionFrom(r.Context())
			header := r.Header.Get("X-CSRF-Token")
			if header == "" || subtle.ConstantTimeCompare([]byte(header), []byte(session.CSRF)) != 1 {
				writeError(w, http.StatusForbidden, "CSRF token is missing or invalid")
				return
			}
			origin := r.Header.Get("Origin")
			if origin != "" && !slices.Contains(s.cfg.CORSOrigins, origin) {
				writeError(w, http.StatusForbidden, "origin is not allowed")
				return
			}
		}
		next.ServeHTTP(w, r)
	}))
}

// webSettings is web plus a role check on writes: the merchant profile, API
// keys, the webhook and the team. Every role may read.
func (s *Server) webSettings(next http.Handler) http.Handler {
	return s.web(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			session, _ := sessionFrom(r.Context())
			if !store.CanManageSettings(session.Role) {
				writeError(w, http.StatusForbidden, "your role cannot change settings")
				return
			}
		}
		next.ServeHTTP(w, r)
	}))
}

// webReview is web plus a role check on writes: approving or rejecting a payment,
// resolving a fraud event and lifting a restriction. A viewer cannot do any of
// them, and neither can a role that is somehow unknown.
func (s *Server) webReview(next http.Handler) http.Handler {
	return s.web(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			session, _ := sessionFrom(r.Context())
			if !store.CanReviewPayments(session.Role) {
				writeError(w, http.StatusForbidden, "your role cannot review payments")
				return
			}
		}
		next.ServeHTTP(w, r)
	}))
}

// apiKeyPrefixes are the two key families the API accepts. They are told apart
// by the token itself rather than by a column, because the prefix is what the
// caller and the dashboard both already show.
var apiKeyPrefixes = []string{"plx_", "pk_"}

func (s *Server) apiKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "API key required")
			return
		}
		raw := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if len(raw) < 30 || !hasAPIKeyPrefix(raw) {
			writeError(w, http.StatusUnauthorized, "API key required")
			return
		}
		key, err := s.store.APIKeyByHash(r.Context(), crypto.SHA256(raw))
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusUnauthorized, "API key is invalid or revoked")
				return
			}
			log.Printf("read api key: %v", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		if err := s.store.TouchAPIKey(r.Context(), key.ID); err != nil {
			log.Printf("touch api key: %v", err)
		}
		next.ServeHTTP(w, r.WithContext(withAPIKey(r.Context(), key)))
	})
}

func hasAPIKeyPrefix(raw string) bool {
	for _, prefix := range apiKeyPrefixes {
		if strings.HasPrefix(raw, prefix) {
			return true
		}
	}
	return false
}

// apiKeyScope is apiKey plus the one scope this route needs. A key that is real
// but carries the wrong purpose is refused with 403 rather than 401: the caller
// has a valid key and needs to be told it is the wrong kind, not that it is
// invalid. That is exactly the mistake a shop makes when it puts a `plx_` key in
// a page, or when a server is handed a `pk_` one.
func (s *Server) apiKeyScope(scope string, next http.Handler) http.Handler {
	return s.apiKey(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, _ := apiKeyFrom(r.Context())
		if !key.HasScope(scope) {
			writeError(w, http.StatusForbidden, "this API key is not allowed to use this endpoint")
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func (s *Server) device(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deviceID := r.Header.Get("X-Device-Id")
		timestamp := r.Header.Get("X-Timestamp")
		nonce := r.Header.Get("X-Nonce")
		signature := r.Header.Get("X-Signature")
		if deviceID == "" || !device.ValidTimestamp(timestamp, time.Now()) || !device.ValidNonce(nonce) || signature == "" {
			// The response stays deliberately vague so a caller cannot probe for
			// device ids, but the operator needs to know which check failed: a
			// phone with a wrong clock and a phone signing the wrong path look
			// identical from the app.
			log.Printf("device auth rejected: %s %s device=%q timestamp=%q nonce=%d chars signature=%d chars",
				r.Method, r.URL.Path, deviceID, timestamp, len(nonce), len(signature))
			writeError(w, http.StatusUnauthorized, "device signature is invalid")
			return
		}
		if _, err := uuid.Parse(deviceID); err != nil {
			writeError(w, http.StatusUnauthorized, "device is invalid or revoked")
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxJSONBody))
		if err != nil {
			writeError(w, http.StatusRequestEntityTooLarge, "request body is too large")
			return
		}
		authDevice, err := s.store.DeviceAuthByID(r.Context(), deviceID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusUnauthorized, "device is invalid or revoked")
				return
			}
			log.Printf("read device: %v", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		if authDevice.RevokedAt != nil {
			writeError(w, http.StatusUnauthorized, "device is invalid or revoked")
			return
		}
		if authDevice.PausedAt != nil {
			// Paused by the merchant, not by the phone: say so, because the app
			// otherwise reports it as a connection problem.
			writeError(w, http.StatusForbidden, "this phone is paused; resume it from the dashboard")
			return
		}
		secret, err := s.encryptor.Decrypt(authDevice.SecretEncrypted, []byte("device-secret"))
		if err != nil {
			log.Printf("decrypt device secret: %v", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		message := device.SigningString(r.Method, r.URL.Path, timestamp, nonce, body)
		if !crypto.HMACEqual(signature, secret, []byte(message)) {
			log.Printf("device auth rejected: signature mismatch for device %s on %s %s (signed path must be the one the API sees, not the proxy's)",
				authDevice.ID, r.Method, r.URL.Path)
			writeError(w, http.StatusUnauthorized, "device signature is invalid")
			return
		}
		if err := s.store.UseNonce(r.Context(), authDevice.ID, nonce); err != nil {
			if err == store.ErrConflict {
				writeError(w, http.StatusConflict, "request nonce was already used")
				return
			}
			log.Printf("store nonce: %v", err)
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		if err := s.store.TouchDevice(r.Context(), authDevice.ID); err != nil {
			log.Printf("touch device: %v", err)
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		state := deviceState{ID: authDevice.ID, MerchantID: authDevice.MerchantID, ConfigVersion: authDevice.ConfigVersion}
		next.ServeHTTP(w, r.WithContext(withDevice(r.Context(), state)))
	})
}

func (s *Server) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
