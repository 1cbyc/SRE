package scan

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const maxFileSize = 2 << 20

var (
	actionUse = regexp.MustCompile(`(?m)^\s*-?\s*uses:\s*([^\s#]+)`)
	fullSHA   = regexp.MustCompile(`^[^@]+@[0-9a-fA-F]{40}$`)
	eventExpr = regexp.MustCompile(`\$\{\{\s*github\.event\.`)
	runStep   = regexp.MustCompile(`^-?\s*run:`)
)

func Repository(root, configPath string) (Report, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return Report{}, fmt.Errorf("resolve root: %w", err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return Report{}, fmt.Errorf("inspect root: %w", err)
	}
	if !info.IsDir() {
		return Report{}, errors.New("root is not a directory")
	}
	cfg, err := loadConfig(absRoot, configPath)
	if err != nil {
		return Report{}, err
	}

	findings := make([]Finding, 0)
	err = filepath.WalkDir(absRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(absRoot, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			if rel != "." && (excluded(rel, cfg.Exclude) || defaultDirectory(rel)) {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 || excluded(rel, cfg.Exclude) {
			return nil
		}
		fileFindings, err := inspectFile(path, rel, entry, cfg)
		if err != nil {
			return err
		}
		findings = append(findings, fileFindings...)
		return nil
	})
	if err != nil {
		return Report{}, fmt.Errorf("walk repository: %w", err)
	}
	sort.Slice(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Rule < b.Rule
	})
	return Report{Version: version, Findings: findings}, nil
}

func loadConfig(root, name string) (config, error) {
	cfg := config{Ignore: make(map[string][]string)}
	path := name
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}
	if err := ensureJSONEnd(decoder); err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}
	for _, pattern := range cfg.Exclude {
		if _, err := filepath.Match(pattern, "probe"); err != nil {
			return cfg, fmt.Errorf("invalid pattern %q: %w", pattern, err)
		}
	}
	for rule, patterns := range cfg.Ignore {
		if _, ok := ruleDescriptions[rule]; !ok {
			return cfg, fmt.Errorf("config contains unknown rule %q", rule)
		}
		for _, pattern := range patterns {
			if _, err := filepath.Match(pattern, "probe"); err != nil {
				return cfg, fmt.Errorf("invalid pattern %q: %w", pattern, err)
			}
		}
	}
	return cfg, nil
}

func ensureJSONEnd(decoder *json.Decoder) error {
	var extra struct{}
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("configuration must contain one JSON object")
	}
	return nil
}

func inspectFile(path, rel string, entry fs.DirEntry, cfg config) ([]Finding, error) {
	findings := make([]Finding, 0)
	base := strings.ToLower(filepath.Base(rel))
	if strings.HasSuffix(base, ".sh") {
		findings = add(findings, cfg, Finding{"repo/shell-file", "error", rel, 1, "shell script files are not permitted"})
	}
	if sensitiveName(base) {
		findings = add(findings, cfg, Finding{"repo/sensitive-file", "error", rel, 1, "sensitive file name must not be committed"})
	}
	info, err := entry.Info()
	if err != nil {
		return nil, fmt.Errorf("inspect %s: %w", rel, err)
	}
	if info.Size() > maxFileSize {
		return findings, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", rel, err)
	}
	if strings.ContainsRune(string(data), '\x00') {
		return findings, nil
	}
	if workflowPath(rel) {
		findings = append(findings, inspectWorkflow(rel, string(data), cfg)...)
	}
	if dockerfile(base) {
		findings = append(findings, inspectDockerfile(rel, string(data), cfg)...)
	}
	return findings, nil
}

