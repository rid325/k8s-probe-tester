# k8s-probe-tester

A zero-dependency Go CLI and library for testing and simulating Kubernetes
`livenessProbe`, `readinessProbe`, and `startupProbe` configurations.

## Features

- HTTP and TCP probe execution with configurable timeouts
- Kubernetes threshold state-machine simulation (`failureThreshold`, `successThreshold`)
- Flap detection for unstable endpoints
- Plain-text and JSON summary reporting

## Usage

```bash
go test -v ./...
go run ./cmd/k8s-probe-tester -mode http -url http://localhost:8080/healthz -attempts 10
```
