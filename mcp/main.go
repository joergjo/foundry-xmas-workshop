package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	if code := run(); code > 0 {
		os.Exit(code)
	}
}

// run owns configuration, embedded data, and the HTTP server's lifecycle.
func run() int {
	logger := newLogger(os.Stderr)
	config, err := configure(os.Args[1:], os.Getenv, logger)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprintln(os.Stderr, "usage: santa-mcp [-addr=HOST:PORT] [-insecure[=true|false]]")
			return 0
		}
		logger.Error("configuration failed", "error", err)
		return 1
	}
	data, err := loadData(operationsFS)
	if err != nil {
		logger.Error("embedded data validation failed", "error", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := serve(ctx, config.address, newHTTPHandler(data, config.auth, logger), logger); err != nil {
		logger.Error("HTTP server failed", "error", err)
		return 1
	}
	return 0
}
