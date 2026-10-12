package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	project := fmt.Sprintf("dockit-smoke-%d", os.Getpid())
	cleaned := false
	compose := func(args ...string) *exec.Cmd {
		base := []string{"compose", "-p", project, "-f", "compose/dependencies.yml"}
		return exec.CommandContext(ctx, "docker", append(base, args...)...)
	}
	down := func() {
		if cleaned {
			return
		}
		command := compose("down", "--volumes", "--remove-orphans", "--timeout", "5")
		command.Stdout, command.Stderr = os.Stdout, os.Stderr
		_ = command.Run()
		cleaned = true
	}
	defer down()
	command := compose("up", "--detach", "--wait", "--wait-timeout", "90")
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	if err := command.Run(); err != nil {
		fatal("start dependencies", err)
	}
	checks := []struct {
		service string
		args    []string
		want    string
	}{
		{"postgres", []string{"psql", "--username", "app", "--dbname", "app", "--tuples-only", "--command", "SELECT 1"}, "1"},
		{"redis", []string{"redis-cli", "ping"}, "PONG"},
	}
	for _, check := range checks {
		args := append([]string{"exec", "--no-TTY", check.service}, check.args...)
		output, err := compose(args...).CombinedOutput()
		if err != nil || strings.TrimSpace(string(output)) != check.want {
			fatal(check.service+" query", fmt.Errorf("output %q: %w", output, err))
		}
		containerID, err := compose("ps", "--quiet", check.service).Output()
		if err != nil {
			fatal(check.service+" identity", err)
		}
		inspect, err := exec.CommandContext(ctx, "docker", "inspect", "--format", "{{.State.Health.Status}} {{range $p, $bindings := .HostConfig.PortBindings}}{{range $bindings}}{{.HostIp}} {{end}}{{end}}", strings.TrimSpace(string(containerID))).Output()
		value := strings.TrimSpace(string(inspect))
		if err != nil || !strings.HasPrefix(value, "healthy") || !strings.Contains(value, "127.0.0.1") || strings.Contains(value, "0.0.0.0") {
			fatal(check.service+" boundary", fmt.Errorf("unexpected inspect output %q: %w", value, err))
		}
	}
	down()
	fmt.Println("compose dependencies: passed")
}

func fatal(step string, err error) {
	fmt.Fprintln(os.Stderr, step+":", err)
	os.Exit(1)
}
