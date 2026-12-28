package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestProbeHealth(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte("stalled: 1 runner(s) overdue for a scan\n"))
	}))
	defer srv.Close()
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	require.NoError(t, err)

	// A wildcard bind address is probed on loopback.
	require.NoError(t, probeHealth("0.0.0.0:"+port, time.Second))
	require.NoError(t, probeHealth(":"+port, time.Second))
	require.NoError(t, probeHealth("127.0.0.1:"+port, time.Second))

	status = http.StatusServiceUnavailable
	err = probeHealth("127.0.0.1:"+port, time.Second)
	require.ErrorContains(t, err, "status 503: stalled: 1 runner(s) overdue")

	require.Error(t, probeHealth("not-an-addr", time.Second))
}
