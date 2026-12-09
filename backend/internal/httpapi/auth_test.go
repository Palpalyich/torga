package httpapi

import (
	"github.com/google/uuid"
	"strings"
	"testing"
	"time"
)

func TestAccessTokenRoundTrip(t *testing.T) {
	id := uuid.NewString()
	token, err := signAccess(id, strings.Repeat("s", 32), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	got, err := verifyAccess(token, strings.Repeat("s", 32))
	if err != nil {
		t.Fatal(err)
	}
	if got != id {
		t.Fatalf("got %s, want %s", got, id)
	}
}
func TestAccessTokenRejectsWrongSecretAndMalformed(t *testing.T) {
	token, err := signAccess(uuid.NewString(), strings.Repeat("a", 32), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = verifyAccess(token, strings.Repeat("b", 32)); err == nil {
		t.Fatal("expected signature error")
	}
	if _, err = verifyAccess("not-a-jwt", strings.Repeat("a", 32)); err == nil {
		t.Fatal("expected malformed token error")
	}
}
func TestAccessTokenExpires(t *testing.T) {
	token, err := signAccess(uuid.NewString(), strings.Repeat("s", 32), -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = verifyAccess(token, strings.Repeat("s", 32)); err == nil {
		t.Fatal("expected expired token error")
	}
}
func TestRefreshTokenIsRandomAndHashed(t *testing.T) {
	a, err := newRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := newRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("refresh tokens must be random")
	}
	if hashToken(a) == a || hashToken(a) == hashToken(b) {
		t.Fatal("refresh token hash must be one-way and unique")
	}
}
