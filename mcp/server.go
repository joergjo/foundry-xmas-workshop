package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// serverConfig holds validated runtime settings for the HTTP server.
type serverConfig struct {
	address string
	auth    authConfig
}

// newLogger creates a JSON slog.Logger whose time attributes are always UTC.
func newLogger(output io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			if attr.Value.Kind() == slog.KindTime {
				attr.Value = slog.TimeValue(attr.Value.Time().UTC())
			}
			return attr
		},
	}))
}

// configure parses CLI flags and validates authentication settings.
func configure(args []string, getenv func(string) string, logger *slog.Logger) (serverConfig, error) {
	flags := flag.NewFlagSet("santa-mcp", flag.ContinueOnError)
	// Log only fixed diagnostics, not flag values which may contain secrets.
	flags.SetOutput(io.Discard)
	address := flags.String("addr", ":8080", "HTTP listening address")
	insecure := flags.Bool("insecure", false, "disable API-key authentication (workshop use only)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return serverConfig{}, flag.ErrHelp
		}
		return serverConfig{}, fmt.Errorf("invalid flags; use -addr=HOST:PORT and -insecure[=true|false]")
	}
	if flags.NArg() != 0 {
		return serverConfig{}, fmt.Errorf("unexpected positional arguments")
	}
	auth, err := newAuth(*insecure, getenv)
	if err != nil {
		return serverConfig{}, err
	}
	if *insecure {
		logger.Warn("INSECURE mode: MCP API-key authentication is disabled")
	}
	return serverConfig{address: *address, auth: auth}, nil
}

// newHTTPHandler wires the authenticated /mcp endpoint and public /healthz probe.
func newHTTPHandler(data *operationData, auth authConfig, logger *slog.Logger) http.Handler {
	server := newMCPServer(data)
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		Stateless:           true,
		JSONResponse:        true,
		Logger:              logger,
		MaxRequestBodyBytes: 1 << 20,
	})
	mux := http.NewServeMux()
	// The MCP SDK rejects unsupported HTTP methods; stateless mode accepts only POST.
	mux.Handle("/mcp", auth.protect(http.NewCrossOriginProtection().Handler(handler), logger))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, "{\"status\":\"ok\"}\n")
	})
	return mux
}

// serve runs the HTTP server on address until ctx is canceled or a fatal error occurs.
func serve(ctx context.Context, address string, handler http.Handler, logger *slog.Logger) error {
	if address == "" {
		address = ":8080"
	}
	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
	errC := make(chan error, 1)
	logger.Info("HTTP server starting", "address", server.Addr)
	go func() { errC <- server.ListenAndServe() }()
	select {
	case err := <-errC:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		logger.Info("HTTP server shutting down")
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		err := <-errC
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
