package probe

import (
	"errors"
	"fmt"
	"time"
)

// Kind identifies the probe protocol.
type Kind string

const (
	KindHTTP Kind = "http"
	KindTCP  Kind = "tcp"
)

// State represents the simulated Kubernetes container probe state.
type State string

const (
	StateUnknown   State = "UNKNOWN"
	StateHealthy   State = "HEALTHY"
	StateUnhealthy State = "UNHEALTHY"
)

// Config mirrors core Kubernetes probe timing and threshold settings.
type Config struct {
	Kind             Kind
	Target           string
	Timeout          time.Duration
	Period           time.Duration
	FailureThreshold int
	SuccessThreshold int
	ExpectedStatus   int
}

// Validate checks that probe configuration values are usable.
func (c Config) Validate() error {
	if c.Kind != KindHTTP && c.Kind != KindTCP {
		return fmt.Errorf("unsupported probe kind: %q", c.Kind)
	}
	if c.Target == "" {
		return errors.New("probe target must not be empty")
	}
	if c.Timeout <= 0 {
		return errors.New("timeout must be greater than zero")
	}
	if c.Period < 0 {
		return errors.New("period must not be negative")
	}
	if c.FailureThreshold < 1 {
		return errors.New("failure threshold must be at least 1")
	}
	if c.SuccessThreshold < 1 {
		return errors.New("success threshold must be at least 1")
	}
	if c.Kind == KindHTTP && c.ExpectedStatus != 0 && (c.ExpectedStatus < 100 || c.ExpectedStatus > 599) {
		return fmt.Errorf("invalid expected HTTP status: %d", c.ExpectedStatus)
	}
	return nil
}

// Result captures the outcome of a single probe execution.
type Result struct {
	Attempt    int           `json:"attempt"`
	Timestamp  time.Time     `json:"timestamp"`
	Success    bool          `json:"success"`
	StatusCode int           `json:"status_code,omitempty"`
	Latency    time.Duration `json:"latency"`
	Err        string        `json:"error,omitempty"`
	State      State         `json:"state"`
}
