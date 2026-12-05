package report

import (
	"strings"
	"testing"
	"time"

	"github.com/rid325/k8s-probe-tester/internal/probe"
)

func TestFormatMarkdown(t *testing.T) {
	sum := probe.Summary{
		Total:      3,
		Succeeded:  2,
		Failed:     1,
		FinalState: probe.StateHealthy,
		AvgLatency: 12 * time.Millisecond,
	}
	out := FormatMarkdown(sum)
	if !strings.Contains(out, "| Final State | HEALTHY |") || !strings.Contains(out, "| Attempts | 3 |") {
		t.Fatalf("unexpected markdown output:\n%s", out)
	}
}
