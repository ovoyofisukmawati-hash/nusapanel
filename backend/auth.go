package main

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type role string

const (
	roleAdmin  role = "admin"
	roleViewer role = "viewer"
)

type authContextKey struct{}
type principal struct {
	Role        role
	UserID      int64
	SessionHash []byte
	CSRFHash    []byte
	IsSession   bool
}

var loginAttempts = newLoginLimiter(10, 15*time.Minute)

func (s *server) initializeAuth(ctx context.Context, email, password string) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS panel_users (id BIGSERIAL PRIMARY KEY, email TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL, role TEXT NOT NULL CHECK (role IN ('admin','viewer')), created_at TIMESTAMPTZ NOT NULL DEFAULT now())`,
		`CREATE TABLE IF NOT EXISTS panel_sessions (token_hash BYTEA PRIMARY KEY, user_id BIGINT NOT NULL REFERENCES panel_users(id) ON DELETE CASCADE, csrf_hash BYTEA NOT NULL, expires_at TIMESTAMPTZ NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now())`,
		`CREATE INDEX IF NOT EXISTS panel_sessions_expiry_idx ON panel_sessions (expires_at)`,
		`ALTER TABLE panel_users ADD COLUMN IF NOT EXISTS mfa_secret TEXT`,
		`ALTER TABLE panel_users ADD COLUMN IF NOT EXISTS mfa_setup_secret TEXT`,
		`ALTER TABLE panel_users ADD COLUMN IF NOT EXISTS mfa_enabled BOOLEAN NOT NULL DEFAULT false`,
	}
	for _, statement := range statements {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	if email == "" {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO panel_users (email,password_hash,role) VALUES ($1,$2,'admin') ON CONFLICT (email) DO NOTHING`, email, string(hash))
	return err
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	if !loginAttempts.Allow(remoteAddress(r.RemoteAddr), time.Now()) {
		w.Header().Set("Retry-After", "900")
		writeError(w, http.StatusTooManyRequests, "too many login attempts; try again later")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		MFA      string `json:"mfaCode"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid login request")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid login request")
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if _, err := mail.ParseAddress(email); err != nil || len(input.Password) == 0 || len(input.Password) > 1024 {
		writeError(w, http.StatusUnauthorized, "email, password, or MFA code is incorrect")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var userID int64
	var passwordHash string
	var userRole string
	var mfaSecret sql.NullString
	var mfaEnabled bool
	err := s.db.QueryRowContext(ctx, `SELECT id,password_hash,role,mfa_secret,mfa_enabled FROM panel_users WHERE email=$1`, email).Scan(&userID, &passwordHash, &userRole, &mfaSecret, &mfaEnabled)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "email, password, or MFA code is incorrect")
		return
	}
	if mfaEnabled {
		key, keyErr := mfaEncryptionKey()
		secret, decryptErr := decryptMFASecret(key, mfaSecret.String)
		if keyErr != nil || decryptErr != nil || !verifyTOTP(secret, input.MFA, time.Now()) {
			writeError(w, http.StatusUnauthorized, "email, password, or MFA code is incorrect")
			return
		}
	}
	s.createSession(w, r, ctx, userID, userRole)
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	p, _ := r.Context().Value(authContextKey{}).(principal)
	if p.IsSession {
		_, _ = s.db.ExecContext(r.Context(), `DELETE FROM panel_sessions WHERE token_hash=$1`, p.SessionHash)
	}
	http.SetCookie(w, &http.Cookie{Name: "nusapanel_session", Value: "", Path: "/api", HttpOnly: true, Secure: s.cookieSecure, SameSite: http.SameSiteStrictMode, MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) rotateSession(w http.ResponseWriter, r *http.Request) {
	p, ok := r.Context().Value(authContextKey{}).(principal)
	if !ok || !p.IsSession {
		writeError(w, http.StatusBadRequest, "session authentication is required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not rotate session")
		return
	}
	defer tx.Rollback()
	var userRole string
	if err := tx.QueryRowContext(ctx, `SELECT role FROM panel_users WHERE id=$1`, p.UserID).Scan(&userRole); err != nil {
		writeError(w, http.StatusUnauthorized, "session is no longer valid")
		return
	}
	session, err := randomString(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not rotate session")
		return
	}
	csrf, err := randomString(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not rotate session")
		return
	}
	expires := time.Now().Add(sessionLifetime)
	if _, err = tx.ExecContext(ctx, `DELETE FROM panel_sessions WHERE token_hash=$1`, p.SessionHash); err != nil {
		writeError(w, http.StatusInternalServerError, "could not rotate session")
		return
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO panel_sessions (token_hash,user_id,csrf_hash,expires_at) VALUES ($1,$2,$3,$4)`, tokenHash(session), p.UserID, tokenHash(csrf), expires); err != nil {
		writeError(w, http.StatusInternalServerError, "could not rotate session")
		return
	}
	if err = tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not rotate session")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "nusapanel_session", Value: session, Path: "/api", HttpOnly: true, Secure: s.cookieSecure, SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: int(sessionLifetime.Seconds())})
	writeJSON(w, http.StatusOK, map[string]string{"role": userRole, "csrfToken": csrf})
}

