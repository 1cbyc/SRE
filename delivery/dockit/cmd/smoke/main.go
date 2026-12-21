package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type example struct{ name, path string }

func run(ctx context.Context, args ...string) error {
	command := exec.CommandContext(ctx, "docker", args...)
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	return command.Run()
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	for _, item := range []example{{"go", "examples/go"}, {"python", "examples/python"}, {"node", "examples/node"}} {
		if err := smoke(ctx, item); err != nil {
			fatal(item.name, err)
		}
		fmt.Println(item.name + ": passed")
	}
}

func smoke(ctx context.Context, item example) error {
	image := "dockit-" + item.name + ":smoke"
	container := fmt.Sprintf("dockit-%s-smoke-%d", item.name, os.Getpid())
	if err := run(ctx, "build", "--pull", "-t", image, item.path); err != nil {
		return fmt.Errorf("build: %w", err)
	}
	fmt.Println(item.name + ": image built")
	defer func(name string) { _ = exec.Command("docker", "rm", "-f", name).Run() }(container)
	if err := run(ctx, "run", "-d", "--name", container, "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges", "--pids-limit=128", "-p", "127.0.0.1::8080", image); err != nil {
		return fmt.Errorf("run: %w", err)
	}
	output, err := exec.CommandContext(ctx, "docker", "port", container, "8080/tcp").Output()
	if err != nil {
		return fmt.Errorf("published port: %w", err)
	}
	address := strings.TrimSpace(strings.TrimPrefix(string(output), "127.0.0.1:"))
	url := "http://127.0.0.1:" + address + "/health"
	if err := waitHTTP(ctx, url); err != nil {
		return fmt.Errorf("HTTP health: %w", err)
	}
	if err := waitContainerHealth(ctx, container); err != nil {
		return err
	}
	fmt.Println(item.name + ": initial health passed")
	inspect, err := exec.CommandContext(ctx, "docker", "inspect", "-f", "{{.Config.User}} {{.HostConfig.ReadonlyRootfs}} {{json .HostConfig.CapDrop}} {{json .HostConfig.SecurityOpt}} {{.HostConfig.PidsLimit}}", container).Output()
	value := string(inspect)
	if err != nil || !strings.Contains(value, "10001:10001 true [\"ALL\"]") || !strings.Contains(value, "no-new-privileges") || !strings.Contains(value, " 128") {
		return fmt.Errorf("hardening: unexpected inspect output: %s", inspect)
	}
	if err := exec.CommandContext(ctx, "docker", "exec", container, "touch", "/dockit-root-write").Run(); err == nil {
		return fmt.Errorf("read-only root: write unexpectedly succeeded")
	}
	if err := run(ctx, "stop", "--timeout=5", container); err != nil {
		return fmt.Errorf("stop: %w", err)
	}
	if err := run(ctx, "start", container); err != nil {
		return fmt.Errorf("restart: %w", err)
	}
	if err := waitContainerHealth(ctx, container); err != nil {
		return fmt.Errorf("after restart: %w", err)
	}
	fmt.Println(item.name + ": restart health passed")
	if err := run(ctx, "rm", "-f", container); err != nil {
		return fmt.Errorf("cleanup: %w", err)
	}
	return nil
}

func waitContainerHealth(ctx context.Context, container string) error {
	for {
		output, err := exec.CommandContext(ctx, "docker", "inspect", "-f", "{{.State.Health.Status}}", container).Output()
		if err != nil {
			return fmt.Errorf("inspect health: %w", err)
		}
		switch strings.TrimSpace(string(output)) {
		case "healthy":
			return nil
		case "unhealthy":
			return fmt.Errorf("container health: unhealthy")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func waitHTTP(ctx context.Context, url string) error {
	client := &http.Client{Timeout: time.Second}
	for {
		request, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		response, err := client.Do(request)
		if err == nil {
			response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func fatal(step string, err error) {
	fmt.Fprintln(os.Stderr, step+":", err)
	os.Exit(1)
}
