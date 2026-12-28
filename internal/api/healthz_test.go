package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/grubdrops/grubdrops/internal/runner"
)

func TestHealthz_ScanStaleness(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		snaps []runner.Snapshot
		code  int
	}{
		{"no runners", nil, http.StatusOK},
		{"stopped runner, nothing scheduled", []runner.Snapshot{{State: runner.StateNeedsLogin}}, http.StatusOK},
		{"scan due in the future", []runner.Snapshot{{State: runner.StateWatching, NextScanAt: now.Add(time.Hour)}}, http.StatusOK},
		{"sleep window until tomorrow", []runner.Snapshot{{State: runner.StateSleepWindow, NextScanAt: now.Add(8 * time.Hour)}}, http.StatusOK},
		{"late within grace", []runner.Snapshot{{State: runner.StateWatching, NextScanAt: now.Add(-scanOverdueGrace + time.Minute)}}, http.StatusOK},
		{"one runner stalled", []runner.Snapshot{
			{State: runner.StateWatching, NextScanAt: now.Add(time.Hour)},
			{State: runner.StateWatching, NextScanAt: now.Add(-scanOverdueGrace - time.Minute)},
		}, http.StatusServiceUnavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := &server{d: Deps{Pool: &fakePool{snaps: c.snaps}, Now: func() time.Time { return now }}}
			w := httptest.NewRecorder()
			s.getHealthz(w, httptest.NewRequest("GET", "/healthz", nil))
			assert.Equal(t, c.code, w.Code)
		})
	}
}

func TestHealthz_NoPool(t *testing.T) {
	w := httptest.NewRecorder()
	(&server{}).getHealthz(w, httptest.NewRequest("GET", "/healthz", nil))
	assert.Equal(t, http.StatusOK, w.Code)
}
