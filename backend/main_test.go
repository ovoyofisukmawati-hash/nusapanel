package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSafeName(t *testing.T) {
	cases := []struct {
		name string
		ok   bool
	}{
		{"site_db", true}, {"a12", true}, {"A_db", false}, {"1site", false},
		{"ab", false}, {"site-db", false}, {"site db", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := safeName.MatchString(tc.name); got != tc.ok {
				t.Fatalf("safeName.MatchString(%q) = %v, want %v", tc.name, got, tc.ok)
			}
		})
	}
}

func TestQuoteHelpers(t *testing.T) {
	if got, want := quoteIdentifier(`a"b`), `"a""b"`; got != want {
		t.Fatalf("quoteIdentifier() = %q, want %q", got, want)
	}
	if got, want := quoteLiteral(`a'b`), `'a''b'`; got != want {
		t.Fatalf("quoteLiteral() = %q, want %q", got, want)
	}
}

func TestStoredNameValidation(t *testing.T) {
	for _, name := range []string{"Abcdefghijklmnopqrstuvwx.txt", "Abcdefghijklmnopqrstuvwx"} {
		if !safeStoredName.MatchString(name) {
			t.Errorf("expected stored name %q to be accepted", name)
		}
	}
	for _, name := range []string{"../Abcdefghijklmnopqrstuvwx", "short.txt", "Abcdefghijklmnopqrstuvwx.bad-extension"} {
		if safeStoredName.MatchString(name) {
			t.Errorf("expected stored name %q to be rejected", name)
		}
	}
}

func TestAuthorization(t *testing.T) {
	s := &server{token: "01234567890123456789012345678901"}
	called := false
	handler := s.authorized(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		name   string
		header string
		status int
	}{
		{"missing", "", http.StatusUnauthorized},
		{"wrong scheme", "Basic token", http.StatusUnauthorized},
		{"wrong token", "Bearer wrong", http.StatusUnauthorized},
		{"valid", "Bearer 01234567890123456789012345678901", http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called = false
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tc.header)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("status = %d, want %d", res.Code, tc.status)
			}
			if called != (tc.status == http.StatusNoContent) {
				t.Fatalf("protected handler called = %v", called)
			}
		})
	}
}
