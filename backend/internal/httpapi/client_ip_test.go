package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRateIP(t *testing.T) {
	t.Setenv("TORGA_TRUSTED_PROXY_IP", "172.28.255.250")
	const proxy = "172.28.255.250"
	for _, c := range []struct {
		peer   string
		values []string
		want   string
	}{
		{"192.0.2.1", []string{"192.0.2.2"}, "192.0.2.1"},
		{proxy, []string{"192.0.2.1"}, "192.0.2.1"},
		{proxy, []string{"2001:db8::1"}, "2001:db8::1"},
		{proxy, []string{"192.0.2.1,192.0.2.2"}, proxy},
		{proxy, []string{"192.0.2.1", "192.0.2.2"}, proxy},
		{proxy, nil, proxy},
		{proxy, []string{"999.1.1.1"}, proxy},
		{proxy, []string{"2001:db8:::1"}, proxy},
		{proxy, []string{"fe80::1%eth0"}, proxy},
		{proxy, []string{"::ffff:192.0.2.1"}, "192.0.2.1"},
		{proxy, []string{"192.0.2.1:123"}, proxy},
		{proxy, []string{"::"}, proxy},
		{proxy, []string{"224.0.0.1"}, proxy},
	} {
		r := &http.Request{RemoteAddr: c.peer + ":1234", Header: make(http.Header)}
		r.Header.Set("X-Forwarded-For", "192.0.2.3")
		r.Header.Set("X-Real-IP", "192.0.2.3")
		for _, v := range c.values {
			r.Header.Add("X-Torga-Client-IP", v)
		}
		if got := rateIP(r); got != c.want {
			t.Errorf("want %s got %s", c.want, got)
		}
	}
}

func TestAuthRateBoundary(t *testing.T) {
	const proxy = "172.28.255.250:5000"
	t.Setenv("TORGA_TRUSTED_PROXY_IP", "172.28.255.250")
	for _, route := range []string{"login", "register", "refresh", "logout"} {
		t.Run(route, func(t *testing.T) {
			r := New(nil, "").Router()
			limit := 5
			if route == "refresh" || route == "logout" {
				limit = 20
			}
			send := func(peer string, values []string, n int, blocked bool) {
				t.Helper()
				req := httptest.NewRequest("POST", "/api/v1/auth/"+route, strings.NewReader("{"))
				req.RemoteAddr = peer
				for _, v := range values {
					req.Header.Add("X-Torga-Client-IP", v)
				}
				for _, key := range []string{"X-Forwarded-For", "X-Real-IP", "Forwarded"} {
					req.Header.Set(key, fmt.Sprintf("203.0.113.%d", n))
				}
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				if blocked {
					if w.Code != 429 || w.Header().Get("Retry-After") == "" {
						t.Fatalf("expected 429 with Retry-After, got %d", w.Code)
					}
				} else if w.Code != 400 {
					t.Fatalf("want 400 for malformed body, got %d", w.Code)
				}
			}
			for i := 1; i <= limit+1; i++ {
				addr := []string{"192.0.2.1", "::ffff:192.0.2.1"}[i%2]
				send(proxy, []string{addr}, i, i > limit)
				send(fmt.Sprintf("192.0.2.8:%d", 1000+i), []string{fmt.Sprintf("192.0.2.%d", i)}, i, i > limit)
				send(proxy, []string{addr, "192.0.2.5"}, i, i > limit)
			}
			send(proxy, []string{"2001:db8::2"}, 1, false)
		})
	}
}
