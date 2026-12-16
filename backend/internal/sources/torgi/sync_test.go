package torgi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"torga/backend/internal/syncer"
)

func TestWalkEmptyMalformedAndRepeatedPage(t *testing.T) {
	tests := []struct {
		name            string
		body            string
		wantErr, repeat bool
	}{
		{name: "empty", body: `{"totalElements":0,"totalPages":0,"content":[]}`},
		{name: "malformed", body: `{"unexpected":true}`, wantErr: true},
		{name: "premature empty", body: `{"totalElements":5,"totalPages":3,"content":[]}`, wantErr: true},
		{name: "repeat", body: `{"totalPages":3,"content":[{"id":"test_1","lotName":"Тест","subjectRFCode":"2"}]}`, wantErr: true, repeat: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, tt.body) }))
			defer server.Close()
			var result syncer.Result
			seen := 0
			err := walk(t.Context(), server.Client(), server.URL, 3, &result, func(Lot) error { seen++; return nil })
			if (err != nil) != tt.wantErr || tt.repeat && (seen != 1 || result.Skipped != 1) {
				t.Fatalf("seen=%d result=%+v err=%v", seen, result, err)
			}
		})
	}
}
