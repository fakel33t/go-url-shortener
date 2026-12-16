package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

const CookieName = "user_id"
const secretKey = "super-secret-key" // Учебный ключ, не для production.
var ErrMalformed = errors.New("malformed user cookie")
var ErrSignature = errors.New("invalid cookie signature")

func signature(id string) []byte {
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(id))
	return h.Sum(nil)
}

func Sign(id string) string { return id + ":" + hex.EncodeToString(signature(id)) }

func Verify(value string) (string, error) {
	id, sig, ok := strings.Cut(value, ":")
	if !ok || id == "" || sig == "" || strings.Contains(sig, ":") {
		return "", ErrMalformed
	}
	actual, err := hex.DecodeString(sig)
	if err != nil || !hmac.Equal(signature(id), actual) {
		return "", ErrSignature
	}
	return id, nil
}

func NewUser(w http.ResponseWriter) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b[:])
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: Sign(id), Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return id, nil
}
