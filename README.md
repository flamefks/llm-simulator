# LLM Stream Simulator

Small Go server that demonstrates progressive LLM-style response streaming.
The project exposes an HTTP endpoint that accepts a prompt, simulates an LLM by
splitting the generated answer into delayed word chunks, and streams those
chunks back to the client as they become available.

## Requirements

- Go 1.24.4 or newer

## Run

```bash
go run ./cmd/server
```

By default the server listens on:

```text
localhost:8080
```

You can override runtime settings with environment variables:

```bash
HTTP_ADDRESS=localhost:9000 LLM_GENERATE_INTERVAL=150ms LOG_LEVEL=debug go run ./cmd/server
```

On Windows PowerShell:

```powershell
$env:HTTP_ADDRESS = "localhost:9000"
$env:LLM_GENERATE_INTERVAL = "150ms"
$env:LOG_LEVEL = "debug"
go run ./cmd/server
```

## Endpoints

### Health check

```http
GET /health
```

Example:

```bash
curl http://localhost:8080/health
```

Expected response:

```text
OK
```

### Streaming LLM response

```http
POST /llm/stream
Content-Type: application/json
Accept: text/event-stream
```

Request body:

```json
{
  "prompt": "Write a short product description"
}
```

Example with curl:

```bash
curl -N -X POST http://localhost:8080/llm/stream \
  -H "Content-Type: application/json" \
  -H "Accept: text/event-stream" \
  -d '{"prompt":"Write a short product description"}'
```

The `-N` flag disables curl output buffering so chunks are displayed as soon as
the server flushes them.

## Stream format

The server returns one JSON object per streamed chunk.

Token chunk:

```json
{"type":"token","content":"Simulated "}
```

Completion chunk:

```json
{"type":"done"}
```

The response is generated incrementally. With the default configuration, each
word is delayed by `300ms`, which makes the progressive streaming behavior easy
to observe in a terminal.

## Error handling

The endpoint validates basic request errors before opening the stream:

- `405 Method Not Allowed` for non-POST requests to `/llm/stream`
- `400 Bad Request` for invalid JSON bodies
- `422 Unprocessable Entity` when `prompt` is empty
- `500 Internal Server Error` if the HTTP writer does not support streaming

Example invalid request:

```bash
curl -i -X POST http://localhost:8080/llm/stream \
  -H "Content-Type: application/json" \
  -d '{"prompt":""}'
```

## Implementation notes

- The streaming endpoint is registered at `/llm/stream`.
- The simulated LLM implementation lives in `internal/simulator`.
- Transport-level request validation and chunk flushing live in
  `internal/transport`.
- The stream terminates with a final `{"type":"done"}` message.
- If the client disconnects, request context cancellation stops generation and
  releases the generator goroutine.
