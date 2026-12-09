package webhook

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

func ValidateURL(raw string, allowHTTP bool) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("webhook URL is invalid")
	}
	if parsed.User != nil || parsed.Hostname() == "" {
		return nil, errors.New("webhook URL must not contain credentials")
	}
	if parsed.Scheme != "https" && !(allowHTTP && parsed.Scheme == "http") {
		return nil, errors.New("webhook URL must use https")
	}
	if port := parsed.Port(); port != "" && port != "80" && port != "443" {
		return nil, errors.New("webhook URL must use port 80 or 443")
	}
	if err := ensurePublicHost(parsed.Hostname()); err != nil {
		return nil, err
	}
	return parsed, nil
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
