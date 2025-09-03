package obs

import (
	"testing"
	"time"
)

func TestMetricsInc(t *testing.T) {
	// exercise metrics to ensure no panics
	MetricsRegistry.GamesCreated.Inc()
	MetricsRegistry.MovesTotal.Inc()
	// allow a tiny time for metrics to update
	time.Sleep(5 * time.Millisecond)
}
