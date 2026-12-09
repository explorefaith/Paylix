package webhook

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

var ErrInvalidURL = errors.New("webhook URL is invalid")

func ValidateURL(raw string, allowHTTP bool) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: could not parse", ErrInvalidURL)
	}
	if parsed.User != nil {
		return fmt.Errorf("%w: credentials are not allowed", ErrInvalidURL)
	}
	if parsed.Hostname() == "" {
		return fmt.Errorf("%w: host is required", ErrInvalidURL)
	}
	if parsed.Scheme != "https" && !(allowHTTP && parsed.Scheme == "http") {
		return fmt.Errorf("%w: must use https", ErrInvalidURL)
	}
	if port := parsed.Port(); port != "" && port != "80" && port != "443" {
		return fmt.Errorf("%w: must use port 80 or 443", ErrInvalidURL)
	}
	if err := ensurePublicHost(parsed.Hostname()); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidURL, err)
	}
	return nil
}

func ensurePublicHost(host string) error {
	if ip := net.ParseIP(host); ip != nil {
		if !isPublicIP(ip) {
			return errors.New("webhook URL resolves to a private or loopback address")
		}
		return nil
	}
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return errors.New("webhook host could not be resolved")
	}
	for _, ip := range ips {
		if !isPublicIP(ip) {
			return errors.New("webhook URL resolves to a private or loopback address")
		}
	}
	return nil
}

func isPublicIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return false
	}
	if ip4 := ip.To4(); ip4 != nil {
		if ip4[0] == 0 || ip4[0] == 127 {
			return false
		}
		if ip4[0] == 169 && ip4[1] == 254 {
			return false
		}
	}
	return true
}

func safeDialAddress(addr string) (string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", err
	}
	if strings.EqualFold(host, "localhost") {
		return "", errors.New("private webhook address blocked")
	}
	if ip := net.ParseIP(host); ip != nil {
		if !isPublicIP(ip) {
			return "", errors.New("private webhook address blocked")
		}
		return net.JoinHostPort(ip.String(), port), nil
	}
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return "", errors.New("webhook host could not be resolved")
	}
	for _, ip := range ips {
		if !isPublicIP(ip) {
			return "", errors.New("private webhook address blocked")
		}
	}
	return net.JoinHostPort(ips[0].String(), port), nil
}
