package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	api "go-web-app-template/internal/api"
)

func TestNewRouter(t *testing.T) {
	router := newRouter()

	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{
			name:   "index",
			method: http.MethodGet,
			path:   "/",
			want:   http.StatusOK,
		},
		{
			name:   "health",
			method: http.MethodGet,
			path:   "/api/healthz",
			want:   http.StatusOK,
		},
		{
			name:   "not found",
			method: http.MethodGet,
			path:   "/does-not-exist",
			want:   http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestPageHandler(t *testing.T) {
	t.Run("GET serves page", func(t *testing.T) {
		handler := pageHandler("/", "templates/index.html")

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("non-matching path returns not found", func(t *testing.T) {
		handler := pageHandler("/", "templates/index.html")

		req := httptest.NewRequest(http.MethodGet, "/something", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("non-GET method returns method not allowed", func(t *testing.T) {
		handler := pageHandler("/", "templates/index.html")

		req := httptest.NewRequest(http.MethodPost, "/", nil)
		rec := httptest.NewRecorder()

		handler(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}

		if got := rec.Header().Get("Allow"); got != http.MethodGet {
			t.Errorf("Allow header = %q, want %q", got, http.MethodGet)
		}

		if got := rec.Body.String(); got != "method not allowed\n" {
			t.Errorf("body = %q, want %q", got, "method not allowed\n")
		}
	})
}

func TestHealthzHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	api.HealthzHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q, want %q", got, "text/plain; charset=utf-8")
	}

	if got := rec.Body.String(); got != "ok" {
		t.Errorf("body = %q, want %q", got, "ok")
	}
}
