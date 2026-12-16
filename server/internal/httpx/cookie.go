package httpx

import (
	"net/http"
	"time"
)

func (s *Server) setSessionCookies(w http.ResponseWriter, sessionToken, csrfToken string) {
	maxAge := int(s.cfg.SessionTTL.Seconds())
	http.SetCookie(w, &http.Cookie{
		Name: "swippay_session", Value: sessionToken, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name: "swippay_csrf", Value: csrfToken, Path: "/", MaxAge: maxAge,
		HttpOnly: false, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookies(w http.ResponseWriter) {
	expires := time.Unix(0, 0)
	for _, name := range []string{"swippay_session", "swippay_csrf"} {
		http.SetCookie(w, &http.Cookie{
			Name: name, Value: "", Path: "/", Expires: expires, MaxAge: -1,
			HttpOnly: name == "swippay_session", Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
		})
	}
}
