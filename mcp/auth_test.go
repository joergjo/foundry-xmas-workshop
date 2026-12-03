package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testAuth(t *testing.T) authConfig {
	t.Helper()
	got, err := newAuth(false, func(name string) string {
		return map[string]string{"SANTA_API_KEY_1": "first-test-key", "SANTA_API_KEY_2": "second-test-key"}[name]
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestConfigure(t *testing.T) {
	tests := []struct {
		name        string
		flags       []string
		first, next string
		wantFail    bool
		wantWarning bool
	}{
		{"default secure", nil, "one", "two", false, false},
		{"explicit secure", []string{"-insecure=false"}, "one", "two", false, false},
		{"same keys allowed", nil, "one", "one", false, false},
		{"missing both", nil, "", "", true, false},
		{"missing first", nil, "", "two", true, false},
		{"missing second", nil, "one", "", true, false},
		{"blank key", nil, "   ", "two", true, false},
		{"explicit secure needs keys", []string{"-insecure=false"}, "", "", true, false},
		{"insecure", []string{"-insecure"}, "", "", false, true},
		{"explicit insecure", []string{"-insecure=true"}, "", "", false, true},
		{"invalid flag", []string{"-unknown=secret-value"}, "", "", true, false},
		{"positional", []string{"secret-value"}, "", "", true, false},
	}
	if _, err := configure([]string{"-h"}, func(string) string { return "" }, newLogger(&bytes.Buffer{})); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("got %v for -h, want flag.ErrHelp", err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			got, err := configure(tt.flags, func(name string) string {
				if name == "SANTA_API_KEY_1" {
					return tt.first
				}
				return tt.next
			}, newLogger(&logs))
			if (err != nil) != tt.wantFail {
				t.Fatalf("got error %v, want failure %v", err, tt.wantFail)
			}
			if !tt.wantFail && (got.auth.insecure != tt.wantWarning || got.address != ":8080") {
				t.Errorf("got config %+v, want insecure=%v, :8080", got, tt.wantWarning)
			}
			if got := strings.Contains(logs.String(), "INSECURE"); got != tt.wantWarning {
				t.Errorf("got warning %v, want %v", got, tt.wantWarning)
			}
			if strings.Contains(logs.String(), "secret-value") || (err != nil && strings.Contains(err.Error(), "secret-value")) {
				t.Fatal("got secret in diagnostic, want redaction")
			}
		})
	}
}

func TestAuthentication(t *testing.T) {
	auth := testAuth(t)
	tests := []struct {
		name     string
		values   []string
		insecure bool
		want     int
	}{
		{"first key", []string{"first-test-key"}, false, 204},
		{"second key", []string{"second-test-key"}, false, 204},
		{"missing", nil, false, 401},
		{"empty", []string{""}, false, 401},
		{"wrong", []string{"not-a-key"}, false, 401},
		{"duplicate", []string{"first-test-key", "first-test-key"}, false, 401},
		{"combined", []string{"first-test-key,second-test-key"}, false, 401},
		{"insecure", nil, true, 204},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := auth
			auth.insecure = tt.insecure
			var logs bytes.Buffer
			handler := auth.protect(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}), newLogger(&logs))
			req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
			for _, value := range tt.values {
				req.Header.Add("santa-api-key", value)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)
			if got := recorder.Code; got != tt.want {
				t.Errorf("got status %d, want %d", got, tt.want)
			}
			if tt.want == http.StatusUnauthorized {
				var entry map[string]any
				if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
					t.Fatalf("got log %q, error %v; want one JSON warning", logs.String(), err)
				}
				if entry["level"] != "WARN" || entry["msg"] != "unauthorized MCP request" {
					t.Errorf("got log %v, want unauthorized access warning", entry)
				}
			} else if logs.Len() != 0 {
				t.Errorf("got log %q, want no authentication warning", logs.String())
			}
			for _, secret := range []string{"first-test-key", "second-test-key", "not-a-key"} {
				if strings.Contains(logs.String(), secret) {
					t.Fatal("got API key in authentication logs, want no secrets")
				}
			}
		})
	}
}

func TestLoggerUTCAndNoSecrets(t *testing.T) {
	var logs bytes.Buffer
	logger := newLogger(&logs)
	key := "do-not-log-this-key"
	_, err := configure(nil, func(string) string { return key }, logger)
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("test", "observed", time.Date(2026, 12, 24, 18, 0, 0, 0, time.FixedZone("local", 3600)))
	if strings.Contains(logs.String(), key) {
		t.Fatal("got API key in logs, want no secrets")
	}
	var got map[string]any
	if err := json.Unmarshal(logs.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["observed"] != "2026-12-24T17:00:00Z" || !strings.HasSuffix(got["time"].(string), "Z") {
		t.Errorf("got %v, want UTC timestamps", got)
	}
}
