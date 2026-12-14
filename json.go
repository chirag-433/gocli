package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// MarshalJSON keeps errors readable and distinguishes missing metrics from zero.
func (r CheckResult) MarshalJSON() ([]byte, error) {
	out := struct {
		Name          string  `json:"name"`
		URL           string  `json:"url"`
		Healthy       bool    `json:"healthy"`
		LatencyMS     float64 `json:"latency_ms"`
		StatusCode    int     `json:"status_code,omitempty"`
		StatusText    string  `json:"status_text,omitempty"`
		SizeBytes     *int64  `json:"size_bytes,omitempty"`
		SSLExpiryDays *int    `json:"ssl_expiry_days,omitempty"`
		ServerName    string  `json:"server_name,omitempty"`
		Error         string  `json:"error,omitempty"`
	}{
		Name:      r.Name,
		URL:       r.URL,
		Healthy:   isHealthy(r),
		LatencyMS: float64(r.Latency.Microseconds()) / 1000,
	}
	if r.Error != nil {
		out.Error = r.Error.Error()
	} else {
		out.StatusCode = r.StatusCode
		out.StatusText = r.StatusText
		out.SizeBytes = &r.SizeBytes
		out.ServerName = r.ServerName
		if r.SSLExpiryDays >= 0 {
			out.SSLExpiryDays = &r.SSLExpiryDays
		}
	}
	return json.Marshal(out)
}

func printJSON(value any) bool {
	if err := json.NewEncoder(os.Stdout).Encode(value); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write JSON: %v\n", err)
		return false
	}
	return true
}
