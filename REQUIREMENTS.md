# Software Requirements

Requirement IDs are referenced in test names and comments (`REQ-xxx`) to provide traceability from
requirement to test case.

| ID | Requirement | Verified by |
|----|-------------|-------------|
| REQ-001 | The service shall add two numbers. | unit, integration |
| REQ-002 | The service shall subtract the second number from the first. | unit, integration |
| REQ-003 | The service shall multiply two numbers. | unit, integration |
| REQ-004 | The service shall divide the first number by the second. | unit, integration |
| REQ-005 | Division by zero shall be rejected with HTTP 422 and an error message. | unit, integration |
| REQ-006 | Unknown operations shall be rejected with HTTP 422 and an error message. | unit, integration |
| REQ-007 | Non-finite operands or results (NaN, ±Inf, overflow) shall be rejected. | unit |
| REQ-008 | The service shall offer `POST /api/v1/calculate` accepting and returning JSON; malformed requests shall be rejected with HTTP 400. | unit, integration |
| REQ-009 | The service shall expose `GET /healthz` for liveness monitoring. | unit, integration (startup) |
| REQ-010 | The service shall write one structured JSON log line per request to stdout. | unit, integration |
| REQ-011 | Request bodies larger than 1 KiB shall be rejected with HTTP 413. | unit |
| REQ-012 | The service shall shut down gracefully on SIGTERM/SIGINT. | integration |
