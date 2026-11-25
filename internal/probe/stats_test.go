package probe

import (
	"testing"
	"time"
)

func TestComputePercentiles(t *testing.T) {
	if got := ComputePercentiles(nil); got != (Percentiles{}) {
		t.Fatalf("expected zero Percentiles for empty slice, got %+v", got)
	}
	var results []Result
	for i := 1; i <= 100; i++ {
		results = append(results, Result{Latency: time.Duration(i) * time.Millisecond})
	}
	p := ComputePercentiles(results)
	if p.Min != time.Millisecond || p.P50 != 50*time.Millisecond || p.P95 != 95*time.Millisecond || p.P99 != 99*time.Millisecond || p.Max != 100*time.Millisecond {
		t.Fatalf("unexpected percentiles: %+v", p)
	}
}
