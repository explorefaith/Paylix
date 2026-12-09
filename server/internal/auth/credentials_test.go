package auth

import "testing"

func TestValidateEmail(t *testing.T) {
	for _, email := range []string{"seller@example.com", "a+tag@shop.co.uk"} {
		if err := ValidateEmail(NormalizeEmail(email)); err != nil {
			t.Fatalf("%s rejected: %v", email, err)
		}
	}
	for _, email := range []string{"", "not-an-email", "a@b", "a b@example.com"} {
		if err := ValidateEmail(NormalizeEmail(email)); err == nil {
			t.Fatalf("%s accepted", email)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("twelve chars here"); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePassword("short"); err == nil {
		t.Fatal("short password accepted")
	}
}
