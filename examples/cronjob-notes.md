# Batch Workloads & Probes

Kubernetes `Job` and `CronJob` pods generally should not use `readinessProbe` or `livenessProbe` unless they expose a long-running worker endpoint. Prefer exit codes and `backoffLimit` for short-lived batch tasks.
