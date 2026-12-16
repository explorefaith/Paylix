package httpx

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/netip"
	"strings"
)








func (s *Server) clientIP(r *http.Request) string {
	
	
	
	if s.cfg.ProxySecret != "" {
		header := r.Header.Get("X-SwipPay-Proxy-Secret")
		if subtle.ConstantTimeCompare([]byte(header), []byte(s.cfg.ProxySecret)) == 1 {
			if ip, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-SwipPay-Client-IP"))); err == nil {
				return ip.Unmap().String()
			}
		}
	}
	peer := peerIP(r.RemoteAddr)
	if !peer.IsValid() {
		return r.RemoteAddr
	}
	if !s.isTrustedProxy(peer) {
		return peer.String()
	}
	forwarded := r.Header.Values("X-Forwarded-For")
	if len(forwarded) == 0 {
		return peer.String()
	}
	var parts []string
	for _, value := range forwarded {
		parts = append(parts, strings.Split(value, ",")...)
	}
	last := peer
	for index := len(parts) - 1; index >= 0; index-- {
		ip, err := netip.ParseAddr(strings.TrimSpace(parts[index]))
		if err != nil {
			break
		}
		ip = ip.Unmap()
		last = ip
		if !s.isTrustedProxy(ip) {
			return ip.String()
		}
	}
	return last.String()
}

func (s *Server) isTrustedProxy(ip netip.Addr) bool {
	for _, prefix := range s.cfg.TrustedProxies {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}

func peerIP(remoteAddr string) netip.Addr {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = strings.Trim(remoteAddr, "[]")
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}
	return ip.Unmap()
}
