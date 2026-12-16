package httpx

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"swippay/server/internal/config"
	"swippay/server/internal/device"
)



func newJSONRequest(method, path string, body []byte) *http.Request {
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	return request
}

func serveTest(srv *Server, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recorder, request)
	return recorder
}



func pairTestDevice(t *testing.T, srv *Server) (string, string) {
	t.Helper()
	cookies := registerMerchant(t, srv)
	headers := map[string]string{"X-CSRF-Token": csrfOf(cookies)}

	created := doJSON(t, srv, "POST", "/v1/devices/pairing", nil,
		requestOptions{cookies: cookies, headers: headers})
	if created.Code != http.StatusCreated {
		t.Fatalf("creating a pairing code returned %d %s", created.Code, created.Body.String())
	}
	var pairing struct {
		Pairing struct {
			Code string `json:"code"`
		} `json:"pairing"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &pairing); err != nil {
		t.Fatal(err)
	}
	if pairing.Pairing.Code == "" {
		t.Fatalf("no pairing code in %s", created.Body.String())
	}

	paired := doJSON(t, srv, "POST", "/v1/pair",
		map[string]string{"code": pairing.Pairing.Code, "device_name": "Age test phone"},
		requestOptions{})
	if paired.Code != http.StatusCreated {
		t.Fatalf("pairing returned %d %s", paired.Code, paired.Body.String())
	}
	var result struct {
		Device struct {
			ID string `json:"id"`
		} `json:"device"`
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(paired.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Device.ID == "" || result.Secret == "" {
		t.Fatalf("pairing response is incomplete: %s", paired.Body.String())
	}
	return result.Device.ID, result.Secret
}



func uploadSigned(t *testing.T, srv *Server, deviceID, secret, receivedAt string) int {
	t.Helper()
	path := "/v1/device/messages"
	payload, err := json.Marshal(map[string]any{
		"provider": "bkash", "sender_id": "bKash",
		"body":        "You have received Tk 100.00 from 01700000000. TrxID TEST123456.",
		"received_at": receivedAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	nonce := strings.ReplaceAll(uuid.NewString(), "-", "")
	message := device.SigningString("POST", path, timestamp, nonce, payload)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))

	request := newJSONRequest("POST", path, payload)
	request.Header.Set("X-Device-Id", deviceID)
	request.Header.Set("X-Timestamp", timestamp)
	request.Header.Set("X-Nonce", nonce)
	request.Header.Set("X-Signature", fmt.Sprintf("%x", mac.Sum(nil)))
	recorder := serveTest(srv, request)
	return recorder.Code
}








func TestDeviceMessageAgeWindow(t *testing.T) {
	srv := newTestServer(t)
	deviceID, secret := pairTestDevice(t, srv)
	now := time.Now().UTC()

	cases := []struct {
		name       string
		receivedAt time.Time
		want       int
	}{
		{"an hour ago", now.Add(-time.Hour), http.StatusUnprocessableEntity},
		{"at the app's 30 day import lookback", now.AddDate(0, 0, -30), http.StatusUnprocessableEntity},
		{"older than the window", now.AddDate(0, 0, -32), http.StatusBadRequest},
		{"in the future", now.Add(10 * time.Minute), http.StatusBadRequest},
	}
	for _, testCase := range cases {
		got := uploadSigned(t, srv, deviceID, secret, testCase.receivedAt.Format(time.RFC3339))
		if got != testCase.want {
			t.Errorf("received_at %s: got %d, want %d", testCase.name, got, testCase.want)
		}
	}
}


func TestDeviceMessageAgeWindowIsConfigurable(t *testing.T) {
	srv := newTestServerWithConfig(t, func(cfg *config.Config) { cfg.MessageMaxAgeDays = 7 })
	deviceID, secret := pairTestDevice(t, srv)
	now := time.Now().UTC()

	if got := uploadSigned(t, srv, deviceID, secret, now.AddDate(0, 0, -2).Format(time.RFC3339)); got != http.StatusUnprocessableEntity {
		t.Errorf("2 days old inside a 7 day window: got %d, want %d", got, http.StatusUnprocessableEntity)
	}
	if got := uploadSigned(t, srv, deviceID, secret, now.AddDate(0, 0, -10).Format(time.RFC3339)); got != http.StatusBadRequest {
		t.Errorf("10 days old outside a 7 day window: got %d, want %d", got, http.StatusBadRequest)
	}
}



func TestMessageMaxAgeFallsBackToTheDefault(t *testing.T) {
	srv := &Server{cfg: config.Config{}}
	if got := srv.messageMaxAge(); got != 31*24*time.Hour {
		t.Fatalf("messageMaxAge() = %v, want 31 days", got)
	}
}
