# calculator-service

Demo calculator HTTP service with unit and integration tests. It is the demo product used to show how
regulatory documentation (operations concept, test concept) is written based on the templates in the
[regulatory](https://github.com/kdrblkbs/regulatory) repository.

## API

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/calculate` | Evaluate `add`, `subtract`, `multiply` or `divide` on two operands |
| `GET`  | `/healthz` | Liveness check |

```sh
$ curl -s -X POST localhost:8080/api/v1/calculate -d '{"operation":"divide","a":1,"b":4}'
{"result":0.25}
```

| Status | Meaning |
|--------|---------|
| 200 | `{"result": <number>}` |
| 400 | Malformed JSON, unknown fields or missing operands |
| 413 | Request body larger than 1 KiB |
| 422 | Division by zero, unknown operation or non-finite number |

Every error response has the form `{"error": "<message>"}`. Every request is logged as one JSON line
on stdout.

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | TCP port to listen on |

The service stops gracefully on `SIGTERM` / `SIGINT`.

## Development

```sh
make build              # bin/calculator
make test               # unit tests (internal/...)
make test-integration   # builds the binary, starts it and tests it over HTTP
make coverage           # unit test coverage
make lint               # gofmt + go vet
docker build -t calculator-service .
```

## Tests

| Level | Location | What is tested |
|-------|----------|----------------|
| Unit | `internal/calc` | Arithmetic and error handling |
| Unit | `internal/api` | HTTP handler, status codes, JSON encoding, request logging (in-process via `httptest`) |
| Integration | `integration/` (build tag `integration`) | The compiled binary as a separate process: all operations over real HTTP, error responses, log output, graceful shutdown |

Requirements are listed in [REQUIREMENTS.md](REQUIREMENTS.md). Test names and comments reference
requirement IDs (`REQ-xxx`) for traceability. CI (`.github/workflows/ci.yml`) runs lint, unit and
integration tests on every pull request.
