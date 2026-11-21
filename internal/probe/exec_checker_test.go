package probe

import (
	"context"
	"testing"
	"time"
)

func TestExecChecker(t *testing.T) {
	okChecker := &ExecChecker{Command: []string{"true"}, Timeout: time.Second}
	if res := okChecker.Check(context.Background(), 1); !res.Success {
		t.Fatalf("expected true command to succeed, got %+v", res)
	}

	failChecker := &ExecChecker{Command: []string{"false"}, Timeout: time.Second}
	if res := failChecker.Check(context.Background(), 2); res.Success {
		t.Fatalf("expected false command to fail, got %+v", res)
	}

	emptyChecker := &ExecChecker{Timeout: time.Second}
	if res := emptyChecker.Check(context.Background(), 3); res.Success || res.Err == "" {
		t.Fatalf("expected error on empty command, got %+v", res)
	}
}
