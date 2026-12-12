# Testing Guide

Use `faulttest.SequenceHandler` with `httptest.NewServer` to reproduce deterministic transient failure sequences without sleeps:

- Inject `429` followed by `200` to verify `Retry-After` handling.
- Inject repeated `503` responses to confirm `breaker.RoundTripper` opens and fails fast.
- Always run tests with `go test -race ./...`.
