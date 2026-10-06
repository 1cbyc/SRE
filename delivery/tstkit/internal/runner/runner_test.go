package runner

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Config
		wantErr bool
	}{
		{name: "defaults", args: []string{"--", "go", "test", "./..."}, want: Config{Command: []string{"go", "test", "./..."}, Image: DefaultImage, Timeout: 2 * time.Minute}},
		{name: "overrides", args: []string{"--image", "postgres:17", "--timeout", "45s", "--", "pytest"}, want: Config{Command: []string{"pytest"}, Image: "postgres:17", Timeout: 45 * time.Second}},
		{name: "missing command", args: []string{"--"}, wantErr: true},
		{name: "unknown option", args: []string{"--quiet", "--", "true"}, wantErr: true},
		{name: "image whitespace", args: []string{"--image", " postgres:18", "--", "true"}, wantErr: true},
		{name: "image too long", args: []string{"--image", strings.Repeat("x", maxImageLength+1), "--", "true"}, wantErr: true},
		{name: "zero timeout", args: []string{"--timeout", "0s", "--", "true"}, wantErr: true},
		{name: "excessive timeout", args: []string{"--timeout", "31m", "--", "true"}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Parse(test.args)
			if test.wantErr {
				if !errors.Is(err, ErrInvalidConfig) {
					t.Fatalf("expected invalid config, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %#v, want %#v", got, test.want)
			}
		})
	}
}

type fakeDatabase struct {
	url       string
	urlErr    error
	closeErr  error
	closeCall int
}

func (database *fakeDatabase) URL(context.Context) (string, error) {
	return database.url, database.urlErr
}
func (database *fakeDatabase) Close(context.Context) error {
	database.closeCall++
	return database.closeErr
}

type fakeProvisioner struct {
	database Database
	err      error
}

func (provisioner fakeProvisioner) Start(context.Context, string) (Database, error) {
	return provisioner.database, provisioner.err
}

type fakeProcess struct {
	err         error
	environment []string
	wait        bool
}

func (process *fakeProcess) Run(ctx context.Context, _ []string, environment []string, _ io.Reader, _, _ io.Writer) error {
	process.environment = environment
	if process.wait {
		<-ctx.Done()
		return ctx.Err()
	}
	return process.err
}

func TestRunInjectsURLAndCleansUp(t *testing.T) {
	database := &fakeDatabase{url: "postgres://fresh"}
	process := &fakeProcess{}
	exitCode, err := Run(context.Background(), Config{Command: []string{"test"}, Image: "postgres:17", Timeout: time.Second}, fakeProvisioner{database: database}, process, []string{"A=1", DatabaseURLEnvironment + "=stale"}, nil, io.Discard, io.Discard)
	if err != nil || exitCode != 0 {
		t.Fatalf("exit=%d err=%v", exitCode, err)
	}
	if database.closeCall != 1 {
		t.Fatalf("close calls=%d, want 1", database.closeCall)
	}
	if got := strings.Join(process.environment, "\n"); got != "A=1\n"+DatabaseURLEnvironment+"=postgres://fresh" {
		t.Fatalf("unexpected environment %q", got)
	}
}

func TestRunFailurePaths(t *testing.T) {
	tests := []struct {
		name       string
		provision  fakeProvisioner
		process    *fakeProcess
		wantCode   int
		wantError  string
		wantClosed int
	}{
		{name: "startup", provision: fakeProvisioner{err: errors.New("unavailable")}, process: &fakeProcess{}, wantCode: 1, wantError: "start PostgreSQL"},
		{name: "URL", provision: fakeProvisioner{database: &fakeDatabase{urlErr: errors.New("missing port")}}, process: &fakeProcess{}, wantCode: 1, wantError: "resolve PostgreSQL URL", wantClosed: 1},
		{name: "process", provision: fakeProvisioner{database: &fakeDatabase{url: "postgres://test"}}, process: &fakeProcess{err: errors.New("cannot execute")}, wantCode: 1, wantError: "run child command", wantClosed: 1},
		{name: "cleanup", provision: fakeProvisioner{database: &fakeDatabase{url: "postgres://test", closeErr: errors.New("daemon error")}}, process: &fakeProcess{}, wantCode: 1, wantError: "stop PostgreSQL", wantClosed: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			exitCode, err := Run(context.Background(), Config{Command: []string{"test"}, Image: "postgres:17", Timeout: time.Second}, test.provision, test.process, nil, nil, io.Discard, io.Discard)
			if exitCode != test.wantCode || err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("exit=%d err=%v", exitCode, err)
			}
			if database, ok := test.provision.database.(*fakeDatabase); ok && database.closeCall != test.wantClosed {
				t.Fatalf("close calls=%d, want %d", database.closeCall, test.wantClosed)
			}
		})
	}
}

func TestRunRejectsInvalidProgrammaticConfig(t *testing.T) {
	tests := []Config{
		{Image: "postgres:18", Timeout: time.Second},
		{Command: []string{"test"}, Timeout: time.Second},
		{Command: []string{"test"}, Image: "postgres:18"},
	}
	for _, config := range tests {
		exitCode, err := Run(context.Background(), config, fakeProvisioner{}, &fakeProcess{}, nil, nil, io.Discard, io.Discard)
		if exitCode != 2 || !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("config=%#v exit=%d err=%v", config, exitCode, err)
		}
	}
}

func TestRunPreservesChildExitCode(t *testing.T) {
	command := exec.Command("false")
	err := command.Run()
	exitCode, runErr := Run(context.Background(), Config{Command: []string{"test"}, Image: "postgres:17", Timeout: time.Second}, fakeProvisioner{database: &fakeDatabase{url: "postgres://test"}}, &fakeProcess{err: err}, nil, nil, io.Discard, io.Discard)
	if runErr != nil || exitCode != 1 {
		t.Fatalf("exit=%d err=%v", exitCode, runErr)
	}
}

func TestRunTimesOutAndCleansUp(t *testing.T) {
	database := &fakeDatabase{url: "postgres://test"}
	exitCode, err := Run(context.Background(), Config{Command: []string{"test"}, Image: "postgres:17", Timeout: 5 * time.Millisecond}, fakeProvisioner{database: database}, &fakeProcess{wait: true}, nil, nil, io.Discard, io.Discard)
	if exitCode != 124 || !errors.Is(err, context.DeadlineExceeded) || database.closeCall != 1 {
		t.Fatalf("exit=%d err=%v close=%d", exitCode, err, database.closeCall)
	}
}

func TestRunCancellationIsDistinctFromTimeout(t *testing.T) {
	database := &fakeDatabase{url: "postgres://test"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	exitCode, err := Run(ctx, Config{Command: []string{"test"}, Image: "postgres:18", Timeout: time.Second}, fakeProvisioner{database: database}, &fakeProcess{wait: true}, nil, nil, io.Discard, io.Discard)
	if exitCode != 130 || !errors.Is(err, context.Canceled) || database.closeCall != 1 {
		t.Fatalf("exit=%d err=%v close=%d", exitCode, err, database.closeCall)
	}
}

func TestExecutorDeadlineReturnsTimeoutCode(t *testing.T) {
	database := &fakeDatabase{url: "postgres://test"}
	exitCode, err := Run(context.Background(), Config{Command: []string{"go", "version"}, Image: "postgres:18", Timeout: time.Nanosecond}, fakeProvisioner{database: database}, Executor{}, nil, nil, io.Discard, io.Discard)
	if exitCode != 124 || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("exit=%d err=%v", exitCode, err)
	}
}
