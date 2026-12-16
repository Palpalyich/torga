package sources

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sync/atomic"
)

// Trial is an opt-in budget for one isolated import. Never share across sources.
type Trial struct {
	records, requests int32
	used, sent        atomic.Int32
	origin            string
	transport         http.RoundTripper
}
type trialKey struct{}

var ErrBudget = errors.New("trial budget exhausted")

func WithTrial(ctx context.Context, client *http.Client, endpoint string, records, requests int) (context.Context, *http.Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || client == nil || records < 1 || records > 20 || requests < 1 || requests > 21 {
		return ctx, nil, errors.New("invalid trial configuration")
	}
	t := &Trial{records: int32(records), requests: int32(requests), origin: u.Host, transport: client.Transport}
	if t.transport == nil {
		t.transport = http.DefaultTransport
	}
	copyClient := *client
	copyClient.Transport = t
	copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return context.WithValue(ctx, trialKey{}, t), &copyClient, nil
}
func (t *Trial) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method != "GET" || r.URL.Scheme != "https" || r.URL.Host != t.origin || r.URL.User != nil {
		return nil, errors.New("trial origin rejected")
	}
	if t.sent.Add(1) > t.requests {
		return nil, ErrBudget
	}
	return t.transport.RoundTrip(r)
}
func IsTrial(ctx context.Context) bool { return ctx.Value(trialKey{}) != nil }
func TakeRecord(ctx context.Context) bool {
	t, _ := ctx.Value(trialKey{}).(*Trial)
	return t == nil || t.used.Add(1) <= t.records
}
