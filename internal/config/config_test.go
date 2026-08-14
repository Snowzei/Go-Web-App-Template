package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Run("empty path returns empty config", func(t *testing.T) {
		cfg, err := Load("")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if got := cfg.Get("anything", "fallback"); got != "fallback" {
			t.Errorf("Get() = %q, want %q", got, "fallback")
		}
	})

	t.Run("nonexistent file returns error", func(t *testing.T) {
		_, err := Load("does-not-exist.json")
		if err == nil {
			t.Fatal("Load() error = nil, want error")
		}

		if !strings.Contains(err.Error(), "opening config file") {
			t.Errorf("Load() error = %q, want opening config file error", err)
		}
	})

	t.Run("invalid JSON returns error", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.json")

		if err := os.WriteFile(path, []byte(`{"server":`), 0o644); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}

		_, err := Load(path)
		if err == nil {
			t.Fatal("Load() error = nil, want error")
		}

		if !strings.Contains(err.Error(), "decoding config file") {
			t.Errorf("Load() error = %q, want decoding config file error", err)
		}
	})

	t.Run("valid JSON loads config", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.json")

		data := `{
			"host": "localhost",
			"port": 8080,
			"debug": true,
			"server": {
				"host": "127.0.0.1",
				"port": 9000
			}
		}`

		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}

		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		tests := []struct {
			name     string
			fallback string
			want     string
		}{
			{"host", "fallback", "localhost"},
			{"port", "fallback", "8080"},
			{"debug", "fallback", "true"},
			{"server.host", "fallback", "127.0.0.1"},
			{"server.port", "fallback", "9000"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if got := cfg.Get(tt.name, tt.fallback); got != tt.want {
					t.Errorf("Get(%q) = %q, want %q", tt.name, got, tt.want)
				}
			})
		}
	})
}

func TestConfigGet(t *testing.T) {
	cfg := &Config{
		values: map[string]any{
			"string":  "hello",
			"number":  42,
			"boolean": true,
			"nested": map[string]any{
				"value": "found",
				"deeper": map[string]any{
					"value": "deep value",
				},
			},
		},
	}

	tests := []struct {
		name     string
		fallback string
		want     string
	}{
		{
			name:     "string",
			fallback: "fallback",
			want:     "hello",
		},
		{
			name:     "number",
			fallback: "fallback",
			want:     "42",
		},
		{
			name:     "boolean",
			fallback: "fallback",
			want:     "true",
		},
		{
			name:     "nested.value",
			fallback: "fallback",
			want:     "found",
		},
		{
			name:     "nested.deeper.value",
			fallback: "fallback",
			want:     "deep value",
		},
		{
			name:     "missing",
			fallback: "fallback",
			want:     "fallback",
		},
		{
			name:     "nested.missing",
			fallback: "fallback",
			want:     "fallback",
		},
		{
			name:     "nested.value.too.deep",
			fallback: "fallback",
			want:     "fallback",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cfg.Get(tt.name, tt.fallback); got != tt.want {
				t.Errorf("Get(%q) = %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestConfigGetNonMapIntermediateValue(t *testing.T) {
	cfg := &Config{
		values: map[string]any{
			"server": "localhost",
		},
	}

	if got := cfg.Get("server.host", "fallback"); got != "fallback" {
		t.Errorf("Get() = %q, want %q", got, "fallback")
	}
}
