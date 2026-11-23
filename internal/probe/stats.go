package probe

import (
	"math"
	"sort"
	"time"
)

// Percentiles summarizes probe latency distribution.
type Percentiles struct {
	Min time.Duration `json:"min"`
	P50 time.Duration `json:"p50"`
	P95 time.Duration `json:"p95"`
	P99 time.Duration `json:"p99"`
	Max time.Duration `json:"max"`
}

// ComputePercentiles calculates min, p50, p95, p99, and max latencies.
func ComputePercentiles(results []Result) Percentiles {
	if len(results) == 0 {
		return Percentiles{}
	}
	vals := make([]time.Duration, len(results))
	for i, r := range results {
		vals[i] = r.Latency
	}
	sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })

	pick := func(p float64) time.Duration {
		if len(vals) == 1 {
			return vals[0]
		}
		rank := int(math.Ceil(p/100.0*float64(len(vals)))) - 1
		if rank < 0 {
			rank = 0
		}
		if rank >= len(vals) {
			rank = len(vals) - 1
		}
		return vals[rank]
	}

	return Percentiles{
		Min: vals[0],
		P50: pick(50),
		P95: pick(95),
		P99: pick(99),
		Max: vals[len(vals)-1],
	}
}
