package investrb

import (
	"context"
	"net/http"

	"torga/backend/internal/sources"
)

var sourceClient = sources.Client()

func FetchCatalog(ctx context.Context, pageURL string) (string, error) {
	return fetchHTML(ctx, sourceClient, pageURL)
}

func fetchHTML(ctx context.Context, client *http.Client, pageURL string) (string, error) {
	body, err := sources.Fetch(ctx, client, pageURL, "text/html")
	return string(body), err
}
