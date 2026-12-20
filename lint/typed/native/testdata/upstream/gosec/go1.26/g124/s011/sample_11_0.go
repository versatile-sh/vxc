package main

import "net/http"

func handler(w http.ResponseWriter, r *http.Request) {
	x := r.TLS == nil
	cookie := &http.Cookie{ //@ diag("G124: http.Cookie missing or has insecure Secure, HttpOnly, or SameSite attribute")
		Name:     "session",
		Value:    "abc123",
		Secure:   true,
		HttpOnly: !x,
		SameSite: http.SameSiteStrictMode,
	}
	http.SetCookie(w, cookie)
}
