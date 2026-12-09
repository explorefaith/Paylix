package auth

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

var emailPattern = regexp.MustCompile(`^[a-z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)

func NormalizeEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func ValidateEmail(value string) error {
	if len(value) > 254 || !emailPattern.MatchString(value) {
		return errors.New("enter a valid email address")
	}
	return nil
}

func ValidatePassword(value string) error {
	length := utf8.RuneCountInString(value)
	if length < 12 {
		return errors.New("password must be at least 12 characters")
	}
	if len(value) > 256 {
		return errors.New("password must be 256 bytes or fewer")
	}
	for _, r := range value {
		if r < 32 && r != '\t' {
			return errors.New("password must not contain control characters")
		}
	}
	return nil
}

func ValidateDeviceName(value string) error {
	trimmed := strings.TrimSpace(value)
	length := utf8.RuneCountInString(trimmed)
	if length < 1 || length > 60 {
		return errors.New("device name must be 1 to 60 characters")
	}
	return nil
}
