package httpapi

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type claims struct {
	UserID  string `json:"sub"`
	Expires int64  `json:"exp"`
	Issued  int64  `json:"iat"`
}

var accessHeader = base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))

func signAccess(userID, secret string, ttl time.Duration) (string, error) {
	now := time.Now()
	b, _ := json.Marshal(claims{UserID: userID, Issued: now.Unix(), Expires: now.Add(ttl).Unix()})
	payload := base64.RawURLEncoding.EncodeToString(b)
	unsigned := accessHeader + "." + payload
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(unsigned))
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}
func verifyAccess(token, secret string) (string, error) {
	if len(token) > 1024 || len(secret) < 32 {
		return "", errors.New("invalid token")
	}
	p := strings.Split(token, ".")
	if len(p) != 3 || p[0] != accessHeader {
		return "", errors.New("invalid token")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(p[0] + "." + p[1]))
	sig, e := base64.RawURLEncoding.DecodeString(p[2])
	if e != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return "", errors.New("invalid signature")
	}
	raw, e := base64.RawURLEncoding.DecodeString(p[1])
	if e != nil {
		return "", e
	}
	var c claims
	now := time.Now().Unix()
	if json.Unmarshal(raw, &c) != nil || c.UserID == "" || now >= c.Expires || c.Issued <= 0 ||
		c.Issued > now+30 || c.Expires <= c.Issued {
		return "", errors.New("expired token")
	}
	if _, e = uuid.Parse(c.UserID); e != nil {
		return "", e
	}
	return c.UserID, nil
}
func newRefreshToken() (string, error) {
	b := make([]byte, 48)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func hashToken(s string) string { h := sha256.Sum256([]byte(s)); return fmt.Sprintf("%x", h[:]) }
