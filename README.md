# Go code sample: minimal JSON API (stdlib only)

Small Go 1.22+ sample that demonstrates:

- `cmd/` entrypoint + `internal/` packages
- stdlib `net/http` routing with path variables (`/todos/{id}`)
- JSON request/response helpers
- an in-memory store with unit tests
- graceful shutdown

## Run

```bash
go run ./cmd/server
```

Then in another terminal:

```bash
curl -s http://127.0.0.1:8080/healthz
curl -s -X POST http://127.0.0.1:8080/todos -H 'Content-Type: application/json' -d '{"title":"learn go"}'
curl -s http://127.0.0.1:8080/todos
```

## Test

```bash
go test ./...
```
