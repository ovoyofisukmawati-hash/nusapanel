package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

func mfaEncryptionKey() ([]byte, error) {
	raw := strings.TrimSpace(os.Getenv("NUSAPANEL_MFA_ENCRYPTION_KEY"))
	key, err := hex.DecodeString(raw)
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("NUSAPANEL_MFA_ENCRYPTION_KEY must be 64 hex characters")
	}
	return key, nil
}

func encryptMFASecret(key []byte, secret string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil { return "", err }
	gcm, err := cipher.NewGCM(block)
	if err != nil { return "", err }
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil { return "", err }
	sealed := gcm.Seal(nonce, nonce, []byte(secret), []byte("nusapanel-totp-v1"))
	return base64.RawStdEncoding.EncodeToString(sealed), nil
}

func decryptMFASecret(key []byte, encoded string) (string, error) {
	data, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil { return "", err }
	block, err := aes.NewCipher(key)
	if err != nil { return "", err }
	gcm, err := cipher.NewGCM(block)
	if err != nil { return "", err }
	if len(data) < gcm.NonceSize()+gcm.Overhead() { return "", fmt.Errorf("invalid encrypted secret") }
	nonce, ciphertext := data[:gcm.NonceSize()], data[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, []byte("nusapanel-totp-v1"))
	if err != nil { return "", err }
	return string(plain), nil
}

func newTOTPSecret() (string, error) {
	secret := make([]byte, 20)
	if _, err := rand.Read(secret); err != nil { return "", err }
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret), nil
}

func totpCode(secret string, at time.Time) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil { return "", err }
	counter := uint64(at.Unix() / 30)
	var message [8]byte
	for i := 7; i >= 0; i-- { message[i] = byte(counter); counter >>= 8 }
	h := hmac.New(sha1.New, key)
	_, _ = h.Write(message[:])
	digest := h.Sum(nil)
	offset := digest[len(digest)-1] & 0x0f
	binary := (uint32(digest[offset])&0x7f)<<24 | uint32(digest[offset+1])<<16 | uint32(digest[offset+2])<<8 | uint32(digest[offset+3])
	return fmt.Sprintf("%06d", binary%1000000), nil
}

func verifyTOTP(secret, code string, now time.Time) bool {
	if len(code) != 6 { return false }
	if _, err := strconv.Atoi(code); err != nil { return false }
	for _, delta := range []time.Duration{-30 * time.Second, 0, 30 * time.Second} {
		want, err := totpCode(secret, now.Add(delta))
		if err == nil && subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 { return true }
	}
	return false
}

func (s *server) mfaSetup(w http.ResponseWriter, r *http.Request) {
	p, _ := r.Context().Value(authContextKey{}).(principal)
	key, err := mfaEncryptionKey()
	if err != nil { writeError(w, http.StatusServiceUnavailable, "MFA encryption key is not configured"); return }
	secret, err := newTOTPSecret()
	if err != nil { writeError(w, http.StatusInternalServerError, "could not create MFA secret"); return }
	sealed, err := encryptMFASecret(key, secret)
	if err != nil { writeError(w, http.StatusInternalServerError, "could not protect MFA secret"); return }
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if _, err := s.db.ExecContext(ctx, `UPDATE panel_users SET mfa_setup_secret=$1 WHERE id=$2`, sealed, p.UserID); err != nil { writeError(w, http.StatusInternalServerError, "could not save MFA setup"); return }
	issuer := url.QueryEscape("NusaPanel")
	account := url.QueryEscape(fmt.Sprintf("user-%d", p.UserID))
	uri := fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=SHA1&digits=6&period=30", issuer, account, secret, issuer)
	writeJSON(w, http.StatusOK, map[string]string{"secret": secret, "otpauthUrl": uri, "warning": "Secret ditampilkan sekali. Simpan aman dan konfirmasi dengan kode authenticator."})
}

func (s *server) mfaEnable(w http.ResponseWriter, r *http.Request) {
	p, _ := r.Context().Value(authContextKey{}).(principal)
	var input struct { Code string `json:"code"` }
	if err := decodeJSON(w, r, &input, 1024); err != nil { writeError(w,http.StatusBadRequest,"invalid MFA request"); return }
	key, err := mfaEncryptionKey()
	if err != nil { writeError(w,http.StatusServiceUnavailable,"MFA encryption key is not configured"); return }
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second); defer cancel()
	var sealed string
	if err := s.db.QueryRowContext(ctx, `SELECT mfa_setup_secret FROM panel_users WHERE id=$1`, p.UserID).Scan(&sealed); err != nil { writeError(w,http.StatusConflict,"start MFA setup first"); return }
	secret, err := decryptMFASecret(key,sealed)
	if err != nil || !verifyTOTP(secret,input.Code,time.Now()) { writeError(w,http.StatusBadRequest,"invalid authenticator code"); return }
	if _, err := s.db.ExecContext(ctx, `UPDATE panel_users SET mfa_secret=mfa_setup_secret,mfa_setup_secret=NULL,mfa_enabled=true WHERE id=$1`,p.UserID); err != nil { writeError(w,http.StatusInternalServerError,"could not enable MFA"); return }
	writeJSON(w,http.StatusOK,map[string]string{"status":"enabled","note":"MFA aktif. Recovery codes belum tersedia; pertahankan akses authenticator."})
}

func (s *server) mfaDisable(w http.ResponseWriter, r *http.Request) {
	p, _ := r.Context().Value(authContextKey{}).(principal)
	var input struct { Code string `json:"code"` }
	if err := decodeJSON(w,r,&input,1024); err != nil { writeError(w,http.StatusBadRequest,"invalid MFA request"); return }
	key, err := mfaEncryptionKey(); if err != nil { writeError(w,http.StatusServiceUnavailable,"MFA encryption key is not configured"); return }
	ctx,cancel := context.WithTimeout(r.Context(),5*time.Second); defer cancel()
	var sealed string
	if err := s.db.QueryRowContext(ctx,`SELECT mfa_secret FROM panel_users WHERE id=$1 AND mfa_enabled=true`,p.UserID).Scan(&sealed); err != nil { writeError(w,http.StatusConflict,"MFA is not enabled"); return }
	secret,err := decryptMFASecret(key,sealed)
	if err != nil || !verifyTOTP(secret,input.Code,time.Now()) { writeError(w,http.StatusUnauthorized,"invalid authenticator code"); return }
	if _,err := s.db.ExecContext(ctx,`UPDATE panel_users SET mfa_secret=NULL,mfa_setup_secret=NULL,mfa_enabled=false WHERE id=$1`,p.UserID); err != nil { writeError(w,http.StatusInternalServerError,"could not disable MFA"); return }
	_,_ = s.db.ExecContext(ctx,`DELETE FROM panel_sessions WHERE user_id=$1`,p.UserID)
	http.SetCookie(w,&http.Cookie{Name:"nusapanel_session",Value:"",Path:"/api",HttpOnly:true,Secure:s.cookieSecure,SameSite:http.SameSiteStrictMode,MaxAge:-1})
	writeJSON(w,http.StatusOK,map[string]string{"status":"disabled","note":"Semua sesi telah dicabut. Masuk kembali."})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, max int64) error {
	r.Body = http.MaxBytesReader(w,r.Body,max)
	decoder := json.NewDecoder(r.Body); decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil { return err }
	if err := decoder.Decode(&struct{}{}); err != io.EOF { return fmt.Errorf("trailing JSON") }
	return nil
}
