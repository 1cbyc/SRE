package check

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	fullSHA     = regexp.MustCompile(`^[0-9a-f]{40}$`)
	imageDigest = regexp.MustCompile(`^docker://[^@]+@sha256:[0-9a-f]{64}$`)
)

const maxWorkflowSize = 1 << 20

type Finding struct {
	Line    int
	Column  int
	Message string
}

func File(path string) ([]Finding, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("workflow must be a regular file")
	}
	if info.Size() > maxWorkflowSize {
		return nil, fmt.Errorf("workflow exceeds %d bytes", maxWorkflowSize)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Source(data)
}

func Source(data []byte) ([]Finding, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("parse YAML: %w", err)
	}
	if len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("workflow must be a YAML mapping")
	}
	if err := rejectUnsafeYAML(document.Content[0]); err != nil {
		return nil, err
	}
	root := document.Content[0]
	var findings []Finding

	on := value(root, "on")
	if on == nil || on.Kind != yaml.MappingNode || value(on, "workflow_call") == nil || len(on.Content) != 2 {
		findings = append(findings, at(root, "workflow must expose only the workflow_call trigger"))
	}

	permissions := value(root, "permissions")
	if !isReadOnlyContents(permissions) {
		findings = append(findings, atNode(permissions, root, "top-level permissions must contain only contents: read"))
	}

	jobs := value(root, "jobs")
	if jobs == nil || jobs.Kind != yaml.MappingNode || len(jobs.Content) == 0 {
		findings = append(findings, at(root, "workflow must define at least one job"))
		return findings, nil
	}
	for i := 0; i < len(jobs.Content); i += 2 {
		jobName, job := jobs.Content[i], jobs.Content[i+1]
		if job.Kind != yaml.MappingNode {
			findings = append(findings, at(jobName, "job must be a mapping"))
			continue
		}
		timeout := value(job, "timeout-minutes")
		minutes, err := integer(timeout)
		if err != nil || minutes < 1 || minutes > 30 {
			findings = append(findings, atNode(timeout, jobName, "job timeout-minutes must be an integer from 1 through 30"))
		}
		if value(job, "permissions") != nil {
			findings = append(findings, at(jobName, "job permissions must inherit the read-only top-level policy"))
		}
		runner := value(job, "runs-on")
		if runner == nil || runner.Kind != yaml.ScalarNode || runner.Value != "ubuntu-24.04" {
			findings = append(findings, atNode(runner, jobName, "job must run on ubuntu-24.04"))
		}
		for _, forbidden := range []string{"container", "environment", "services", "continue-on-error"} {
			if node := value(job, forbidden); node != nil {
				findings = append(findings, at(node, "job must not set "+forbidden))
			}
		}
		steps := value(job, "steps")
		if steps == nil || steps.Kind != yaml.SequenceNode {
			continue
		}
		for _, step := range steps.Content {
			inspectStep(step, &findings)
		}
	}
	return findings, nil
}

func rejectUnsafeYAML(node *yaml.Node) error {
	if node.Kind == yaml.AliasNode || node.Anchor != "" {
		return fmt.Errorf("YAML aliases and anchors are not supported at line %d", node.Line)
	}
	if node.Kind == yaml.MappingNode {
		seen := make(map[string]struct{}, len(node.Content)/2)
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if _, ok := seen[key.Value]; ok {
				return fmt.Errorf("duplicate mapping key %q at line %d", key.Value, key.Line)
			}
			seen[key.Value] = struct{}{}
		}
	}
	for _, child := range node.Content {
		if err := rejectUnsafeYAML(child); err != nil {
			return err
		}
	}
	return nil
}

func integer(node *yaml.Node) (int, error) {
	if node == nil || node.Kind != yaml.ScalarNode {
		return 0, fmt.Errorf("not a scalar")
	}
	return strconv.Atoi(node.Value)
}

func inspectStep(step *yaml.Node, findings *[]Finding) {
	if step.Kind != yaml.MappingNode {
		return
	}
	if run := value(step, "run"); run != nil && strings.Contains(run.Value, "${{") {
		*findings = append(*findings, at(run, "run scripts must not interpolate expressions directly"))
	}
	uses := value(step, "uses")
	if uses == nil || strings.HasPrefix(uses.Value, "./") {
		return
	}
	if strings.HasPrefix(uses.Value, "docker://") {
		if !imageDigest.MatchString(uses.Value) {
			*findings = append(*findings, at(uses, "container actions must be pinned to a sha256 digest"))
		}
		return
	}
	parts := strings.Split(uses.Value, "@")
	if len(parts) != 2 || !fullSHA.MatchString(parts[1]) {
		*findings = append(*findings, at(uses, "external actions must be pinned to a full lowercase commit SHA"))
	}
	if parts[0] == "actions/checkout" {
		with := value(step, "with")
		persist := value(with, "persist-credentials")
		if persist == nil || persist.Value != "false" {
			*findings = append(*findings, at(uses, "checkout must set persist-credentials: false"))
		}
	}
}

func isReadOnlyContents(node *yaml.Node) bool {
	return node != nil && node.Kind == yaml.MappingNode && len(node.Content) == 2 &&
		node.Content[0].Value == "contents" && node.Content[1].Value == "read"
}

func value(mapping *yaml.Node, key string) *yaml.Node {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

func at(node *yaml.Node, message string) Finding {
	return Finding{Line: node.Line, Column: node.Column, Message: message}
}

func atNode(node, fallback *yaml.Node, message string) Finding {
	if node == nil {
		node = fallback
	}
	return at(node, message)
}
