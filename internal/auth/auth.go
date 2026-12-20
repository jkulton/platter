package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"log"
	"net/http"
)

// SameStrings reports whether s1 and s2 are equal. Both are hashed before a
// constant-time comparison, so the time taken does not reveal their lengths.
func SameStrings(s1, s2 string) bool {
	h1 := sha256.Sum256([]byte(s1))
	h2 := sha256.Sum256([]byte(s2))
	return subtle.ConstantTimeCompare(h1[:], h2[:]) == 1
}

// AuthMiddleware implements basic auth for HTTP routes
func AuthMiddleware(next http.Handler, auth string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth != "" {
			username, password, ok := r.BasicAuth()

			if !ok || !SameStrings(auth, username+":"+password) {
				log.Printf("Unauthorized request from %s for %q", r.RemoteAddr, r.URL.Path)
				// Without this header browsers show the error instead of a login prompt.
				w.Header().Set("WWW-Authenticate", `Basic realm="platter", charset="UTF-8"`)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
