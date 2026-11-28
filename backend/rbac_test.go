package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIKeyRoles(t *testing.T) {
	s := &server{token: "admin-012345678901234567890123456789", viewerToken: "viewer-0123456789012345678901234567"}
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	for _, tc := range []struct {
		name     string
		key      string
		required role
		want     int
	}{
		{"missing key", "", roleViewer, http.StatusUnauthorized},
		{"invalid key", "wrong", roleViewer, http.StatusUnauthorized},
		{"viewer may read", s.viewerToken, roleViewer, http.StatusNoContent},
		{"viewer cannot administer", s.viewerToken, roleAdmin, http.StatusForbidden},
		{"admin may administer", s.token, roleAdmin, http.StatusNoContent},
		{"admin may read", s.token, roleViewer, http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called = false
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.key != "" {
				req.Header.Set("Authorization", "Bearer "+tc.key)
			}
			res := httptest.NewRecorder()
			s.authorized(tc.required, next).ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status = %d, want %d", res.Code, tc.want)
			}
			if called != (tc.want == http.StatusNoContent) {
				t.Fatalf("next called = %v", called)
			}
		})
	}
}
