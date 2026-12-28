package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/grubdrops/grubdrops/internal/runner"
)

// scanOverdueGrace is how far past its own NextScanAt a runner may run
// before /healthz fails. Waits overshoot by up to a poll (sleepPoll, the
// watch tick) plus start jitter, and a scan takes a few requests; 15 minutes
// clears all of that, so only a runner whose loop has stopped trips it.
const scanOverdueGrace = 15 * time.Minute

// overdueRunners counts runners well past their own next scan. NextScanAt
// already follows the account's state: zero when stopped (needs login, no
// games), the wake time in a sleep window, the scan pace otherwise. A failed
// scan stamps it too, so a platform outage does not count, only a stalled
// runner loop.
func overdueRunners(snaps []runner.Snapshot, now time.Time) int {
	n := 0
	for _, s := range snaps {
		if !s.NextScanAt.IsZero() && now.Sub(s.NextScanAt) > scanOverdueGrace {
			n++
		}
	}
	return n
}

// getHealthz is the unauthenticated liveness probe behind `grubdrops health`
// (the Docker HEALTHCHECK). 200 while the HTTP server answers and no runner
// is overdue for its scan; 503 otherwise. The body carries only a count: no
// account names reach an unauthenticated caller.
func (s *server) getHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if s.d.Pool != nil {
		if n := overdueRunners(s.d.Pool.Snapshots(), s.overviewNow()); n > 0 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = fmt.Fprintf(w, "stalled: %d runner(s) overdue for a scan\n", n)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}
