package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// probeHealth asks the running miner's /healthz and returns nil on 200. It
// backs `grubdrops health`, the Docker HEALTHCHECK: the distroless image has
// no shell, curl or wget, so the binary checks itself. /healthz fails when
// the HTTP server is down or a runner is overdue for its scan.
//
// addr is GRUB_HTTP_ADDR. A wildcard or empty host (0.0.0.0, ::, ":8080")
// is probed on loopback.
func probeHealth(addr string, timeout time.Duration) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("bad GRUB_HTTP_ADDR %q: %w", addr, err)
	}
	switch host {
	case "", "0.0.0.0", "::":
		host = "127.0.0.1"
	}
	url := "http://" + net.JoinHostPort(host, port) + "/healthz"
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// runHealth is the `health` subcommand: exit 0 healthy, 1 not.
func runHealth() int {
	addr := os.Getenv("GRUB_HTTP_ADDR")
	if addr == "" {
		addr = "0.0.0.0:8080"
	}
	if err := probeHealth(addr, 5*time.Second); err != nil {
		fmt.Fprintln(os.Stderr, "unhealthy:", err)
		return 1
	}
	fmt.Println("ok")
	return 0
}
