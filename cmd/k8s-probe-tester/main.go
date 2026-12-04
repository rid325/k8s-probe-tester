package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rid325/k8s-probe-tester/internal/probe"
	"github.com/rid325/k8s-probe-tester/internal/report"
)

func main() {
	mode := flag.String("mode", "http", "probe mode: http or tcp")
	target := flag.String("target", "", "target URL (http) or host:port (tcp)")
	timeout := flag.Duration("timeout", 2*time.Second, "per-probe timeout")
	period := flag.Duration("period", 1*time.Second, "delay between probe attempts")
	attempts := flag.Int("attempts", 5, "number of probe attempts to execute")
	failures := flag.Int("failure-threshold", 3, "consecutive failures before UNHEALTHY")
	successes := flag.Int("success-threshold", 1, "consecutive successes before HEALTHY")
	expectedStatus := flag.Int("status", 0, "expected HTTP status code (0 allows 2xx-3xx)")
	asJSON := flag.Bool("json", false, "output report as JSON")
	flag.Parse()

	cfg := probe.Config{
		Kind:             probe.Kind(*mode),
		Target:           *target,
		Timeout:          *timeout,
		Period:           *period,
		FailureThreshold: *failures,
		SuccessThreshold: *successes,
		ExpectedStatus:   *expectedStatus,
	}

	var checker probe.Checker
	switch cfg.Kind {
	case probe.KindHTTP:
		checker = &probe.HTTPChecker{
			Target:         cfg.Target,
			Timeout:        cfg.Timeout,
			ExpectedStatus: cfg.ExpectedStatus,
		}
	case probe.KindTCP:
		checker = &probe.TCPChecker{
			Addr:    cfg.Target,
			Timeout: cfg.Timeout,
		}
	default:
		fmt.Fprintf(os.Stderr, "unsupported mode %q (use http or tcp)\n", *mode)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sum, err := probe.Run(ctx, checker, cfg, *attempts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "probe run failed: %v\n", err)
		os.Exit(1)
	}

	if *asJSON {
		out, err := report.FormatJSON(sum)
		if err != nil {
			fmt.Fprintf(os.Stderr, "format json: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(out)
	} else {
		fmt.Print(report.FormatText(sum))
	}
	if sum.FinalState != probe.StateHealthy {
		os.Exit(1)
	}
}
