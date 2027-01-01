/*
* Cron is a demon that will dispatch process on a specific time
* Or run a job on time intervals
*/

// TODO:
//	1- Build Scheduler
//	2- build timekeeper that is responsible for time accuracy
//	3- use posix api to fork a process for each demaon
//	4- use channels and coroutin groups for process management and monitoring
//	5- evey process is passed as a callback or a serialized go file with a function handle that the dispatcher should run
//	all code to be serialized should make use of interfaces to force handle function

package cron

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"reflect"
	"syscall"
)

var daemon = NewScheduler()

// RegisterProcess adds a process to the daemon. A pointer job runs in its own
// forked process and gets only its exported fields. A JobFunc cannot be sent to
// another process, so it runs in a goroutine of the daemon.
// Register every process before calling RunDaemon.
func RegisterProcess(name string, schedule Schedule, job Job) error {
	if _, isFunc := job.(JobFunc); isFunc {
		return daemon.Add(name, schedule, job)
	}

	kind := reflect.TypeOf(job)
	if kind == nil || kind.Kind() != reflect.Pointer {
		return errors.New("cron: job must be a pointer or a JobFunc")
	}
	if _, taken := registry[name]; taken {
		return fmt.Errorf("cron: process %q is already registered", name)
	}
	Register(name, func() Job { return reflect.New(kind.Elem()).Interface().(Job) })

	forked, err := Fork(name, job)
	if err == nil {
		err = daemon.Add(name, schedule, forked)
	}
	if err != nil {
		delete(registry, name) // leave the name free to try again
	}
	return err
}

// RunDaemon is the function the daemon runs on. It dispatches the registered
// processes and logs failures, until ctx is done, the program gets SIGINT or
// SIGTERM, or no process has a run left.
//
// A forked process starts the program again, so main must reach RunDaemon by
// registering the same processes, without reading stdin on the way.
func RunDaemon(ctx context.Context) error {
	RunChild() // in a forked process this runs the job and exits

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	done := make(chan error, 1)
	go func() { done <- daemon.Run(ctx) }()

	for event := range daemon.Events() {
		// A job stopped by shutdown is not a failure.
		if event.Kind == Failed && ctx.Err() == nil {
			log.Printf("cron: %s failed: %v", event.Job, event.Err)
		}
	}
	return <-done
}
