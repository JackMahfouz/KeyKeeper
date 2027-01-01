package cron

import "context"

// Job is anything the scheduler can run. Handle should return when ctx is done.
type Job interface {
	Handle(ctx context.Context) error
}

// JobFunc lets a callback be used as a Job.
type JobFunc func(ctx context.Context) error

// Handle calls f.
func (f JobFunc) Handle(ctx context.Context) error {
	return f(ctx)
}
