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

const (
	image         = "gokit:smoke"
	postgresImage = "postgres:17.11-alpine3.23@sha256:9ea644da56f1a82283b173fa38a316636fe7c538991a8ae41998cd3765434991"
)

var (
	network  = fmt.Sprintf("gokit-smoke-net-%d", os.Getpid())
	database = fmt.Sprintf("gokit-smoke-db-%d", os.Getpid())
	service  = fmt.Sprintf("gokit-smoke-service-%d", os.Getpid())
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	defer cleanup()
	if err := command("docker", "build", "--tag", image, "."); err != nil {
		return err
	}
	if err := command("docker", "network", "create", network); err != nil {
		return err
	}
	if err := command("docker", "run", "--detach", "--name", database, "--network", network,
		"--env", "POSTGRES_DB=gokit", "--env", "POSTGRES_USER=gokit", "--env", "POSTGRES_PASSWORD=smoke-only",
		postgresImage); err != nil {
		return err
	}
	if err := awaitDatabase(); err != nil {
		return err
	}
	databaseURL := "postgresql://gokit:smoke-only@" + database + ":5432/gokit"
	if err := command("docker", "run", "--rm", "--network", network, "--env", "GOKIT_DATABASE_URL="+databaseURL,
		"--entrypoint", "/usr/local/bin/migrate", image, "up"); err != nil {
		return err
	}
	if err := command("docker", "run", "--detach", "--name", service, "--network", network,
		"--read-only", "--tmpfs", "/tmp:rw,noexec,nosuid,size=16m", "--cap-drop", "ALL",
		"--security-opt", "no-new-privileges", "--publish", "127.0.0.1::8080",
		"--env", "GOKIT_DATABASE_URL="+databaseURL, "--env", "GOKIT_LISTEN_ADDRESS=0.0.0.0:8080", image); err != nil {
		return err
	}
	identity, err := output("docker", "inspect", "--format", "{{.Config.User}} {{.HostConfig.ReadonlyRootfs}} {{json .HostConfig.CapDrop}} {{json .HostConfig.SecurityOpt}}", service)
	if err != nil {
		return err
	}
	if strings.TrimSpace(identity) != `10001:10001 true ["ALL"] ["no-new-privileges"]` {
		return fmt.Errorf("unexpected runtime controls: %s", identity)
	}
	port, err := output("docker", "port", service, "8080/tcp")
	if err != nil {
		return err
	}
	parts := strings.Split(strings.TrimSpace(port), ":")
	if len(parts) < 2 {
		return fmt.Errorf("unexpected published port: %q", port)
	}
	return awaitHTTP("http://127.0.0.1:" + parts[len(parts)-1] + "/health/ready")
}

func awaitDatabase() error {
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if command("docker", "exec", database, "psql", "-U", "gokit", "-d", "gokit", "-v", "ON_ERROR_STOP=1", "-c", "select 1") == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("PostgreSQL did not become ready")
}

func awaitHTTP(url string) error {
	deadline := time.Now().Add(30 * time.Second)
	client := &http.Client{Timeout: time.Second}
	for time.Now().Before(deadline) {
		response, err := client.Get(url)
		if err == nil {
			response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("service did not become ready")
}

func command(name string, args ...string) error {
	cmd := exec.CommandContext(context.Background(), name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func output(name string, args ...string) (string, error) {
	value, err := exec.CommandContext(context.Background(), name, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %w: %s", name, err, value)
	}
	return string(value), nil
}

func cleanup() {
	_ = exec.Command("docker", "rm", "--force", service, database).Run()
	_ = exec.Command("docker", "network", "rm", network).Run()
}
