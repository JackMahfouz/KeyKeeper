package cron

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Schedule says when a job runs. Set At to run once at a time, Every to repeat
// at an interval, or both to repeat starting at At.
type Schedule struct {
	At    time.Time
	Every time.Duration
}

// EventKind says what happened to a job.
type EventKind string

const (
	Started  EventKind = "started"
	Finished EventKind = "finished"
	Failed   EventKind = "failed"
)

// Event reports the progress of a job.
type Event struct {
	Job  string
	Kind EventKind
	Time time.Time
	Err  error
}

type entry struct {
	name     string
	schedule Schedule
	job      Job
}

// Scheduler dispatches jobs on their schedules.
type Scheduler struct {
	mu      sync.Mutex
	entries []entry
	started bool
	events  chan Event
}

// NewScheduler returns an empty Scheduler.
func NewScheduler() *Scheduler {
	return &Scheduler{events: make(chan Event, 64)}
}

// Events delivers job events and is closed when Run returns. Events are
// dropped while the buffer is full, so a slow reader never delays a job.
func (s *Scheduler) Events() <-chan Event {
	return s.events
}

// Add registers a job. It must be called before Run.
func (s *Scheduler) Add(name string, schedule Schedule, job Job) error {
	if job == nil {
		return errors.New("cron: job is nil")
	}
	if schedule.Every < 0 || (schedule.Every == 0 && schedule.At.IsZero()) {
		return errors.New("cron: schedule needs At or a positive Every")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started {
		return errors.New("cron: scheduler already started")
	}
	s.entries = append(s.entries, entry{name, schedule, job})
	return nil
}

// Run dispatches jobs until ctx is done or no job has a run left. It returns
// after the running jobs have returned. A Scheduler can only be run once.
func (s *Scheduler) Run(ctx context.Context) error {
	s.mu.Lock()
	if s.started {
		s.mu.Unlock()
		return errors.New("cron: scheduler already started")
	}
	s.started = true
	s.mu.Unlock()

	var group sync.WaitGroup
	for _, e := range s.entries {
		group.Go(func() { s.serve(ctx, e) })
	}
	group.Wait()
	close(s.events)
	return ctx.Err()
}

// serve runs one job on its schedule. A job never overlaps with itself.
func (s *Scheduler) serve(ctx context.Context, e entry) {
	next := e.schedule.At
	if next.IsZero() {
		next = time.Now().Add(e.schedule.Every)
	}

	for waitUntil(ctx, next) == nil {
		s.emit(e.name, Started, nil)
		if err := handle(ctx, e.job); err != nil {
			s.emit(e.name, Failed, err)
		} else {
			s.emit(e.name, Finished, nil)
		}

		if e.schedule.Every == 0 {
			return
		}
		next = nextRun(next, time.Now(), e.schedule.Every)
	}
}

// handle turns a panic into an error, so one job cannot stop the scheduler.
func handle(ctx context.Context, job Job) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("cron: job panicked: %v", r)
		}
	}()
	return job.Handle(ctx)
}

func (s *Scheduler) emit(name string, kind EventKind, err error) {
	select {
	case s.events <- Event{Job: name, Kind: kind, Time: time.Now(), Err: err}:
	default:
	}
}
