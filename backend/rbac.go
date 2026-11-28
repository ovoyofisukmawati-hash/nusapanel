package main

import (
	"context"
	"crypto/subtle"
	"net/http"
)

type role string

const (
	roleAdmin  role = "admin"
	roleViewer role = "viewer"
)

type roleContextKey struct{}

// authorized implements a minimal two-tier API-key policy. It is not user,
// tenant, or session authentication and is not suitable as production RBAC.
func (s *server) authorized(required role, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		const prefix = "Bearer "
		if len(header) <= len(prefix) || header[:len(prefix)] != prefix {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		provided := header[len(prefix):]
		actual := role("")
		if subtle.ConstantTimeCompare([]byte(provided), []byte(s.token)) == 1 {
			actual = roleAdmin
		} else if s.viewerToken != "" && subtle.ConstantTimeCompare([]byte(provided), []byte(s.viewerToken)) == 1 {
			actual = roleViewer
		}
		if actual == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		if required == roleAdmin && actual != roleAdmin {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient role"})
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), roleContextKey{}, actual))
		next.ServeHTTP(w, r)
	})
}

func (s *server) me(w http.ResponseWriter, r *http.Request) {
	actual, _ := r.Context().Value(roleContextKey{}).(role)
	writeJSON(w, http.StatusOK, map[string]string{"role": string(actual)})
}
