package schedule

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"pkg/ark"

	"github.com/robfig/cron/v3"
)

// Runner runs due schedules one at a time on a clock.
type Runner struct {
	Service     *Service
	Compose     ark.ComposeService
	ComposeFile string                                            // holds the schedules
	RunOne      func(ctx context.Context, s BackupSchedule) error // errors are logged, never stop the loop
	Now         func() time.Time                                  // default time.Now
	Logf        func(format string, args ...any)

	busy sync.Mutex // held by the running schedule or by WhenIdle
}

// Run catches up once at start, then on each tick runs every enabled schedule of a known type due in (prev, now],
// in schedule-name order, one at a time, and returns when ctx is done (after the run in progress ends).
func (r *Runner) Run(ctx context.Context, tick <-chan time.Time) {
	start := r.now()
	r.CatchUp(ctx, start)
	prev := start
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick:
			// The tick value can be stale (one stays buffered during a long run); the window uses the clock.
			prev = r.Step(ctx, prev, r.now())
		}
	}
}

// CatchUp runs each enabled backup schedule (other types are not caught up) whose state has a LastStartedAt t with Next(t) <= now, or whose
// LastStatus is "running" while r.Service.LockHeld(name) is false (a run killed before it finished).
func (r *Runner) CatchUp(ctx context.Context, now time.Time) {
	r.runDue(ctx, func(s BackupSchedule, sched cron.Schedule) bool {
		if s.Type != TypeBackup {
			return false
		}
		state, ok := r.Service.LoadRunState(s.Name)
		if !ok || state.LastStartedAt == "" {
			return false
		}
		if state.LastStatus == "running" && !r.Service.LockHeld(s.Name) {
			return true
		}
		started, err := time.Parse(time.RFC3339, state.LastStartedAt)
		if err != nil {
			r.Logf("schedule %s: unreadable last start %q: %v", s.Name, state.LastStartedAt, err)
			return false
		}
		return !sched.Next(started.In(time.Local)).After(now.In(time.Local))
	})
}

// WhenIdle runs fn while no schedule runs and holds new ones until fn returns. It returns false, without running fn,
// when a schedule is running.
func (r *Runner) WhenIdle(fn func()) bool {
	if !r.busy.TryLock() {
		return false
	}
	defer r.busy.Unlock()
	fn()
	return true
}

// Step runs schedules with Next(prev) <= now and returns now (the next prev).
func (r *Runner) Step(ctx context.Context, prev, now time.Time) time.Time {
	r.runDue(ctx, func(_ BackupSchedule, sched cron.Schedule) bool {
		return !sched.Next(prev.In(time.Local)).After(now.In(time.Local))
	})
	return now
}

func (r *Runner) now() time.Time {
	if r.Now == nil {
		return time.Now()
	}
	return r.Now()
}

// runDue reloads the schedules from the compose file and runs, in name order, each enabled schedule of a known type that due accepts,
// stopping between runs once ctx is done.
func (r *Runner) runDue(ctx context.Context, due func(BackupSchedule, cron.Schedule) bool) {
	file, err := r.Service.LoadScheduleFile(ctx, r.Compose, r.ComposeFile)
	if err != nil {
		r.Logf("schedules unreadable: %v", err)
		return
	}
	sorted := slices.SortedFunc(slices.Values(file.Schedules), func(a, b BackupSchedule) int {
		return strings.Compare(a.Name, b.Name)
	})
	for _, s := range sorted {
		if ctx.Err() != nil {
			return
		}
		if !s.Enabled || !KnownType(s.Type) {
			continue
		}
		sched, err := ParseCron(s.Cron)
		if err != nil {
			r.Logf("schedule %s skipped: invalid cron %q: %v", s.Name, s.Cron, err)
			continue
		}
		if !due(s, sched) {
			continue
		}
		if err := r.runExclusive(ctx, s); err != nil {
			r.Logf("schedule %s failed: %v", s.Name, err)
		}
	}
}

func (r *Runner) runExclusive(ctx context.Context, s BackupSchedule) error {
	r.busy.Lock()
	defer r.busy.Unlock()
	// A shutdown signal must not abort a run midway.
	return r.RunOne(context.WithoutCancel(ctx), s)
}
