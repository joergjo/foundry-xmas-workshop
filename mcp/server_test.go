package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type keyTransport struct {
	key  string
	base http.RoundTripper
}

func (k keyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	copy := req.Clone(req.Context())
	copy.Header.Set("santa-api-key", k.key)
	return k.base.RoundTrip(copy)
}

func TestMCPIntegration(t *testing.T) {
	var logs bytes.Buffer
	handler := newHTTPHandler(testData(t), testAuth(t), newLogger(&logs))
	server := httptest.NewServer(handler)
	defer server.Close()
	for _, key := range []string{"first-test-key", "second-test-key"} {
		t.Run(key, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil)
			httpClient := &http.Client{Transport: keyTransport{key, server.Client().Transport}}
			session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
				Endpoint: server.URL + "/mcp", HTTPClient: httpClient,
				DisableStandaloneSSE: true, MaxRetries: -1,
			}, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer session.Close()
			list, err := session.ListTools(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			wantNames := map[string]bool{"get_delivery_capacity": true}
			for _, spec := range datasetSpecs {
				wantNames[spec.name] = true
			}
			for _, tool := range list.Tools {
				if !wantNames[tool.Name] || tool.Annotations == nil || !tool.Annotations.ReadOnlyHint ||
					tool.InputSchema == nil || tool.OutputSchema == nil {
					t.Errorf("got unexpected tool definition %+v", tool)
				}
				delete(wantNames, tool.Name)
			}
			if len(wantNames) != 0 {
				t.Errorf("got missing tools %v, want all eight", wantNames)
			}
			for _, spec := range datasetSpecs {
				result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: spec.name, Arguments: map[string]any{}})
				if err != nil || result.IsError || result.StructuredContent == nil {
					t.Fatalf("got result %+v, error %v for %s", result, err, spec.name)
				}
				raw, _ := json.Marshal(result.StructuredContent)
				var fields map[string]json.RawMessage
				if err := json.Unmarshal(raw, &fields); err != nil ||
					fields[spec.filters[0].collection] == nil ||
					fields["metadata"] != nil || fields["snapshot_id"] != nil {
					t.Errorf("got %s, want operational dataset without metadata or snapshot_id", raw)
				}
			}
			result, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      "get_delivery_capacity",
				Arguments: map[string]any{"region_id": "REG-DE", "gift_type_id": "GIFT-STD", "gift_count": 100},
			})
			if err != nil || result.IsError {
				t.Fatalf("got %+v, %v; want capacity result", result, err)
			}
			var got capacityResult
			raw, _ := json.Marshal(result.StructuredContent)
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			want := capacityResult{"REG-DE", "GIFT-STD", 100, 1, 100, 1040, true}
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
			if text := result.Content[0].(*mcp.TextContent).Text; !json.Valid([]byte(text)) {
				t.Errorf("got invalid text content %q", text)
			}
		})
	}
	if strings.Contains(logs.String(), "first-test-key") || strings.Contains(logs.String(), "second-test-key") {
		t.Fatal("got key in MCP logs, want no secrets")
	}
}

func rpcRequest(method, params string) string {
	return `{"jsonrpc":"2.0","id":1,"method":"` + method + `","params":` + params + `}`
}

