package httpx

import (
	"net/http"
	"time"
)

func (s *Server) setSessionCookies(w http.ResponseWriter, sessionToken, csrfToken string) {
	maxAge := int(s.cfg.SessionTTL.Seconds())
	http.SetCookie(w, &http.Cookie{
		Name: "paylix_session", Value: sessionToken, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name: "paylix_csrf", Value: csrfToken, Path: "/", MaxAge: maxAge,
		HttpOnly: false, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearSessionCookies(w http.ResponseWriter) {
	expires := time.Unix(0, 0)
	for _, name := range []string{"paylix_session", "paylix_csrf"} {
		http.SetCookie(w, &http.Cookie{
			Name: name, Value: "", Path: "/", Expires: expires, MaxAge: -1,
			HttpOnly: name == "paylix_session", Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
		})
	}
}
