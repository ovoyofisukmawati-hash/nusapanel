package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const maxUpload = 25 << 20

var (
	safeName       = regexp.MustCompile(`^[a-z][a-z0-9_]{2,39}$`)
	safeStoredName = regexp.MustCompile(`^[A-Za-z0-9_-]{24}(?:\.[A-Za-z0-9]{1,10})?$`)
	safeExtension  = regexp.MustCompile(`^\.[A-Za-z0-9]{1,10}$`)
)

type server struct {
	token   string
	db      *sql.DB
	uploads string
}

type fileInfo struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

func main() {
	token := os.Getenv("NUSAPANEL_API_TOKEN")
	dsn := os.Getenv("DATABASE_URL")
	if len(token) < 32 || dsn == "" {
		log.Fatal("NUSAPANEL_API_TOKEN (min 32 chars) and DATABASE_URL must be set")
	}
	uploads := os.Getenv("UPLOAD_DIR")
	if uploads == "" {
		uploads = "/data/uploads"
	}
	if err := os.MkdirAll(uploads, 0700); err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	err = db.PingContext(ctx)
	cancel()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	s := &server{token: token, db: db, uploads: uploads}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)
	mux.Handle("GET /api/files", s.authorized(http.HandlerFunc(s.listFiles)))
	mux.Handle("POST /api/files", s.authorized(http.HandlerFunc(s.uploadFile)))
	mux.Handle("GET /api/files/{name}", s.authorized(http.HandlerFunc(s.downloadFile)))
	mux.Handle("POST /api/databases", s.authorized(http.HandlerFunc(s.createDatabase)))

	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       35 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	shutdownCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-shutdownCtx.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(ctx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}()

	log.Printf("NusaPanel API listening on %s", httpServer.Addr)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (s *server) authorized(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) || subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(header, prefix)), []byte(s.token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.PingContext(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) listFiles(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(s.uploads)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read upload storage")
		return
	}
	files := make([]fileInfo, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !safeStoredName.MatchString(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err == nil && info.Mode().IsRegular() {
			files = append(files, fileInfo{Name: entry.Name(), Size: info.Size()})
		}
	}
	writeJSON(w, http.StatusOK, files)
}

func (s *server) uploadFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+(1<<20))
	if err := r.ParseMultipartForm(maxUpload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid upload or request exceeds the 25 MiB limit")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "multipart field 'file' is required")
		return
	}
	defer file.Close()
	if header.Size > maxUpload {
		writeError(w, http.StatusRequestEntityTooLarge, "file exceeds the 25 MiB limit")
		return
	}
	id, err := randomString(18)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not generate stored filename")
		return
	}
	ext := filepath.Ext(header.Filename)
	if !safeExtension.MatchString(ext) {
		ext = ""
	}
	stored := id + strings.ToLower(ext)
	path := filepath.Join(s.uploads, stored)
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not store file")
		return
	}
	written, copyErr := io.Copy(out, io.LimitReader(file, maxUpload+1))
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil || written > maxUpload {
		_ = os.Remove(path)
		writeError(w, http.StatusRequestEntityTooLarge, "file could not be stored or exceeds the 25 MiB limit")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"name": stored, "size": written})
}

func (s *server) downloadFile(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !safeStoredName.MatchString(name) {
		writeError(w, http.StatusBadRequest, "invalid filename")
		return
	}
	f, err := os.Open(filepath.Join(s.uploads, name))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "file not found")
		} else {
			writeError(w, http.StatusInternalServerError, "could not open file")
		}
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	_, _ = io.Copy(w, f)
}

func (s *server) createDatabase(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var input struct {
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "expected JSON with a database name")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "request must contain one JSON object")
		return
	}
	if !safeName.MatchString(input.Name) {
		writeError(w, http.StatusBadRequest, "name must be 3–40 lowercase letters, digits, or underscores and start with a letter")
		return
	}
	role := input.Name + "_user"
	password, err := randomString(24)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not generate database password")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	// PostgreSQL does not allow bind parameters in CREATE ROLE utility statements.
	// The password is generated by crypto/rand and escaped as a SQL literal.
	roleSQL := `CREATE ROLE ` + quoteIdentifier(role) + ` LOGIN PASSWORD ` + quoteLiteral(password)
	if _, err := s.db.ExecContext(ctx, roleSQL); err != nil {
		log.Printf("create database role failed: %v", err)
		writeError(w, http.StatusConflict, "could not create database role; the name may already be in use")
		return
	}
	if _, err := s.db.ExecContext(ctx, `CREATE DATABASE `+quoteIdentifier(input.Name)+` OWNER `+quoteIdentifier(role)); err != nil {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, _ = s.db.ExecContext(cleanupCtx, `DROP ROLE `+quoteIdentifier(role))
		cleanupCancel()
		log.Printf("create database failed: %v", err)
		writeError(w, http.StatusConflict, "could not create database; the name may already be in use")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"database": input.Name, "username": role, "password": password})
}

func quoteIdentifier(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }
func quoteLiteral(value string) string    { return `'` + strings.ReplaceAll(value, `'`, `''`) + `'` }

func randomString(size int) (string, error) {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
