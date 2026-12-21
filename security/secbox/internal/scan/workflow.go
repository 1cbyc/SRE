package scan

import (
	"bytes"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

func inspectWorkflow(path string, body []byte, cfg config) ([]Finding, error) {
	var document yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(&document); err != nil {
		return nil, err
	}
	if len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("workflow must be a YAML mapping")
	}
	root := document.Content[0]
	findings := make([]Finding, 0)
	permissions := mappingValue(root, "permissions")
	if permissions == nil {
		findings = add(findings, cfg, Finding{"actions/permissions", "error", path, 1, "workflow has no top-level permissions declaration"})
	} else if permissions.Kind == yaml.ScalarNode && strings.EqualFold(permissions.Value, "write-all") {
		findings = add(findings, cfg, Finding{"actions/write-all", "error", path, permissions.Line, "workflow grants write-all permissions"})
	}
	jobs := mappingValue(root, "jobs")
	if jobs == nil || jobs.Kind != yaml.MappingNode {
		return findings, nil
	}
	for i := 0; i+1 < len(jobs.Content); i += 2 {
		job := jobs.Content[i+1]
		if job.Kind != yaml.MappingNode {
			continue
		}
		if uses := mappingValue(job, "uses"); uses != nil {
			findings = inspectUse(findings, cfg, path, uses)
			continue
		}
		if mappingValue(job, "timeout-minutes") == nil {
			findings = add(findings, cfg, Finding{"actions/job-timeout", "error", path, jobs.Content[i].Line, "job has no timeout-minutes limit"})
		}
		steps := mappingValue(job, "steps")
		if steps == nil || steps.Kind != yaml.SequenceNode {
			continue
		}
		for _, step := range steps.Content {
			if step.Kind != yaml.MappingNode {
				continue
			}
			if run := mappingValue(step, "run"); run != nil && eventExpr.MatchString(run.Value) {
				findings = add(findings, cfg, Finding{"actions/untrusted-interpolation", "error", path, run.Line, "run step directly interpolates attacker-controlled event data"})
			}
			uses := mappingValue(step, "uses")
			if uses == nil {
				continue
			}
			findings = inspectUse(findings, cfg, path, uses)
			ref := uses.Value
			if strings.HasPrefix(ref, "actions/checkout@") && !checkoutCredentialsDisabled(mappingValue(step, "with")) {
				findings = add(findings, cfg, Finding{"actions/checkout-credentials", "error", path, uses.Line, "checkout step does not set persist-credentials to false"})
			}
		}
	}
	return findings, nil
}

func inspectUse(findings []Finding, cfg config, path string, uses *yaml.Node) []Finding {
	ref := uses.Value
	if strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "docker://") || fullSHA.MatchString(ref) {
		return findings
	}
	return add(findings, cfg, Finding{"actions/unpinned-use", "error", path, uses.Line, "action or reusable workflow is not pinned to a full commit SHA"})
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func checkoutCredentialsDisabled(with *yaml.Node) bool {
	value := mappingValue(with, "persist-credentials")
	return value != nil && strings.EqualFold(value.Value, "false")
}
