package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	t.Run("creates server with address", func(t *testing.T) {
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))

		s := New(":8080", logger)

		if s == nil {
			t.Fatal("New() returned nil")
		}

		if s.httpServer == nil {
			t.Fatal("httpServer is nil")
		}

		if s.httpServer.Addr != ":8080" {
			t.Errorf("Addr = %q, want %q", s.httpServer.Addr, ":8080")
		}

		if s.httpServer.Handler == nil {
			t.Error("Handler is nil")
		}

		if s.logger != logger {
			t.Error("logger was not stored")
		}
	})

	t.Run("nil logger uses default logger", func(t *testing.T) {
		s := New(":8080", nil)

		if s == nil {
			t.Fatal("New() returned nil")
		}

		if s.logger == nil {
			t.Error("logger is nil")
		}
	})

	t.Run("configures server timeouts", func(t *testing.T) {
		s := New(":8080", nil)

		if s.httpServer.ReadTimeout != 5*time.Second {
			t.Errorf(
				"ReadTimeout = %v, want %v",
				s.httpServer.ReadTimeout,
				5*time.Second,
			)
		}

		if s.httpServer.ReadHeaderTimeout != 5*time.Second {
			t.Errorf(
				"ReadHeaderTimeout = %v, want %v",
				s.httpServer.ReadHeaderTimeout,
				5*time.Second,
			)
		}

		if s.httpServer.WriteTimeout != 10*time.Second {
			t.Errorf(
				"WriteTimeout = %v, want %v",
				s.httpServer.WriteTimeout,
				10*time.Second,
			)
		}

		if s.httpServer.IdleTimeout != 120*time.Second {
			t.Errorf(
				"IdleTimeout = %v, want %v",
				s.httpServer.IdleTimeout,
				120*time.Second,
			)
		}
	})

	t.Run("registers routes", func(t *testing.T) {
		s := New(":8080", nil)

		req := httptest.NewRequest(http.MethodGet, "/api/healthz", nil)
		rec := httptest.NewRecorder()

		s.httpServer.Handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})
}

func TestServerStart(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("returns listen error", func(t *testing.T) {
		s := New("invalid-address", logger)

		err := s.Start()
		if err == nil {
			t.Fatal("Start() error = nil, want error")
		}
	})
}

func TestServerShutdown(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("shuts down server", func(t *testing.T) {
		s := New(":0", logger)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		err := s.Shutdown(ctx)
		if err != nil {
			t.Errorf("Shutdown() error = %v", err)
		}
	})
}
