package checker

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxLineBytes       = 256 * 1024
	maxAttributeCount  = 64
	maxResourceCount   = 64
	maxAttributeKeyLen = 128
	maxStringValueLen  = 4096
)

var forbiddenKeys = map[string]struct{}{
	"access_token":                      {},
	"api_key":                           {},
	"authorization":                     {},
	"cookie":                            {},
	"db.connection_string":              {},
	"enduser.id":                        {},
	"http.request.header.authorization": {},
	"http.request.header.cookie":        {},
	"password":                          {},
	"secret":                            {},
	"set-cookie":                        {},
	"token":                             {},
}

var forbiddenKeySegments = map[string]struct{}{
	"password": {},
	"secret":   {},
	"token":    {},
}

type Record struct {
	Timestamp  string         `json:"timestamp"`
	Severity   string         `json:"severity"`
	Message    string         `json:"message"`
	TraceID    string         `json:"trace_id,omitempty"`
	SpanID     string         `json:"span_id,omitempty"`
	Resource   map[string]any `json:"resource"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

type Result struct {
	Records int
}

func Check(reader io.Reader) (Result, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), maxLineBytes)
	result := Result{}
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		result.Records++
		if err := checkLine(line); err != nil {
			return result, fmt.Errorf("line %d: %w", result.Records, err)
		}
	}
	if err := scanner.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) || strings.Contains(err.Error(), "token too long") {
			return result, fmt.Errorf("input line exceeds %d bytes", maxLineBytes)
		}
		return result, fmt.Errorf("read input: %w", err)
	}
	if result.Records == 0 {
		return result, errors.New("input contains no records")
	}
	return result, nil
}

func checkLine(line []byte) error {
	decoder := json.NewDecoder(strings.NewReader(string(line)))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	var record Record
	if err := decoder.Decode(&record); err != nil {
		return fmt.Errorf("decode JSON object: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("multiple JSON values on one line")
	}
	if _, err := time.Parse(time.RFC3339Nano, record.Timestamp); err != nil {
		return errors.New("timestamp must be RFC3339 with an offset")
	}
	if !allowedSeverity(record.Severity) {
		return errors.New("severity must be DEBUG, INFO, WARN, or ERROR")
	}
	if strings.TrimSpace(record.Message) == "" || !utf8.ValidString(record.Message) {
		return errors.New("message must be non-empty UTF-8")
	}
	for _, key := range []string{"service.name", "service.version", "service.instance.id", "deployment.environment.name"} {
		value, ok := record.Resource[key].(string)
		if !ok || strings.TrimSpace(value) == "" {
			return fmt.Errorf("resource %q must be a non-empty string", key)
		}
	}
	if err := validateTrace(record.TraceID, record.SpanID); err != nil {
		return err
	}
	if len(record.Attributes) > maxAttributeCount {
		return fmt.Errorf("attributes exceed limit of %d", maxAttributeCount)
	}
	if len(record.Resource) > maxResourceCount {
		return fmt.Errorf("resource attributes exceed limit of %d", maxResourceCount)
	}
	if err := validateMap("attributes", record.Attributes); err != nil {
		return err
	}
	return validateMap("resource", record.Resource)
}

func allowedSeverity(value string) bool {
	switch value {
	case "DEBUG", "INFO", "WARN", "ERROR":
		return true
	default:
		return false
	}
}

func validateTrace(traceID, spanID string) error {
	if (traceID == "") != (spanID == "") {
		return errors.New("trace_id and span_id must appear together")
	}
	if traceID == "" {
		return nil
	}
	if !validHexID(traceID, 16) {
		return errors.New("trace_id must be 32 lowercase hexadecimal characters and non-zero")
	}
	if !validHexID(spanID, 8) {
		return errors.New("span_id must be 16 lowercase hexadecimal characters and non-zero")
	}
	return nil
}

func validHexID(value string, bytes int) bool {
	if value != strings.ToLower(value) || len(value) != bytes*2 {
		return false
	}
	decoded, err := hex.DecodeString(value)
	if err != nil {
		return false
	}
	for _, part := range decoded {
		if part != 0 {
			return true
		}
	}
	return false
}

func validateMap(path string, values map[string]any) error {
	for key, value := range values {
		lower := strings.ToLower(key)
		if forbiddenKey(lower) {
			return fmt.Errorf("%s contains forbidden key %q", path, key)
		}
		if strings.TrimSpace(key) == "" || len(key) > maxAttributeKeyLen {
			return fmt.Errorf("%s contains an empty or overlong key", path)
		}
		switch typed := value.(type) {
		case string:
			text := typed
			if len(text) > maxStringValueLen {
				return fmt.Errorf("%s.%s exceeds %d bytes", path, key, maxStringValueLen)
			}
			if lower == "url.full" {
				parsed, err := url.Parse(text)
				if err != nil || parsed.User != nil || parsed.RawQuery != "" {
					return errors.New("url.full must not contain credentials or a query string")
				}
			}
		case json.Number, bool, nil:
		default:
			return fmt.Errorf("%s.%s must be a scalar value", path, key)
		}
	}
	return nil
}

func forbiddenKey(key string) bool {
	if _, forbidden := forbiddenKeys[key]; forbidden {
		return true
	}
	segments := strings.FieldsFunc(key, func(r rune) bool {
		return r == '.' || r == '_' || r == '-'
	})
	for _, segment := range segments {
		if _, forbidden := forbiddenKeySegments[segment]; forbidden {
			return true
		}
	}
	return false
}
