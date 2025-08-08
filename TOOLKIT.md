## Title & Objective
Getting Started with Go + Gin – A Beginner’s Guide

- What: Build and run a minimal REST API using Go and the Gin web framework.
- Why: Learn a modern, fast, typed language and a popular microservice framework.
- End goal: Start a server and return JSON at `/`, plus a health check at `/healthz`.

## Quick Summary of the Technology
- What is Go? A statically typed, compiled language designed at Google. Great for servers, CLI tools, and concurrency.
- What is Gin? A fast, minimalist HTTP web framework for Go.
- Where is it used? Backend services, APIs, gateways, internal tools.
- Real-world example: Many companies build microservices in Go due to speed and simplicity.

## System Requirements
- OS: macOS/Linux/Windows
- Tools: Go 1.20+; any editor (VS Code recommended)
- Optional: `curl` for testing, `jq` for pretty-printing JSON

## Installation & Setup Instructions
1. Install Go from the official site and ensure `go version` works.
2. Run the project:

```bash
go run .
```

3. Test the endpoints:

```bash
curl -s http://localhost:8080 | jq .
curl -s http://localhost:8080/healthz
```

4. Build a binary (optional):

```bash
go build -o ai-cap
./ai-cap
```

5. Change port (optional):

```bash
PORT=9090 go run .
```

## Minimal Working Example
- What it does: Serves two routes using Gin.
  - `GET /` → JSON greeting and metadata
  - `GET /healthz` → plain text `ok`

Key code (from `main.go`):

```go
router := gin.Default()
router.GET("/", func(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "message": "Hello, Moringa! 👋",
        "tech":    "Go + Gin",
        "hint":    "Try GET /healthz",
    })
})
router.GET("/healthz", func(c *gin.Context) {
    c.String(http.StatusOK, "ok")
})
```

Expected output:
```json
{"message":"Hello, Moringa! 👋","tech":"Go + Gin","hint":"Try GET /healthz"}
```

## AI Prompt Journal
- Prompt: "Give me a step-by-step guide to create a Hello World REST API in Go using Gin. Include run and test commands."
  - Link: [Moringa AI Prompt Portal](https://ai.moringaschool.com)
  - Response summary: Provided initialization, routing, and run steps. Highlighted `go run .` and `curl` tests.
  - Evaluation: Very helpful for scaffolding quickly.

- Prompt: "Show how to read a PORT environment variable in Go with a default fallback."
  - Link: [Moringa AI Prompt Portal](https://ai.moringaschool.com)
  - Response summary: Suggested `os.Getenv` and a helper `getPort()`.
  - Evaluation: Helpful; clean and idiomatic.

- Prompt: "What is a simple health check endpoint pattern in Gin?"
  - Link: [Moringa AI Prompt Portal](https://ai.moringaschool.com)
  - Response summary: `GET /healthz` returning `200 ok` as text.
  - Evaluation: Clear and concise.

## Common Issues & Fixes
- Go not installed / wrong PATH
  - Symptom: `command not found: go`
  - Fix: Install Go; ensure `go version` works; restart terminal.

- Port already in use
  - Symptom: `address already in use` on startup
  - Fix: Stop other servers or change port: `PORT=9090 go run .`

- Dependency download issues
  - Symptom: Network errors on first run/build
  - Fix: Retry with stable internet; run `go env -w GOPROXY=https://proxy.golang.org,direct` if needed.

## References
- Official Go docs: https://go.dev/doc/
- Gin documentation: https://gin-gonic.com/
- Go by Example: https://gobyexample.com/
- Tour of Go: https://go.dev/tour

## Testing & Iteration Notes
- Peers tested by running `go run .` and hitting the two endpoints.
- Iterated on messages and added a health endpoint for better observability. 