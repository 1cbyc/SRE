package checker

import (
	"fmt"
	"strings"
	"testing"
)

const validRecord = `{"timestamp":"2026-09-10T20:30:00.123Z","severity":"INFO","message":"request completed","trace_id":"4bf92f3577b34da6a3ce929d0e0e4736","span_id":"00f067aa0ba902b7","resource":{"service.name":"orders","service.version":"1.4.2","service.instance.id":"orders-7f9","deployment.environment.name":"staging"},"attributes":{"http.response.status_code":200}}`

func TestCheckAcceptsRecords(t *testing.T) {
	result, err := Check(strings.NewReader(validRecord + "\n\n" + validRecord + "\n"))
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Records != 2 {
		t.Fatalf("Records = %d, want 2", result.Records)
	}
}

func TestCheckRejectsUnsafeRecords(t *testing.T) {
	tests := []struct {
		name    string
		replace string
		with    string
		want    string
	}{
		{"unknown field", `"message":`, `"extra":true,"message":`, "unknown field"},
		{"bad timestamp", "2026-09-10T20:30:00.123Z", "yesterday", "timestamp"},
		{"bad severity", `"INFO"`, `"NOTICE"`, "severity"},
		{"empty message", "request completed", " ", "message"},
		{"missing resource", `"orders"`, `""`, "service.name"},
		{"missing span", `,"span_id":"00f067aa0ba902b7"`, ``, "appear together"},
		{"uppercase trace", "4bf92f3577b34da6a3ce929d0e0e4736", "4BF92F3577B34DA6A3CE929D0E0E4736", "lowercase"},
		{"zero span", "00f067aa0ba902b7", "0000000000000000", "non-zero"},
		{"secret key", `"http.response.status_code":200`, `"password":"unsafe"`, "forbidden"},
		{"qualified secret key", `"http.response.status_code":200`, `"app.auth_token":"unsafe"`, "forbidden"},
		{"API key", `"http.response.status_code":200`, `"api_key":"unsafe"`, "forbidden"},
		{"nested attribute", `"http.response.status_code":200`, `"nested":{"key":"value"}`, "scalar"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := strings.Replace(validRecord, test.replace, test.with, 1)
			_, err := Check(strings.NewReader(input))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Check() error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestCheckBoundsResourceAttributes(t *testing.T) {
	attributes := make([]string, 0, maxResourceCount+1)
	for index := 0; index <= maxResourceCount; index++ {
		attributes = append(attributes, fmt.Sprintf("%q:%q", fmt.Sprintf("custom.%d", index), "value"))
	}
	input := strings.Replace(validRecord, `"service.name":"orders"`, `"service.name":"orders",`+strings.Join(attributes, ","), 1)
	if _, err := Check(strings.NewReader(input)); err == nil || !strings.Contains(err.Error(), "resource attributes exceed") {
		t.Fatalf("Check() error = %v", err)
	}
}

func TestCheckPreservesLargeIntegerAsScalar(t *testing.T) {
	input := strings.Replace(validRecord, `"http.response.status_code":200`, `"event.sequence":9007199254740993`, 1)
	if _, err := Check(strings.NewReader(input)); err != nil {
		t.Fatalf("Check() error = %v", err)
	}
}

func TestCheckRejectsMultipleValuesOnOneLine(t *testing.T) {
	if _, err := Check(strings.NewReader(validRecord + ` {}`)); err == nil || !strings.Contains(err.Error(), "multiple") {
		t.Fatalf("Check() error = %v", err)
	}
}

func TestCheckRejectsEmptyAndOversizedInput(t *testing.T) {
	if _, err := Check(strings.NewReader("\n")); err == nil {
		t.Fatal("Check() accepted empty input")
	}
	large := fmt.Sprintf(`{"message":%q}`, strings.Repeat("x", maxLineBytes))
	if _, err := Check(strings.NewReader(large)); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("Check() oversized error = %v", err)
	}
}

func TestCheckRejectsQueryAndCredentialsInURL(t *testing.T) {
	for _, unsafeURL := range []string{"https://example.test/path?token=value", "https://user:pass@example.test/path"} {
		input := strings.Replace(validRecord, `"http.response.status_code":200`, `"url.full":"`+unsafeURL+`"`, 1)
		if _, err := Check(strings.NewReader(input)); err == nil || !strings.Contains(err.Error(), "url.full") {
			t.Fatalf("Check() error = %v for %q", err, unsafeURL)
		}
	}
}
