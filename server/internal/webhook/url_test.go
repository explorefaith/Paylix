package webhook

import "testing"

func TestValidateURLBlocksLocal(t *testing.T) {
	for _, raw := range []string{
		"http://example.com/hook",
		"https://127.0.0.1/hook",
		"https://[::1]/hook",
		"https://localhost/hook",
		"https://169.254.169.254/latest",
		"https://user:pass@example.com/hook",
	} {
		if _, err := ValidateURL(raw, false); err == nil {
			t.Fatalf("unsafe URL accepted: %s", raw)
		}
	}
}

func TestValidateURLAllowsHTTPInDevelopment(t *testing.T) {
	if _, err := ValidateURL("http://8.8.8.8/hook", true); err != nil {
		t.Fatal(err)
	}
}
