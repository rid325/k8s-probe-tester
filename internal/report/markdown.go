package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/rid325/k8s-probe-tester/internal/probe"
)

// FormatMarkdown renders a probe summary as a Markdown table.
func FormatMarkdown(sum probe.Summary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "| Metric | Value |\n| :--- | :--- |\n")
	fmt.Fprintf(&b, "| Attempts | %d |\n", sum.Total)
	fmt.Fprintf(&b, "| Succeeded | %d |\n", sum.Succeeded)
	fmt.Fprintf(&b, "| Failed | %d |\n", sum.Failed)
	fmt.Fprintf(&b, "| Transitions | %d |\n", sum.Transitions)
	fmt.Fprintf(&b, "| Flapping | %t |\n", sum.Flapping)
	fmt.Fprintf(&b, "| Final State | %s |\n", sum.FinalState)
	fmt.Fprintf(&b, "| Avg Latency | %s |\n", sum.AvgLatency.Round(time.Microsecond))
	return b.String()
}
