package report

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/rid325/k8s-probe-tester/internal/probe"
)

// FormatJSON renders the probe summary as indented JSON.
func FormatJSON(sum probe.Summary) (string, error) {
	b, err := json.MarshalIndent(sum, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// FormatText renders a concise human-readable probe report.
func FormatText(sum probe.Summary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Attempts: %d | OK: %d | Fail: %d | Transitions: %d | Flapping: %t\n",
		sum.Total, sum.Succeeded, sum.Failed, sum.Transitions, sum.Flapping)
	fmt.Fprintf(&b, "Final State: %s | Avg Latency: %s\n",
		sum.FinalState, sum.AvgLatency.Round(time.Microsecond))
	for _, r := range sum.Results {
		status := "PASS"
		if !r.Success {
			status = "FAIL"
		}
		line := fmt.Sprintf("  #%d [%s] state=%-9s latency=%s",
			r.Attempt, status, r.State, r.Latency.Round(time.Microsecond))
		if r.StatusCode > 0 {
			line += fmt.Sprintf(" code=%d", r.StatusCode)
		}
		if r.Err != "" {
			line += fmt.Sprintf(" err=%s", r.Err)
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}
