package probe

import (
	"context"
	"testing"
	"time"
)

type sequenceChecker struct {
	outcomes []bool
	idx      int
}

func (s *sequenceChecker) Check(_ context.Context, attempt int) Result {
	ok := s.outcomes[s.idx%len(s.outcomes)]
	s.idx++
	return Result{
		Attempt: attempt,
		Success: ok,
		Latency: 10 * time.Millisecond,
	}
}

func TestStateMachineThresholds(t *testing.T) {
	sm := NewStateMachine(3, 2)
	if got := sm.Record(true); got != StateUnknown {
		t.Fatalf("expected UNKNOWN after 1 success, got %s", got)
	}
	if got := sm.Record(true); got != StateHealthy {
		t.Fatalf("expected HEALTHY after 2 successes, got %s", got)
	}
	if got := sm.Record(false); got != StateHealthy {
		t.Fatalf("expected HEALTHY after 1 failure, got %s", got)
	}
	if got := sm.Record(false); got != StateHealthy {
		t.Fatalf("expected HEALTHY after 2 failures, got %s", got)
	}
	if got := sm.Record(false); got != StateUnhealthy {
		t.Fatalf("expected UNHEALTHY after 3 failures, got %s", got)
	}
}

func TestRunDetectsFlapping(t *testing.T) {
	cfg := Config{
		Kind:             KindHTTP,
		Target:           "http://example.local/healthz",
		Timeout:          time.Second,
		Period:           0,
		FailureThreshold: 1,
		SuccessThreshold: 1,
	}
	checker := &sequenceChecker{outcomes: []bool{true, false, true, false}}
	sum, err := Run(context.Background(), checker, cfg, 4)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if !sum.Flapping {
		t.Fatalf("expected flapping=true, got %+v", sum)
	}
	if sum.Succeeded != 2 || sum.Failed != 2 || sum.Transitions != 3 {
		t.Fatalf("unexpected summary: %+v", sum)
	}
}
