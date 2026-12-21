package main

import (
	"encoding/json"
	"log"
	"os"
)

type record struct {
	Timestamp  string            `json:"timestamp"`
	Severity   string            `json:"severity"`
	Message    string            `json:"message"`
	TraceID    string            `json:"trace_id"`
	SpanID     string            `json:"span_id"`
	Resource   map[string]string `json:"resource"`
	Attributes map[string]any    `json:"attributes"`
}

func main() {
	value := record{
		Timestamp: "2026-10-06T06:00:00Z",
		Severity:  "INFO",
		Message:   "checkout completed",
		TraceID:   "4bf92f3577b34da6a3ce929d0e0e4736",
		SpanID:    "00f067aa0ba902b7",
		Resource: map[string]string{
			"service.name":                "checkout",
			"service.version":             "2.1.0",
			"service.instance.id":         "checkout-example-1",
			"deployment.environment.name": "test",
		},
		Attributes: map[string]any{
			"http.request.method":       "POST",
			"http.response.status_code": 201,
			"request.id":                "req-example-1",
			"event.sequence":            json.Number("9007199254740993"),
		},
	}

	encoder := json.NewEncoder(os.Stdout)
	if err := encoder.Encode(value); err != nil {
		log.Fatalf("encode telemetry: %v", err)
	}
}
