// Package config loads application configuration.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Config holds application configuration values.
type Config struct {
	values map[string]any
}

// Load reads configuration values from a JSON file at path.
//
// If path is empty, an empty configuration is returned.
func Load(path string) (*Config, error) {
	cfg := &Config{
		values: make(map[string]any),
	}

	if path == "" {
		return cfg, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening config file %q: %w", path, err)
	}
	defer f.Close()

	if err := json.NewDecoder(f).Decode(&cfg.values); err != nil {
		return nil, fmt.Errorf("decoding config file %q: %w", path, err)
	}

	return cfg, nil
}

// Get returns the value associated with name.
//
// Nested values can be accessed using dot notation, for example
// "server.host". If the value does not exist, fallback is returned.
func (c *Config) Get(name string, fallback string) string {
	var current any = c.values

	for _, part := range strings.Split(name, ".") {
		values, ok := current.(map[string]any)
		if !ok {
			return fallback
		}

		current, ok = values[part]
		if !ok {
			return fallback
		}
	}

	return fmt.Sprint(current)
}
