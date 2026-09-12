package check

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

type Finding struct {
	Line    int
	Message string
}

type stage struct {
	line       int
	image      string
	user       bool
	health     bool
	entrypoint bool
	cmd        bool
}

var digest = regexp.MustCompile(`@sha256:[0-9a-f]{64}(?:\s|$)`)

func File(path string) ([]Finding, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Reader(f)
}

func Reader(r io.Reader) ([]Finding, error) {
	scanner := bufio.NewScanner(r)
	var stages []stage
	var findings []Finding
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		parts := strings.Fields(text)
		instruction := strings.ToUpper(parts[0])
		if instruction == "FROM" {
			if len(parts) < 2 {
				findings = append(findings, Finding{line, "FROM requires an image"})
				continue
			}
			stages = append(stages, stage{line: line, image: parts[1]})
			if parts[1] != "scratch" && !digest.MatchString(parts[1]+" ") {
				findings = append(findings, Finding{line, "base image must use a sha256 digest"})
			}
			continue
		}
		if len(stages) == 0 {
			continue
		}
		current := &stages[len(stages)-1]
		switch instruction {
		case "ADD":
			findings = append(findings, Finding{line, "use COPY for local build inputs"})
		case "USER":
			if len(parts) > 1 && parts[1] != "0" && parts[1] != "root" {
				current.user = true
			}
		case "HEALTHCHECK":
			current.health = !strings.EqualFold(strings.Join(parts[1:], " "), "NONE")
		case "ENTRYPOINT":
			current.entrypoint = true
		case "CMD":
			current.cmd = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read Dockerfile: %w", err)
	}
	if len(stages) == 0 {
		return append(findings, Finding{1, "Dockerfile has no FROM instruction"}), nil
	}
	final := stages[len(stages)-1]
	if final.image != "scratch" && !final.user {
		findings = append(findings, Finding{final.line, "final stage must select a non-root USER"})
	}
	if !final.health {
		findings = append(findings, Finding{final.line, "final stage must define HEALTHCHECK"})
	}
	if !final.entrypoint && !final.cmd {
		findings = append(findings, Finding{final.line, "final stage must define ENTRYPOINT or CMD"})
	}
	return findings, nil
}
