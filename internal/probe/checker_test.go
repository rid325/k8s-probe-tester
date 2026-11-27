package probe

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPCheckerSuccessAndFailure(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
	}))
	defer srv.Close()

	c := &HTTPChecker{Target: srv.URL, Timeout: time.Second, ExpectedStatus: http.StatusOK}
	res := c.Check(context.Background(), 1)
	if !res.Success || res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 success, got %+v", res)
	}

	status = http.StatusServiceUnavailable
	res = c.Check(context.Background(), 2)
	if res.Success || res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 failure, got %+v", res)
	}
}

func TestHTTPCheckerTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := &HTTPChecker{Target: srv.URL, Timeout: 30 * time.Millisecond}
	res := c.Check(context.Background(), 1)
	if res.Success || res.Err == "" {
		t.Fatalf("expected timeout failure, got %+v", res)
	}
}

func TestTCPChecker(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	defer ln.Close()

	c := &TCPChecker{Addr: addr, Timeout: 200 * time.Millisecond}
	if res := c.Check(context.Background(), 1); !res.Success {
		t.Fatalf("expected tcp probe success, got %+v", res)
	}

	_ = ln.Close()
	if res := c.Check(context.Background(), 2); res.Success {
		t.Fatalf("expected tcp probe failure on closed listener, got %+v", res)
	}
}
