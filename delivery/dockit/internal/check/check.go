package check

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const maxDockerfileSize = 1 << 20

type Finding struct {
	Line    int
	Message string
}
type stage struct {
	line                          int
	image                         string
	user, health, entrypoint, cmd bool
}
type instruction struct {
	line int
	text string
}

var (
	digest      = regexp.MustCompile(`@sha256:[0-9a-f]{64}$`)
	numericUser = regexp.MustCompile(`^[1-9][0-9]*:[1-9][0-9]*$`)
)

func File(path string) ([]Finding, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("Dockerfile must be a regular file")
	}
	if info.Size() > maxDockerfileSize {
		return nil, fmt.Errorf("Dockerfile exceeds %d bytes", maxDockerfileSize)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Reader(io.LimitReader(f, maxDockerfileSize+1))
}

func Reader(r io.Reader) ([]Finding, error) {
	instructions, err := parseInstructions(r)
	if err != nil {
		return nil, err
	}
	var stages []stage
	aliases := make(map[string]bool)
	var findings []Finding
	for _, item := range instructions {
		parts := strings.Fields(item.text)
		if len(parts) == 0 {
			continue
		}
		instruction := strings.ToUpper(parts[0])
		if instruction == "FROM" {
			image, alias, ok := fromParts(parts[1:])
			if !ok {
				findings = append(findings, Finding{item.line, "FROM requires an image"})
				continue
			}
			stages = append(stages, stage{line: item.line, image: image})
			if image != "scratch" && !aliases[strings.ToLower(image)] && !digest.MatchString(image) {
				findings = append(findings, Finding{item.line, "base image must use a literal sha256 digest"})
			}
			if alias != "" {
				aliases[strings.ToLower(alias)] = true
			}
			continue
		}
		if len(stages) == 0 {
			continue
		}
		current := &stages[len(stages)-1]
		rest := strings.TrimSpace(strings.TrimPrefix(item.text, parts[0]))
		switch instruction {
		case "ADD":
			findings = append(findings, Finding{item.line, "use COPY for local build inputs"})
		case "COPY":
			if source := copySource(parts[1:]); source != "" && !validStageSource(source, aliases, len(stages)) {
				findings = append(findings, Finding{item.line, "external COPY --from source must use a sha256 digest"})
			}
		case "USER":
			current.user = numericUser.MatchString(rest)
			if !current.user {
				findings = append(findings, Finding{item.line, "USER must be a literal non-zero numeric UID:GID"})
			}
		case "HEALTHCHECK":
			current.health = validHealthcheck(rest)
			if !current.health {
				findings = append(findings, Finding{item.line, "HEALTHCHECK must use exec-form CMD"})
			}
		case "ENTRYPOINT":
			current.entrypoint = strings.HasPrefix(rest, "[")
			if !current.entrypoint {
				findings = append(findings, Finding{item.line, "ENTRYPOINT must use exec form"})
			}
		case "CMD":
			current.cmd = strings.HasPrefix(rest, "[")
			if !current.cmd {
				findings = append(findings, Finding{item.line, "CMD must use exec form"})
			}
		}
	}
	if len(stages) == 0 {
		return append(findings, Finding{1, "Dockerfile has no FROM instruction"}), nil
	}
	final := stages[len(stages)-1]
	if !final.user {
		findings = append(findings, Finding{final.line, "final stage must select a literal non-zero numeric UID:GID"})
	}
	if !final.health {
		findings = append(findings, Finding{final.line, "final stage must define an exec-form HEALTHCHECK"})
	}
	if !final.entrypoint && !final.cmd {
		findings = append(findings, Finding{final.line, "final stage must define an exec-form ENTRYPOINT or CMD"})
	}
	return findings, nil
}

func parseInstructions(r io.Reader) ([]instruction, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), maxDockerfileSize+1)
	var result []instruction
	var pending strings.Builder
	startLine, line := 0, 0
	for scanner.Scan() {
		line++
		value := strings.TrimSpace(scanner.Text())
		if pending.Len() == 0 && (value == "" || strings.HasPrefix(value, "#")) {
			continue
		}
		if startLine == 0 {
			startLine = line
		}
		continued := strings.HasSuffix(value, `\`)
		value = strings.TrimSpace(strings.TrimSuffix(value, `\`))
		if pending.Len() > 0 {
			pending.WriteByte(' ')
		}
		pending.WriteString(value)
		if continued {
			continue
		}
		result = append(result, instruction{startLine, pending.String()})
		pending.Reset()
		startLine = 0
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read Dockerfile: %w", err)
	}
	if pending.Len() > 0 {
		return nil, fmt.Errorf("read Dockerfile: unterminated line continuation at line %d", startLine)
	}
	return result, nil
}

func fromParts(parts []string) (string, string, bool) {
	for len(parts) > 0 && strings.HasPrefix(parts[0], "--") {
		parts = parts[1:]
	}
	if len(parts) == 0 {
		return "", "", false
	}
	alias := ""
	if len(parts) >= 3 && strings.EqualFold(parts[1], "AS") {
		alias = parts[2]
	}
	return parts[0], alias, true
}

func copySource(parts []string) string {
	for _, part := range parts {
		if len(part) >= len("--from=") && strings.EqualFold(part[:len("--from=")], "--from=") {
			return part[len("--from="):]
		}
	}
	return ""
}

func validStageSource(source string, aliases map[string]bool, stages int) bool {
	if aliases[strings.ToLower(source)] || digest.MatchString(source) {
		return true
	}
	n, err := strconv.Atoi(source)
	return err == nil && n >= 0 && n < stages
}

func validHealthcheck(rest string) bool {
	parts := strings.Fields(rest)
	for index, part := range parts {
		if strings.EqualFold(part, "NONE") {
			return false
		}
		if strings.EqualFold(part, "CMD") {
			return index+1 < len(parts) && strings.HasPrefix(strings.Join(parts[index+1:], " "), "[")
		}
	}
	return false
}