func inspectWorkflow(path, body string, cfg config) []Finding {
	findings := make([]Finding, 0)
	permissions := regexp.MustCompile(`(?m)^permissions:\s*(?:\{\s*\}|read-all|write-all)?\s*(?:#.*)?$`).FindStringIndex(body)
	if permissions == nil {
		findings = add(findings, cfg, Finding{"actions/permissions", "error", path, 1, "workflow has no top-level permissions declaration"})
	}
	for _, match := range actionUse.FindAllStringSubmatchIndex(body, -1) {
		ref := body[match[2]:match[3]]
		if strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "docker://") {
			continue
		}
		if !fullSHA.MatchString(ref) {
			findings = add(findings, cfg, Finding{"actions/unpinned-use", "error", path, lineAt(body, match[0]), "action reference is not pinned to a full commit SHA"})
		}
	}
	scanner := bufio.NewScanner(strings.NewReader(body))
	line := 0
	inRunBlock := false
	runIndent := 0
	for scanner.Scan() {
		line++
		text := scanner.Text()
		trimmed := strings.TrimSpace(text)
		indent := len(text) - len(strings.TrimLeft(text, " "))
		if runStep.MatchString(trimmed) {
			inRunBlock, runIndent = true, indent
			if eventExpr.MatchString(trimmed) {
				findings = add(findings, cfg, Finding{"actions/untrusted-interpolation", "error", path, line, "run step directly interpolates attacker-controlled event data"})
			}
			continue
		}
		if inRunBlock && trimmed != "" && indent <= runIndent {
			inRunBlock = false
		}
		if inRunBlock && eventExpr.MatchString(text) {
			findings = add(findings, cfg, Finding{"actions/untrusted-interpolation", "error", path, line, "run step directly interpolates attacker-controlled event data"})
		}
	}
	return findings
}

func inspectDockerfile(path, body string, cfg config) []Finding {
	findings := make([]Finding, 0)
	lastFromLine, lastUser, lastUserLine := 0, "", 0
	scanner := bufio.NewScanner(strings.NewReader(body))
	line := 0
	for scanner.Scan() {
		line++
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		switch strings.ToUpper(fields[0]) {
		case "FROM":
			lastFromLine, lastUser, lastUserLine = line, "", 0
			image := fields[1]
			if strings.HasPrefix(image, "--platform=") && len(fields) > 2 {
				image = fields[2]
			}
			if !strings.Contains(image, "@sha256:") {
				findings = add(findings, cfg, Finding{"docker/mutable-base", "error", path, line, "base image is not pinned by digest"})
			}
		case "USER":
			if len(fields) > 1 {
				lastUser, lastUserLine = fields[1], line
			}
		}
	}
	if lastFromLine > 0 && (lastUser == "" || lastUser == "0" || strings.EqualFold(lastUser, "root") || strings.HasPrefix(lastUser, "0:")) {
		line := lastFromLine
		if lastUserLine > 0 {
			line = lastUserLine
		}
		findings = add(findings, cfg, Finding{"docker/nonroot-user", "error", path, line, "final image stage does not declare a non-root user"})
	}
	return findings
}

func add(items []Finding, cfg config, finding Finding) []Finding {
	for _, pattern := range cfg.Ignore[finding.Rule] {
		if matched(pattern, finding.Path) {
			return items
		}
	}
	return append(items, finding)
}

func matched(pattern, path string) bool {
	ok, _ := filepath.Match(pattern, path)
	if ok {
		return true
	}
	if strings.HasSuffix(pattern, "/**") {
		return strings.HasPrefix(path, strings.TrimSuffix(pattern, "**"))
	}
	return false
}

func excluded(path string, patterns []string) bool {
	for _, p := range patterns {
		if matched(p, path) {
			return true
		}
	}
	return false
}
func defaultDirectory(path string) bool {
	first := strings.Split(path, "/")[0]
	return first == ".git" || first == "node_modules" || first == "vendor"
}
func workflowPath(path string) bool {
	return strings.HasPrefix(path, ".github/workflows/") && (strings.HasSuffix(path, ".yml") || strings.HasSuffix(path, ".yaml"))
}
func dockerfile(base string) bool {
	return base == "dockerfile" || strings.HasPrefix(base, "dockerfile.")
}
func sensitiveName(base string) bool {
	return base == ".env" || strings.HasPrefix(base, ".env.") || strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") || base == "id_rsa" || base == "id_ed25519"
}
func lineAt(body string, offset int) int { return strings.Count(body[:offset], "\n") + 1 }
