package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func runCommand(t *testing.T, command func([]string) int, args ...string) (string, int) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stdout")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = f
	defer func() { os.Stdout = stdout }()
	code := command(args)
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data), code
}

func TestCheckJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	for _, strict := range []bool{false, true} {
		args := []string{server.URL, "--json"}
		wantCode := 0
		if strict {
			args = append(args, "--strict")
			wantCode = 1
		}
		output, code := runCommand(t, handleCheck, args...)
		var result map[string]any
		if err := json.Unmarshal([]byte(output), &result); err != nil {
			t.Fatalf("invalid check output %q: %v", output, err)
		}
		if code != wantCode || result["healthy"] != false || result["status_code"] != 503.0 ||
			result["url"] != server.URL || result["size_bytes"] != 0.0 || result["ssl_expiry_days"] != nil {
			t.Fatalf("check %v returned %d, %s", args, code, output)
		}
	}

	output, code := runCommand(t, handleCheck, server.URL)
	if code != 0 || !strings.Contains(output, "Pinging") || !strings.Contains(output, "503 Service Unavailable") {
		t.Fatalf("unexpected default output: %d, %s", code, output)
	}
}

func TestListJSON(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/down" {
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	defer server.Close()

	sites := []Site{{Name: "up", URL: server.URL}, {Name: "down", URL: server.URL + "/down"}}
	if err := SaveSites(sites); err != nil {
		t.Fatal(err)
	}
	output, code := runCommand(t, handleList, "--strict", "--json")
	var results []map[string]any
	if err := json.Unmarshal([]byte(output), &results); err != nil {
		t.Fatalf("invalid list output %q: %v", output, err)
	}
	if code != 1 || len(results) != 2 || results[0]["name"] != "up" || results[0]["healthy"] != true ||
		results[1]["name"] != "down" || results[1]["healthy"] != false {
		t.Fatalf("unexpected list result: %d, %s", code, output)
	}
	if err := SaveSites([]Site{}); err != nil {
		t.Fatal(err)
	}
	output, code = runCommand(t, handleList, "--json")
	if code != 0 || strings.TrimSpace(output) != "[]" {
		t.Fatalf("expected an empty JSON array, got %d, %q", code, output)
	}
}

func TestJSONMetrics(t *testing.T) {
	result := CheckResult{StatusCode: 200, Latency: 1500 * time.Microsecond, SSLExpiryDays: 0}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if fields["latency_ms"] != 1.5 || fields["ssl_expiry_days"] != 0.0 || fields["error"] != nil {
		t.Fatalf("unexpected metrics: %s", data)
	}

	data, err = json.Marshal(CheckResult{Error: errors.New("connection refused")})
	if err != nil {
		t.Fatal(err)
	}
	var failed map[string]any
	if err := json.Unmarshal(data, &failed); err != nil {
		t.Fatal(err)
	}
	if failed["error"] != "connection refused" || failed["healthy"] != false ||
		failed["status_code"] != nil || failed["size_bytes"] != nil {
		t.Fatalf("unexpected failure: %s", data)
	}
}
