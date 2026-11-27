package probe

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// Checker executes a single health probe attempt.
type Checker interface {
	Check(ctx context.Context, attempt int) Result
}

// HTTPChecker probes an HTTP endpoint and validates its status code.
type HTTPChecker struct {
	Target         string
	Timeout        time.Duration
	ExpectedStatus int
	Client         *http.Client
}

// Check performs one HTTP GET probe against the configured target.
func (h *HTTPChecker) Check(ctx context.Context, attempt int) Result {
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: h.Timeout}
	}
	pctx, cancel := context.WithTimeout(ctx, h.Timeout)
	defer cancel()

	start := time.Now()
	req, err := http.NewRequestWithContext(pctx, http.MethodGet, h.Target, nil)
	if err != nil {
		return Result{
			Attempt:   attempt,
			Timestamp: start,
			Success:   false,
			Latency:   time.Since(start),
			Err:       err.Error(),
		}
	}

	resp, err := client.Do(req)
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
	defer resp.Body.Close()

	ok := resp.StatusCode >= 200 && resp.StatusCode < 400
	if h.ExpectedStatus != 0 {
		ok = resp.StatusCode == h.ExpectedStatus
	}

	res := Result{
		Attempt:    attempt,
		Timestamp:  start,
		Success:    ok,
		StatusCode: resp.StatusCode,
		Latency:    latency,
	}
	if !ok {
		res.Err = fmt.Sprintf("unexpected status code %d", resp.StatusCode)
	}
	return res
}

// TCPChecker verifies that a TCP socket accepts connections within Timeout.
type TCPChecker struct {
	Addr    string
	Timeout time.Duration
	Dialer  *net.Dialer
}

// Check performs one TCP dial probe against Addr.
func (t *TCPChecker) Check(ctx context.Context, attempt int) Result {
	dialer := t.Dialer
	if dialer == nil {
		dialer = &net.Dialer{Timeout: t.Timeout}
	}
	pctx, cancel := context.WithTimeout(ctx, t.Timeout)
	defer cancel()

	start := time.Now()
	conn, err := dialer.DialContext(pctx, "tcp", t.Addr)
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
	_ = conn.Close()

	return Result{
		Attempt:   attempt,
		Timestamp: start,
		Success:   true,
		Latency:   latency,
	}
}
