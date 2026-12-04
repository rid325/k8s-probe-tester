package report

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/rid325/k8s-probe-tester/internal/probe"
)

func TestFormatTextAndJSON(t *testing.T) {
	sum := probe.Summary{
		Total:       2,
		Succeeded:   1,
		Failed:      1,
		Transitions: 1,
		FinalState:  probe.StateUnhealthy,
		AvgLatency:  15 * time.Millisecond,
		Results: []probe.Result{
			{Attempt: 1, Success: true, StatusCode: 200, Latency: 10 * time.Millisecond, State: probe.StateHealthy},
			{Attempt: 2, Success: false, StatusCode: 503, Latency: 20 * time.Millisecond, State: probe.StateUnhealthy, Err: "unexpected status code 503"},
		},
	}

	txt := FormatText(sum)
	if !strings.Contains(txt, "Final State: UNHEALTHY") || !strings.Contains(txt, "#2 [FAIL]") {
		t.Fatalf("unexpected text output:\n%s", txt)
	}

	raw, err := FormatJSON(sum)
	if err != nil {
		t.Fatalf("FormatJSON: %v", err)
	}
	var decoded probe.Summary
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		t.Fatalf("invalid json output: %v", err)
	}
	if decoded.Total != 2 || decoded.FinalState != probe.StateUnhealthy {
		t.Fatalf("unexpected decoded summary: %+v", decoded)
	}
}
