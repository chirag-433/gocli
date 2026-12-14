# gocli

A lightweight, fast, and practical **Website & REST API Health Monitor** built in Go.

No bloated third-party dependencies—built entirely using the Go standard library (`net/http`, `crypto/tls`, goroutines, and channels).

---

## Features

- **Instant Status Checks**: Check status codes (200, 404, 500), response latency, and payload sizes.
- **SSL/TLS Certificate Tracker**: Automatically inspects HTTPS certificates and calculates days remaining until expiration.
- **Concurrent Multi-Endpoint Probing**: Uses Go goroutines (`sync.WaitGroup`) to check multiple saved endpoints simultaneously in milliseconds.
- **Persistent JSON Storage**: Easily add and remove target endpoints saved in `~/.gocli/sites.json`.
- **Live Watch Mode**: Continuously monitor your APIs and microservices with customizable intervals (`5s`, `10s`, `1m`).
- **Colorized Terminal Output**: Clean ANSI-formatted status badges and tab-aligned summary tables.
- **Zero External Dependencies**: Compiles to a single static standalone binary.

---

## Installation & Build

Ensure you have [Go](https://go.dev/dl/) installed (1.20+ recommended).

```bash
# Clone the repository
git clone https://github.com/chirag-433/gocli.git
cd gocli

# Build the executable
go build -o gocli .
```

On Windows, this produces `gocli.exe`.

---

## Usage & Commands

### 1. Check a Single Endpoint
Check any URL on the fly:
```bash
gocli check https://google.com
# or check a local server
gocli check localhost:8080/health

# Return a failing exit code for network errors or non-2xx responses
gocli check --strict https://api.example.com/health
```

**Output:**
```text
Pinging https://google.com...

Target URL:    https://google.com
Status:        [200 OK]
Latency:       112ms
Payload Size:  83.8 KB
SSL Cert:      Valid (expires in 59 days)
```

---

### 2. List & Probe All Saved Endpoints
Concurrently tests all saved endpoints and displays an aligned status table:
By default, `list` displays endpoint status without changing the command's exit code. Use `--strict` to return a failing exit code if any endpoint has a network error or a status outside 200–299:
```bash
gocli list
gocli list --strict
```

**Output:**
```text
Checking 3 endpoint(s)...

STATUS      NAME             LATENCY    SSL EXPIRY    URL
------      ----             -------    ----------    ---
[200 OK]    google           115ms      59 days       https://google.com
[200 OK]    github           209ms      87 days       https://github.com
[200 OK]    cloudflare-dns   45ms       109 days      https://1.1.1.1

Summary: 3/3 online
```

#### JSON output for scripts and CI

Use `--json` with `check` for one result object or `list` for an array in
saved order. An empty list produces `[]`. Progress messages and terminal
colors are omitted, so you can save the output directly.

```bash
gocli check --json http://localhost:8080/health
gocli list --json --strict > health.json
```

Here is a sample result for a successful check with an empty response body.

```json
{
  "name": "target",
  "url": "http://localhost:8080/health",
  "healthy": true,
  "latency_ms": 1.5,
  "status_code": 204,
  "status_text": "204 No Content",
  "size_bytes": 0
}
```

Each result includes `name`, `url`, `healthy`, and `latency_ms`. A 2xx
response is healthy. HTTP responses include the status and size, with
`ssl_expiry_days` and `server_name` when available. Network failures include
an `error` message and omit the response fields.

With `--strict`, the CLI writes the complete report and exits with code 1
if any endpoint is unhealthy. Without it, unhealthy endpoints still appear
in the report and the command exits with code 0. Invalid arguments exit
with code 2 and print usage to stderr.

---

### 3. Add an Endpoint to Monitor
Save endpoints that you want to monitor regularly:
```bash
gocli add my-api https://api.github.com
```

---

### 4. Remove an Endpoint
```bash
gocli remove my-api
```

---

### 5. Live Monitoring (Watch Mode)
Continuously poll all endpoints at regular intervals:
```bash
# Default interval is 5 seconds
gocli watch

# Custom interval
gocli watch 10s
```

Press `Ctrl+C` at any time to gracefully stop monitoring.

### 6. Show the CLI version
```bash
gocli version
# or
gocli --version
```

---



## Project Structure

```text
gocli/
├── main.go          # CLI entrypoint, argument parsing, commands (check, list, add, remove, watch)
├── checker.go       # HTTP client probe logic, SSL certificate inspector, and metrics
├── json.go          # JSON output for check and list
├── json_test.go     # JSON fields, command output, and exit codes
├── storage.go       # JSON persistence for saved endpoints in ~/.gocli/sites.json
├── checker_test.go  # Unit tests using standard net/http/httptest
├── go.mod           # Go module definition
└── README.md        # Documentation
```

---

## License
MIT
