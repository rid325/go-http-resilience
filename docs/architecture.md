# Architecture

Compose layers from outer to inner:

1. `ratelimit.Bucket` caps outbound traffic.
2. `breaker.RoundTripper` fails fast when an upstream is unhealthy.
3. `retry.RoundTripper` retries idempotent transient errors with jittered backoff.
4. `faulttest.Injector` validates behavior inside `httptest` integration tests.
