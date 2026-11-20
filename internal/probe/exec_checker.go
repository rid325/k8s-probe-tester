package probe

import (
	"context"
	"os/exec"
	"time"
)

// ExecChecker runs a local command as a Kubernetes-style exec probe.
type ExecChecker struct {
	Command []string
	Timeout time.Duration
}

// Check executes the configured command and treats exit code 0 as healthy.
func (e *ExecChecker) Check(ctx context.Context, attempt int) Result {
	start := time.Now()
	if len(e.Command) == 0 {
		return Result{
			Attempt:   attempt,
			Timestamp: start,
			Success:   false,
			Latency:   time.Since(start),
			Err:       "exec command must not be empty",
		}
	}
	timeout := e.Timeout
	if timeout <= 0 {
		timeout = time.Second
	}
	pctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(pctx, e.Command[0], e.Command[1:]...)
	err := cmd.Run()
	latency := time.Since(start)
	if err != nil {
		return Result{
			Attempt:   attempt,
			Timestamp: start,
			Success:   false,
			Latency:   latency,
			Err:       err.Error(),
		}
	}
	return Result{
		Attempt:   attempt,
		Timestamp: start,
		Success:   true,
		Latency:   latency,
	}
}
