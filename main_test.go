package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type countingBackend struct{ scans int }

func (b *countingBackend) Scan() ([]byte, error) {
	b.scans++
	return []byte("%PDF"), nil
}

func TestOriginCheck(t *testing.T) {
	listed := []string{"https://app.example.com"}
	tests := []struct {
		name           string
		allowed        []string
		method, origin string
		status, scans  int
	}{
		{"no origin (curl)", listed, "POST", "", 200, 1},
		{"listed origin", listed, "POST", "https://app.example.com", 200, 1},
		{"unlisted origin", listed, "POST", "https://evil.example", 403, 0},
		{"null origin", listed, "POST", "null", 403, 0},
		{"empty list", nil, "POST", "https://app.example.com", 403, 0},
		{"empty list, curl", nil, "POST", "", 200, 1},
		{"wildcard", []string{"*"}, "POST", "https://evil.example", 200, 1},
		{"preflight", listed, "OPTIONS", "https://app.example.com", 204, 0},
		{"unlisted preflight", listed, "OPTIONS", "https://evil.example", 403, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backend := &countingBackend{}
			req := httptest.NewRequest(tc.method, "/scan", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.method == http.MethodOptions {
				req.Header.Set("Access-Control-Request-Method", "POST")
			}
			rec := httptest.NewRecorder()
			newHandler(&config{CorsOrigins: tc.allowed}, backend).ServeHTTP(rec, req)
			if rec.Code != tc.status || backend.scans != tc.scans {
				t.Errorf("status %d, scans %d; want %d, %d", rec.Code, backend.scans, tc.status, tc.scans)
			}
		})
	}
}
