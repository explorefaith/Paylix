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




func TestValidateURLBlocksReservedRanges(t *testing.T) {
	for _, raw := range []string{
		"https://100.64.0.1/hook", 
		"https://100.127.255.254/hook",
		"https://192.0.0.1/hook",  
		"https://192.0.2.5/hook",  
		"https://198.18.0.1/hook", 
		"https://198.19.255.254/hook",
		"https://198.51.100.7/hook", 
		"https://203.0.113.9/hook",  
		"https://240.0.0.1/hook",    
		"https://255.255.255.255/hook",
		"https://0.0.0.0/hook",
		"https://[2001:db8::1]/hook", 
		"https://[fc00::1]/hook",     
		"https://[fe80::1]/hook",     
	} {
		if err := ValidateURL(raw, false); err == nil {
			t.Errorf("reserved address accepted: %s", raw)
		}
	}
}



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
