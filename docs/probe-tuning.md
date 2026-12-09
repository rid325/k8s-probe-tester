# Kubernetes Probe Tuning Guide

## Startup vs Readiness vs Liveness

1. **startupProbe**: Protects slow-starting apps from premature liveness restarts.
2. **readinessProbe**: Removes pods from Service endpoints during transient overload.
3. **livenessProbe**: Restarts pods that are deadlocked and cannot self-recover.

## Avoiding Cascading Restarts

- Keep `timeoutSeconds` strictly lower than `periodSeconds`.
- Avoid checking downstream databases directly inside `livenessProbe`.
- Use `successThreshold >= 2` on `readinessProbe` if your service flaps on recovery.
