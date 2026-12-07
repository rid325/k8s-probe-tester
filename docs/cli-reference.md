# CLI Reference

| Flag | Default | Description |
| :--- | :--- | :--- |
| `-mode` | `http` | Probe protocol (`http` or `tcp`) |
| `-target` | `""` | Endpoint URL or `host:port` |
| `-timeout` | `2s` | Timeout per probe attempt |
| `-period` | `1s` | Interval between consecutive attempts |
| `-attempts` | `5` | Number of attempts to execute |
| `-failure-threshold` | `3` | Consecutive failures to mark `UNHEALTHY` |
| `-success-threshold` | `1` | Consecutive successes to mark `HEALTHY` |
| `-status` | `0` | Expected HTTP status code (`0` accepts 2xx–3xx) |
| `-json` | `false` | Emit JSON summary output |
