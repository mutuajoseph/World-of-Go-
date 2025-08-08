# Go + Gin Beginner Toolkit

A minimal REST API using Go and Gin for the Moringa AI Capstone.

## Requirements
- Go 1.20+
- macOS/Linux/Windows

## Quickstart
1. Install Go from the official site.
2. In this folder, run:

```bash
go run .
```

3. In another terminal, test it:

```bash
curl -s http://localhost:8080 | jq .
# or without jq
curl -s http://localhost:8080
curl -s http://localhost:8080/healthz
```

Expected response:

```json
{"message":"Hello, Moringa! 👋","tech":"Go + Gin","hint":"Try GET /healthz"}
```

## Build a binary
```bash
go build -o ai-cap
./ai-cap
```

## Configure port
```bash
PORT=9090 go run .
```

## Project structure
- `main.go`: Minimal API server
- `TOOLKIT.md`: Full toolkit guide with prompts and references
- `README.md`: Quick usage 