func (s *server) createSession(w http.ResponseWriter, r *http.Request, ctx context.Context, userID int64, userRole string) {
	session, err := randomString(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	csrf, err := randomString(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	expires := time.Now().Add(sessionLifetime)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO panel_sessions (token_hash,user_id,csrf_hash,expires_at) VALUES ($1,$2,$3,$4)`, tokenHash(session), userID, tokenHash(csrf), expires); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "nusapanel_session", Value: session, Path: "/api", HttpOnly: true, Secure: s.cookieSecure, SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: int(sessionLifetime.Seconds())})
	writeJSON(w, http.StatusOK, map[string]string{"role": userRole, "csrfToken": csrf})
}

func (s *server) me(w http.ResponseWriter, r *http.Request) {
	p, _ := r.Context().Value(authContextKey{}).(principal)
	writeJSON(w, http.StatusOK, map[string]string{"role": string(p.Role), "mfa": "use MFA settings endpoint"})
}

func (s *server) authorized(required role, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.authenticate(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		if required == roleAdmin && p.Role != roleAdmin {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient role"})
			return
		}
		if p.IsSession && r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			provided := r.Header.Get("X-CSRF-Token")
			if len(provided) == 0 || subtle.ConstantTimeCompare(tokenHash(provided), p.CSRFHash) != 1 {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "csrf validation failed"})
				return
			}
		}
		r = r.WithContext(context.WithValue(r.Context(), authContextKey{}, p))
		next.ServeHTTP(w, r)
	})
}

func (s *server) authenticate(r *http.Request) (principal, bool) {
	header := r.Header.Get("Authorization")
	if strings.HasPrefix(header, "Bearer ") {
		provided := strings.TrimPrefix(header, "Bearer ")
		if s.token != "" && subtle.ConstantTimeCompare([]byte(provided), []byte(s.token)) == 1 {
			return principal{Role: roleAdmin}, true
		}
		if s.viewerToken != "" && subtle.ConstantTimeCompare([]byte(provided), []byte(s.viewerToken)) == 1 {
			return principal{Role: roleViewer}, true
		}
	}
	cookie, err := r.Cookie("nusapanel_session")
	if err != nil || cookie.Value == "" {
		return principal{}, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	var p principal
	err = s.db.QueryRowContext(ctx, `SELECT u.role,s.user_id,s.token_hash,s.csrf_hash FROM panel_sessions s JOIN panel_users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.expires_at>now()`, tokenHash(cookie.Value)).Scan(&p.Role, &p.UserID, &p.SessionHash, &p.CSRFHash)
	if err != nil {
		return principal{}, false
	}
	p.IsSession = true
	return p, true
}

var _ = sql.ErrNoRows
