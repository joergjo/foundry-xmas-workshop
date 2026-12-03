package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

// authConfig stores hashed API keys and whether authentication is bypassed.
type authConfig struct {
	insecure bool
	keys     [2][sha256.Size]byte
}

// newAuth loads and hashes SANTA_API_KEY_1 and SANTA_API_KEY_2 unless insecure is true.
func newAuth(insecure bool, getenv func(string) string) (authConfig, error) {
	config := authConfig{insecure: insecure}
	if insecure {
		return config, nil
	}
	for i, name := range []string{"SANTA_API_KEY_1", "SANTA_API_KEY_2"} {
		key := getenv(name)
		if strings.TrimSpace(key) == "" {
			return authConfig{}, fmt.Errorf("%s must be set in secure mode", name)
		}
		config.keys[i] = sha256.Sum256([]byte(key))
	}
	return config, nil
}

// protect returns middleware that enforces a single valid santa-api-key header.
func (a authConfig) protect(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.insecure {
			values := r.Header.Values("santa-api-key")
			if len(values) != 1 {
				logger.WarnContext(r.Context(), "unauthorized MCP request", "reason", "missing or duplicate API-key header")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			digest := sha256.Sum256([]byte(values[0]))
			first := subtle.ConstantTimeCompare(digest[:], a.keys[0][:])
			second := subtle.ConstantTimeCompare(digest[:], a.keys[1][:])
			if first|second != 1 {
				logger.WarnContext(r.Context(), "unauthorized MCP request", "reason", "invalid API key")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
