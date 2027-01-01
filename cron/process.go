package cron

// Go cannot safely fork a running program, and functions cannot be serialized.
// So a forked job is a registered type: its fields are encoded as JSON, the
// current binary is started again (fork and exec), and the child decodes the
// job and calls Handle.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

const (
	childEnv = "KEYKEEPER_CRON_JOB"
	// stopGrace is how long a child has to exit after SIGTERM.
	stopGrace = 5 * time.Second
)

var registry = map[string]func() Job{}

// Register makes a job type available to forked processes. newJob must return
// a pointer. Call Register from an init function.
func Register(kind string, newJob func() Job) {
	registry[kind] = newJob
}

// Fork wraps job so that each run happens in its own process. Only exported
// fields reach the child, and changes made there do not come back.
func Fork(kind string, job Job) (Job, error) {
	if _, ok := registry[kind]; !ok {
		return nil, fmt.Errorf("cron: job kind %q is not registered", kind)
	}
	payload, err := json.Marshal(job)
	if err != nil {
		return nil, fmt.Errorf("cron: encode job %q: %w", kind, err)
	}

	return JobFunc(func(ctx context.Context) error {
		path, err := os.Executable()
		if err != nil {
			return err
		}
		cmd := exec.CommandContext(ctx, path)
		cmd.Env = append(os.Environ(), childEnv+"="+kind)
		cmd.Stdin = bytes.NewReader(payload)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
		cmd.WaitDelay = stopGrace
		return cmd.Run()
	}), nil
}

// RunChild must be the first call in main of any program that uses Fork. In a
// forked process it runs the job and exits; otherwise it does nothing.
func RunChild() {
	kind, ok := os.LookupEnv(childEnv)
	if !ok {
		return
	}
	os.Unsetenv(childEnv)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := runChild(ctx, kind, os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func runChild(ctx context.Context, kind string, payload io.Reader) error {
	newJob, ok := registry[kind]
	if !ok {
		return fmt.Errorf("cron: job kind %q is not registered", kind)
	}
	job := newJob()
	if err := json.NewDecoder(payload).Decode(job); err != nil {
		return fmt.Errorf("cron: decode job %q: %w", kind, err)
	}
	return handle(ctx, job)
}
