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
		image := "dockit-" + item.name + ":smoke"
		container := "dockit-" + item.name + "-smoke"
		if err := run(ctx, "build", "--pull", "-t", image, item.path); err != nil {
			fatal(item.name+" build", err)
		}
		defer func(name string) { _ = exec.Command("docker", "rm", "-f", name).Run() }(container)
		if err := run(ctx, "run", "-d", "--name", container, "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges", "-p", "127.0.0.1::8080", image); err != nil {
			fatal(item.name+" run", err)
		}
		output, err := exec.CommandContext(ctx, "docker", "port", container, "8080/tcp").Output()
		if err != nil {
			fatal(item.name+" port", err)
		}
		address := strings.TrimSpace(strings.TrimPrefix(string(output), "127.0.0.1:"))
		url := "http://127.0.0.1:" + address + "/health"
		if err := waitHTTP(ctx, url); err != nil {
			fatal(item.name+" health", err)
		}
		inspect, err := exec.CommandContext(ctx, "docker", "inspect", "-f", "{{.Config.User}} {{.HostConfig.ReadonlyRootfs}} {{json .HostConfig.CapDrop}}", container).Output()
		if err != nil || !strings.Contains(string(inspect), "10001:10001 true [\"ALL\"]") {
			fatal(item.name+" hardening", fmt.Errorf("unexpected inspect output: %s", inspect))
		}
		if err := run(ctx, "rm", "-f", container); err != nil {
			fatal(item.name+" cleanup", err)
		}
		fmt.Println(item.name + ": passed")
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