func serveRPC(handler http.Handler, body, key string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "http://localhost/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", "2025-11-25")
	if key != "" {
		req.Header.Set("santa-api-key", key)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

func TestMCPWireErrors(t *testing.T) {
	handler := newHTTPHandler(testData(t), testAuth(t), newLogger(io.Discard))
	for _, count := range []string{"-1", "1.5", "100.0", "1e2", "null", `"100"`, "true", "[]", "9223372036854775808", "3074457345618258603", ""} {
		t.Run("count="+count, func(t *testing.T) {
			args := `"region_id":"REG-DE","gift_type_id":"GIFT-HVY"`
			if count != "" {
				args += `,"gift_count":` + count
			}
			body := rpcRequest("tools/call", `{"name":"get_delivery_capacity","arguments":{`+args+`}}`)
			got := serveRPC(handler, body, "first-test-key")
			assertWireToolError(t, got, "INVALID_GIFT_COUNT")
		})
	}
	for _, tt := range []struct {
		name, args, code string
	}{
		{"get_delivery_capacity", `{"region_id":"bad","gift_type_id":"bad","gift_count":1}`, "UNKNOWN_REGION"},
		{"get_delivery_capacity", `{"region_id":"REG-DE","gift_type_id":"bad","gift_count":1}`, "UNKNOWN_GIFT_TYPE"},
		{"get_weather_conditions", `{"region_id":"bad"}`, "UNKNOWN_REGION"},
		{"get_reindeer", `{"reindeer_id":null}`, "INVALID_ARGUMENTS"},
		{"get_regions", `{"extra":true}`, "INVALID_ARGUMENTS"},
	} {
		body := rpcRequest("tools/call", `{"name":"`+tt.name+`","arguments":`+tt.args+`}`)
		assertWireToolError(t, serveRPC(handler, body, "second-test-key"), tt.code)
	}
}

func assertWireToolError(t *testing.T, got *httptest.ResponseRecorder, want string) {
	t.Helper()
	var response struct {
		Error  json.RawMessage `json:"error"`
		Result struct {
			IsError           bool            `json:"isError"`
			StructuredContent json.RawMessage `json:"structuredContent"`
			Content           []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal(got.Body.Bytes(), &response); err != nil {
		t.Fatalf("got %d %s: %v", got.Code, got.Body.String(), err)
	}
	if got.Code != 200 || response.Error != nil || !response.Result.IsError || len(response.Result.StructuredContent) != 0 || len(response.Result.Content) == 0 {
		t.Fatalf("got %d %s, want MCP tool error %s without structuredContent", got.Code, got.Body.String(), want)
	}
	var payload struct {
		Error toolError `json:"error"`
	}
	if err := json.Unmarshal([]byte(response.Result.Content[0].Text), &payload); err != nil || payload.Error.Code != want {
		t.Errorf("got %q (%v), want error code %s", response.Result.Content[0].Text, err, want)
	}
}

func TestHTTPProtection(t *testing.T) {
	handler := newHTTPHandler(testData(t), testAuth(t), newLogger(io.Discard))
	for _, method := range []string{"initialize", "tools/list", "tools/call"} {
		got := serveRPC(handler, rpcRequest(method, `{}`), "")
		if got.Code != http.StatusUnauthorized {
			t.Errorf("got %d for %s, want 401", got.Code, method)
		}
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete, http.MethodOptions} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(method, "/mcp", nil))
		if recorder.Code != http.StatusUnauthorized {
			t.Errorf("got %d for %s /mcp, want 401", recorder.Code, method)
		}
	}
	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != 200 || health.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Errorf("got %d %s, want minimal public health status", health.Code, health.Body.String())
	}
	insecure := newHTTPHandler(testData(t), authConfig{insecure: true}, newLogger(io.Discard))
	if got := serveRPC(insecure, rpcRequest("tools/list", `{}`), ""); got.Code != 200 {
		t.Errorf("got %d %s in insecure mode, want 200", got.Code, got.Body.String())
	}
	req := httptest.NewRequest(http.MethodPost, "http://localhost/mcp", strings.NewReader(rpcRequest("tools/list", `{}`)))
	req.Header.Set("Origin", "https://untrusted.example")
	req.Header.Set("santa-api-key", "first-test-key")
	crossOrigin := httptest.NewRecorder()
	handler.ServeHTTP(crossOrigin, req)
	if crossOrigin.Code != http.StatusForbidden {
		t.Errorf("got cross-origin status %d, want 403", crossOrigin.Code)
	}
	oversized := serveRPC(handler, rpcRequest("tools/list", `{"padding":"`+strings.Repeat("x", 1<<20)+`"}`), "first-test-key")
	if oversized.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("got oversized status %d, want 413", oversized.Code)
	}
}

func TestGracefulShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	finished := make(chan error, 1)
	handler := newHTTPHandler(testData(t), testAuth(t), newLogger(io.Discard))
	go func() {
		finished <- serve(ctx, "127.0.0.1:0", handler, newLogger(io.Discard))
	}()
	cancel()
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop after cancellation")
	}
}

func TestServeListenFailure(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := serve(ctx, listener.Addr().String(), http.NotFoundHandler(), newLogger(io.Discard)); err == nil {
		t.Error("got no error for an occupied address, want listen failure")
	}
}
