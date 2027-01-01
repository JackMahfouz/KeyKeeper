package cron

import (
	"context"
	"time"
)

// maxSleep bounds each sleep, so a wall clock change or a suspended machine
// is noticed within this long.
const maxSleep = time.Second

// waitUntil blocks until the wall clock reaches at, or ctx is done.
func waitUntil(ctx context.Context, at time.Time) error {
	at = at.Round(0) // drop the monotonic reading to compare wall clock time
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		left := at.Sub(time.Now().Round(0))
		if left <= 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(left, maxSleep)):
		}
	}
}

// nextRun returns the first time after now on the grid last + n*every. Keeping
// to the grid stops drift, and missed runs are skipped instead of piling up.
func nextRun(last, now time.Time, every time.Duration) time.Time {
	next := last.Add(every)
	if behind := now.Sub(next); behind >= 0 {
		next = next.Add((behind/every + 1) * every)
	}
	return next
}
