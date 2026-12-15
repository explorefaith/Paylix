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
		if err := ValidateURL(raw, false); err == nil {
			t.Fatalf("unsafe URL accepted: %s", raw)
		}
	}
}

func TestValidateURLAllowsHTTPInDevelopment(t *testing.T) {
	if err := ValidateURL("http://8.8.8.8/hook", true); err != nil {
		t.Fatal(err)
	}
}

// The ranges a denylist of "obviously internal" addresses used to let through.
// Each of these is either a private network in disguise or a reserved range that
// some network routes, so a webhook must not be able to reach any of them.
func TestValidateURLBlocksReservedRanges(t *testing.T) {
	for _, raw := range []string{
		"https://100.64.0.1/hook", // carrier-grade NAT, where proxies live
		"https://100.127.255.254/hook",
		"https://192.0.0.1/hook",  // IETF protocol assignments
		"https://192.0.2.5/hook",  // documentation
		"https://198.18.0.1/hook", // benchmarking
		"https://198.19.255.254/hook",
		"https://198.51.100.7/hook", // documentation
		"https://203.0.113.9/hook",  // documentation
		"https://240.0.0.1/hook",    // reserved
		"https://255.255.255.255/hook",
		"https://0.0.0.0/hook",
		"https://[2001:db8::1]/hook", // documentation
		"https://[fc00::1]/hook",     // unique local
		"https://[fe80::1]/hook",     // link local
	} {
		if err := ValidateURL(raw, false); err == nil {
			t.Errorf("reserved address accepted: %s", raw)
		}
	}
}

// A genuinely public address still works, so the hardening above did not turn
// into "no webhooks at all".
func TestValidateURLAllowsPublicAddresses(t *testing.T) {
	for _, raw := range []string{
		"https://8.8.8.8/hook",
		"https://1.1.1.1:443/hook",
		"https://[2606:4700:4700::1111]/hook",
	} {
		if err := ValidateURL(raw, false); err != nil {
			t.Errorf("public address refused: %s: %v", raw, err)
		}
	}
}

// safeDialAddress is the second check, applied at dial time to the address the
// resolver actually returned.
func TestSafeDialAddressBlocksReservedRanges(t *testing.T) {
	for _, addr := range []string{
		"100.64.0.1:443",
		"192.0.2.5:443",
		"198.18.0.1:443",
		"203.0.113.9:443",
		"240.0.0.1:443",
		"localhost:443",
	} {
		if _, err := safeDialAddress(addr); err == nil {
			t.Errorf("reserved dial address accepted: %s", addr)
		}
	}
}
