# Troubleshooting Probes

## Frequent CrashLoopBackOff on Startup

Add a `startupProbe` with enough budget (`failureThreshold * periodSeconds`) to cover cold-start initialization before `livenessProbe` begins killing the container.

## Intermittent 503 During Rolling Updates

Ensure `readinessProbe` has a short `periodSeconds` and pair it with a `preStop` sleep hook so EndpointSlice propagation drains traffic cleanly.
