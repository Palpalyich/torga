package sources

import (
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAdditionalCAKeepsTLSVerification(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "verified") }))
	defer server.Close()
	if _, err := Fetch(t.Context(), Client(), server.URL, "text/plain"); err == nil {
		t.Fatal("test CA unexpectedly trusted by the default transport")
	}
	path := filepath.Join(t.TempDir(), "ca.pem")
	body := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	client, err := ClientWithCA(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Fetch(t.Context(), client, server.URL, "text/plain")
	if err != nil || string(got) != "verified" {
		t.Fatalf("got %q, err=%v", got, err)
	}
}

func TestFetchRespectsLongRetryAfter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	if _, retry, delay, err := fetchOnce(t.Context(), server.Client(), server.URL, "text/plain"); err == nil || !retry || delay <= 15*time.Second {
		t.Fatalf("retry=%v delay=%s err=%v", retry, delay, err)
	}
	if _, err := Fetch(t.Context(), server.Client(), server.URL, "text/plain"); err == nil {
		t.Fatal("too many requests should be reported")
	}
}
