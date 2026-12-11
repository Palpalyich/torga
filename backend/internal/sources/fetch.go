package sources

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
)

const maxBody = 8 << 20

// Client uses the system trust store and refuses cross-origin redirects.
func Client() *http.Client {
	return &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			origin := via[0].URL
			if len(via) >= 5 || req.URL.Host != origin.Host || req.URL.Scheme != origin.Scheme {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
}

// ClientWithCA adds an explicitly configured PEM CA to the system trust store
// for one integration. Hostname and chain verification remain enabled.
func ClientWithCA(path string) (*http.Client, error) {
	client := Client()
	if path == "" {
		return client, nil
	}
	pem, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("чтение файла CA: %w", err)
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		return nil, fmt.Errorf("чтение системного хранилища CA: %w", err)
	}
	if !roots.AppendCertsFromPEM(pem) {
		return nil, errors.New("файл CA не содержит сертификатов PEM")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	client.Transport = transport
	return client, nil
}

func Fetch(ctx context.Context, client *http.Client, address, accept string) ([]byte, error) {
	for attempt := 0; ; attempt++ {
		body, retry, delay, err := fetchOnce(ctx, client, address, accept)
		if !retry || attempt == 2 || ctx.Err() != nil {
			return body, err
		}
		delay = max(delay, time.Duration(1<<attempt)*time.Second)
		// Respect long server cooldowns by ending this run instead of retrying.
		if delay > 15*time.Second {
			return nil, err
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

func fetchOnce(ctx context.Context, client *http.Client, address, accept string) ([]byte, bool, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, false, 0, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "Torga-MVP/1.0")
	resp, err := client.Do(req)
	if err != nil {
		var networkError net.Error
		retry := errors.As(err, &networkError) && networkError.Timeout()
		return nil, retry, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		retry := resp.StatusCode == 429 || resp.StatusCode == 408 ||
			resp.StatusCode == 500 || resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504
		var delay time.Duration
		if value := resp.Header.Get("Retry-After"); value != "" {
			if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
				delay = time.Duration(min(seconds, 16)) * time.Second
			} else if date, err := http.ParseTime(value); err == nil {
				delay = time.Until(date)
			}
		}
		return nil, retry, delay, fmt.Errorf("источник вернул HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, true, 0, fmt.Errorf("чтение ответа: %w", err)
	}
	if len(body) > maxBody {
		return nil, false, 0, errors.New("ответ источника превышает 8 МБ")
	}
	return body, false, 0, nil
}
