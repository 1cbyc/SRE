package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

const DatabaseURLEnvironment = "TSTKIT_DATABASE_URL"

var ErrInvalidConfig = errors.New("invalid configuration")

type Config struct {
	Command []string
	Image   string
	Timeout time.Duration
}

type Database interface {
	URL(context.Context) (string, error)
	Close(context.Context) error
}

type Provisioner interface {
	Start(context.Context, string) (Database, error)
}

type Process interface {
	Run(context.Context, []string, []string, io.Reader, io.Writer, io.Writer) error
}

type Executor struct{}

func (Executor) Run(ctx context.Context, command, environment []string, stdin io.Reader, stdout, stderr io.Writer) error {
	child := exec.CommandContext(ctx, command[0], command[1:]...)
	child.Env = environment
	child.Stdin = stdin
	child.Stdout = stdout
	child.Stderr = stderr
	return child.Run()
}

func Parse(args []string) (Config, error) {
	config := Config{Image: "postgres:17.6-alpine3.22", Timeout: 2 * time.Minute}
	for len(args) > 0 && args[0] != "--" {
		switch args[0] {
		case "--image":
			if len(args) < 2 || strings.TrimSpace(args[1]) == "" {
				return Config{}, fmt.Errorf("%w: --image requires a value", ErrInvalidConfig)
			}
			config.Image, args = args[1], args[2:]
		case "--timeout":
			if len(args) < 2 {
				return Config{}, fmt.Errorf("%w: --timeout requires a value", ErrInvalidConfig)
			}
			timeout, err := time.ParseDuration(args[1])
			if err != nil || timeout <= 0 || timeout > 30*time.Minute {
				return Config{}, fmt.Errorf("%w: timeout must be greater than zero and at most 30m", ErrInvalidConfig)
			}
			config.Timeout, args = timeout, args[2:]
		default:
			return Config{}, fmt.Errorf("%w: unknown option %q", ErrInvalidConfig, args[0])
		}
	}
	if len(args) == 0 || args[0] != "--" || len(args) == 1 {
		return Config{}, fmt.Errorf("%w: expected -- followed by a command", ErrInvalidConfig)
	}
	config.Command = append([]string(nil), args[1:]...)
	return config, nil
}

func Run(ctx context.Context, config Config, provisioner Provisioner, process Process, environment []string, stdin io.Reader, stdout, stderr io.Writer) (exitCode int, err error) {
	ctx, cancel := context.WithTimeout(ctx, config.Timeout)
	defer cancel()

	database, err := provisioner.Start(ctx, config.Image)
	if err != nil {
		return 1, fmt.Errorf("start PostgreSQL: %w", err)
	}
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cleanupCancel()
		if closeErr := database.Close(cleanupCtx); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("stop PostgreSQL: %w", closeErr))
			if exitCode == 0 {
				exitCode = 1
			}
		}
	}()

	databaseURL, err := database.URL(ctx)
	if err != nil {
		return 1, fmt.Errorf("resolve PostgreSQL URL: %w", err)
	}
	environment = replaceEnvironment(environment, DatabaseURLEnvironment, databaseURL)
	if err := process.Run(ctx, config.Command, environment, stdin, stdout, stderr); err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			return exitError.ExitCode(), nil
		}
		if ctx.Err() != nil {
			return 124, fmt.Errorf("child command deadline: %w", ctx.Err())
		}
		return 1, fmt.Errorf("run child command: %w", err)
	}
	return 0, nil
}

func replaceEnvironment(environment []string, key, value string) []string {
	prefix := key + "="
	result := make([]string, 0, len(environment)+1)
	for _, item := range environment {
		if !strings.HasPrefix(item, prefix) {
			result = append(result, item)
		}
	}
	return append(result, prefix+value)
}

var _ Process = Executor{}
