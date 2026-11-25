# go-http-resilience

A standard-library Go toolkit for resilient HTTP clients and fault-injection testing.

## Packages

- `retry`: exponential backoff with jitter, `Retry-After` parsing, and retryable `http.RoundTripper`
- `breaker`: thread-safe circuit breaker (`Closed`, `Open`, `HalfOpen`)
- `ratelimit`: token-bucket rate limiter with injectable clock
- `faulttest`: `httptest` middleware for injecting latency and transient errors

## Run tests

```bash
go test -race -v ./...
```
