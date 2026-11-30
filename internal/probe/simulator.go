package probe

import (
	"context"
	"time"
)

// Summary aggregates metrics across a probe simulation run.
type Summary struct {
	Total       int           `json:"total"`
	Succeeded   int           `json:"succeeded"`
	Failed      int           `json:"failed"`
	Transitions int           `json:"transitions"`
	Flapping    bool          `json:"flapping"`
	FinalState  State         `json:"final_state"`
	AvgLatency  time.Duration `json:"avg_latency"`
	Results     []Result      `json:"results"`
}

// StateMachine tracks consecutive probe outcomes using K8s thresholds.
type StateMachine struct {
	failureThreshold int
	successThreshold int
	state            State
	consecutiveOK    int
	consecutiveFail  int
	transitions      int
}

// NewStateMachine constructs a StateMachine for the provided thresholds.
func NewStateMachine(failureThreshold, successThreshold int) *StateMachine {
	if failureThreshold < 1 {
		failureThreshold = 1
	}
	if successThreshold < 1 {
		successThreshold = 1
	}
	return &StateMachine{
		failureThreshold: failureThreshold,
		successThreshold: successThreshold,
		state:            StateUnknown,
	}
}

// Record applies a single probe outcome and returns the updated state.
func (s *StateMachine) Record(success bool) State {
	prev := s.state
	if success {
		s.consecutiveOK++
		s.consecutiveFail = 0
		if s.state != StateHealthy && s.consecutiveOK >= s.successThreshold {
			s.state = StateHealthy
		}
	} else {
		s.consecutiveFail++
		s.consecutiveOK = 0
		if s.state != StateUnhealthy && s.consecutiveFail >= s.failureThreshold {
			s.state = StateUnhealthy
		}
	}
	if prev != StateUnknown && s.state != prev {
		s.transitions++
	}
	return s.state
}

// Run executes attempts against checker and summarizes Kubernetes state transitions.
func Run(ctx context.Context, checker Checker, cfg Config, attempts int) (Summary, error) {
	if err := cfg.Validate(); err != nil {
		return Summary{}, err
	}
	sm := NewStateMachine(cfg.FailureThreshold, cfg.SuccessThreshold)
	var sum Summary
	var totalLatency time.Duration

	for i := 1; i <= attempts; i++ {
		if ctx.Err() != nil {
			return sum, ctx.Err()
		}
		res := checker.Check(ctx, i)
		res.State = sm.Record(res.Success)
		sum.Results = append(sum.Results, res)
		sum.Total++
		totalLatency += res.Latency
		if res.Success {
			sum.Succeeded++
		} else {
			sum.Failed++
		}
		if i < attempts && cfg.Period > 0 {
			timer := time.NewTimer(cfg.Period)
			select {
			case <-ctx.Done():
				timer.Stop()
				return sum, ctx.Err()
			case <-timer.C:
			}
		}
	}

	sum.Transitions = sm.transitions
	sum.Flapping = sm.transitions >= 2
	sum.FinalState = sm.state
	if sum.Total > 0 {
		sum.AvgLatency = totalLatency / time.Duration(sum.Total)
	}
	return sum, nil
}
