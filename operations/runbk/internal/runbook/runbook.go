package runbook

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const maxSize = 1 << 20
const maxValueLength = 128

var placeholder = regexp.MustCompile(`\{\{[A-Z][A-Z0-9_]*\}\}`)

type Values struct{ Service, Owner, ReviewDate string }
type Finding struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

func Render(name string, values Values) ([]byte, error) {
	d, ok := Lookup(name)
	if !ok {
		return nil, fmt.Errorf("unknown runbook type %q", name)
	}
	if err := validateValue("service", values.Service); err != nil {
		return nil, err
	}
	if err := validateValue("owner", values.Owner); err != nil {
		return nil, err
	}
	if _, err := time.Parse("2006-01-02", values.ReviewDate); err != nil {
		return nil, errors.New("review date must use YYYY-MM-DD")
	}
	body := fmt.Sprintf(header, name) + d.Body
	replacer := strings.NewReplacer("{{SERVICE}}", values.Service, "{{OWNER}}", values.Owner, "{{REVIEW_DATE}}", values.ReviewDate)
	return []byte(replacer.Replace(body)), nil
}

func validateValue(name, value string) error {
	if strings.TrimSpace(value) == "" || len(value) > maxValueLength {
		return fmt.Errorf("%s must contain 1 to %d characters", name, maxValueLength)
	}
	if placeholder.MatchString(value) {
		return fmt.Errorf("%s must not contain a template placeholder", name)
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%s must not contain control characters", name)
		}
	}
	return nil
}

func WriteNew(path string, content []byte) error {
	if path == "" || filepath.Ext(path) != ".md" {
		return errors.New("output must be a .md file")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	ok := false
	defer func() {
		_ = f.Close()
		if !ok {
			_ = os.Remove(path)
		}
	}()
	if _, err = f.Write(content); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	if err = f.Close(); err != nil {
		return fmt.Errorf("close output: %w", err)
	}
	ok = true
	return nil
}

func Check(path string) ([]Finding, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, errors.New("input must be a regular file, not a link")
	}
	if info.Size() > maxSize {
		return nil, fmt.Errorf("input exceeds %d bytes", maxSize)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return inspect(path, f)
}

func inspect(path string, r io.Reader) ([]Finding, error) {
	scanner := bufio.NewScanner(io.LimitReader(r, maxSize+1))
	scanner.Buffer(make([]byte, 4096), maxSize+1)
	lines := []string{}
	kind := ""
	kindCount := 0
	seen := map[string]int{}
	ignored := []bool{}
	fence := rune(0)
	fenceLength := 0
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
		line := scanner.Text()
		marker, markerLength := fenceMarker(line)
		if fence != 0 {
			ignored = append(ignored, true)
			if isClosingFence(line, fence, fenceLength) {
				fence = 0
				fenceLength = 0
			}
			continue
		}
		if marker != 0 {
			ignored = append(ignored, true)
			fence = marker
			fenceLength = markerLength
			continue
		}
		ignored = append(ignored, false)
		if strings.HasPrefix(line, "Runbook type: ") {
			kind = strings.TrimSpace(strings.TrimPrefix(line, "Runbook type: "))
			kindCount++
		}
		if strings.HasPrefix(line, "## ") {
			seen[strings.TrimSpace(strings.TrimPrefix(line, "## "))]++
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	findings := []Finding{}
	if kindCount > 1 {
		findings = append(findings, Finding{path, 1, "duplicate metadata: Runbook type"})
	}
	if kind == "" {
		findings = append(findings, Finding{path, 1, "missing Runbook type metadata"})
		return findings, nil
	}
	d, ok := Lookup(kind)
	if !ok {
		findings = append(findings, Finding{path, 1, fmt.Sprintf("unknown runbook type %q", kind)})
		return findings, nil
	}
	for i, line := range lines {
		if ignored[i] {
			continue
		}
		if token := placeholder.FindString(line); token != "" {
			findings = append(findings, Finding{path, i + 1, "unresolved placeholder " + token})
		}
	}
	for _, section := range d.Sections {
		count := seen[section]
		if count == 0 {
			findings = append(findings, Finding{path, 1, "missing section: " + section})
		} else if count > 1 {
			findings = append(findings, Finding{path, 1, "duplicate section: " + section})
		} else if !sectionHasContent(lines, ignored, section) {
			findings = append(findings, Finding{path, 1, "empty section: " + section})
		}
	}
	for _, field := range []string{"Owner: ", "Last reviewed: "} {
		found := 0
		value := ""
		for i, line := range lines {
			if ignored[i] {
				continue
			}
			if strings.HasPrefix(line, field) && strings.TrimSpace(strings.TrimPrefix(line, field)) != "" {
				found++
				value = strings.TrimSpace(strings.TrimPrefix(line, field))
			}
		}
		if found == 0 {
			findings = append(findings, Finding{path, 1, "missing metadata: " + strings.TrimSpace(field)})
		} else if found > 1 {
			findings = append(findings, Finding{path, 1, "duplicate metadata: " + strings.TrimSpace(field)})
		} else if field == "Last reviewed: " {
			if _, err := time.Parse("2006-01-02", value); err != nil {
				findings = append(findings, Finding{path, 1, "invalid Last reviewed date: use YYYY-MM-DD"})
			}
		}
	}
	return findings, nil
}

func isClosingFence(line string, marker rune, minimum int) bool {
	indent := len(line) - len(strings.TrimLeft(line, " "))
	if indent > 3 {
		return false
	}
	trimmed := line[indent:]
	count := 0
	for count < len(trimmed) && rune(trimmed[count]) == marker {
		count++
	}
	return count >= minimum && strings.TrimSpace(trimmed[count:]) == ""
}

func sectionHasContent(lines []string, ignored []bool, section string) bool {
	active := false
	for i, line := range lines {
		if ignored[i] {
			continue
		}
		if line == "## "+section {
			active = true
			continue
		}
		if active && strings.HasPrefix(line, "## ") {
			return false
		}
		if active && strings.TrimSpace(line) != "" {
			return true
		}
	}
	return false
}

func fenceMarker(line string) (rune, int) {
	indent := len(line) - len(strings.TrimLeft(line, " "))
	if indent > 3 {
		return 0, 0
	}
	trimmed := line[indent:]
	if len(trimmed) < 3 || (trimmed[0] != '`' && trimmed[0] != '~') {
		return 0, 0
	}
	marker := trimmed[0]
	count := 0
	for count < len(trimmed) && trimmed[count] == marker {
		count++
	}
	if count < 3 {
		return 0, 0
	}
	return rune(marker), count
}
