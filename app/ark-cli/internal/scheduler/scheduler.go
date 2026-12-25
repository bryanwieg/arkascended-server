// Package scheduler implements the foreground `run scheduler` service command.
package scheduler

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	"ark-cli/internal/compose"
	"ark-cli/internal/core"
	clischedule "ark-cli/internal/schedule"

	"pkg/ark"
	"pkg/ark/backup"
	"pkg/ark/health"
	"pkg/ark/host"
	"pkg/ark/lifecycle"
	"pkg/ark/logcapture"
	"pkg/ark/schedule"
	"pkg/ark/update"
)

// RestartStopTimeout bounds a monitor restart's stop: an empty healthy server stops in ~30 s; a hung one is
// SIGKILLed by the engine instead of running the 5-minute player countdown (design 13).
const RestartStopTimeout = 2 * time.Minute

// defaultLogRetentionDays is the log retention when ARK_LOG_RETENTION_DAYS is unset or not a positive integer.
const defaultLogRetentionDays = 31

// healthListenAddr is where the health endpoint listens; tests use 127.0.0.1:0.
var healthListenAddr = fmt.Sprintf(":%d", HealthContainerPort)

// RunRunScheduler runs every enabled schedule when due, the health monitor and the self-update check until
// SIGINT/SIGTERM; with --recreate it only recreates the scheduler service.
func RunRunScheduler(d *core.AppDeps, args []string) error {
	fs := core.NewCommandFlagSet("run scheduler", []string{"run scheduler [--recreate]"}, "Run schedules and health checks in the foreground until stopped (scheduler service).")
	recreate := fs.Bool("recreate", false, "Bring the scheduler service up on the image its tag now names, then exit (used by the scheduler's self-update).")
	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return err
	}
	composeFile := compose.ResolveComposeFile("")
	if err := compose.RequireComposeFile(composeFile); err != nil {
		return err
	}
	if *recreate {
		return recreateScheduler(d, composeFile)
	}
	ln, err := (&net.ListenConfig{}).Listen(d.Context(), "tcp", healthListenAddr)
	if err != nil {
		return fmt.Errorf("Error: health endpoint cannot listen on %s: %w", healthListenAddr, err)
	}
	return runForeground(d, composeFile, ln)
}

func runForeground(d *core.AppDeps, composeFile string, ln net.Listener) error {
	ctx, cancel := context.WithCancel(d.Context()) // also ends the loops when the health endpoint fails
	defer cancel()
	// Backups read their context from core.CurrentAppDeps() (internal/backup/create_runtime.go), so d must be
	// the current deps (the registry passes it); a stop signal must not abort a backup midway.
	d.Ctx = context.WithoutCancel(ctx)
	d.RuntimeHelper.Ctx = d.Ctx
	resubscribe, unsubscribe := notifyStop(cancel)
	defer unsubscribe()

	core.Infof("Scheduler started (TZ %s, schedules %s)\n", time.Local, composeFile)
	runner := schedule.Runner{
		Service:     d.ScheduleService.ForComposeFile(composeFile),
		Compose:     d.ComposeService,
		ComposeFile: composeFile,
		RunOne: func(_ context.Context, s schedule.BackupSchedule) error {
			// Came due during a self-update handoff: the new scheduler's catch-up needs its run state unchanged.
			if ctx.Err() != nil {
				return nil
			}
			defer resubscribe()
			return clischedule.RunScheduleOnce(d, composeFile, s)
		},
		Logf: logf,
	}
	updater := &selfUpdater{d: d, composeFile: composeFile, whenIdle: runner.WhenIdle, resubscribe: resubscribe}
	capture := newCapture(d, composeFile, logf)
	monitor := newMonitor(d, composeFile, time.Now(), logf)
	monitor.LogCapture = capture.Health
	monitor.SelfUpdate = updater.last.Load
	shutdown := serveHealth(ln, monitor, cancel)

	runLoops(ctx, monitor, func(ctx context.Context) { runner.Run(ctx, minuteTicks(ctx)) }, capture.Run, updater.run)

	if err := shutdown(); err != nil {
		return err
	}
	core.Infoln("Scheduler stopped")
	return nil
}

func logf(format string, args ...any) { core.Infof(format+"\n", args...) }

// notifyStop calls stop on SIGINT and SIGTERM until unsubscribe. A Compose one-off run drops every signal
// subscription of the process (signal.Reset), so resubscribe must follow each.
func notifyStop(stop func()) (resubscribe, unsubscribe func()) {
	signals := make(chan os.Signal, 1)
	resubscribe = func() { signal.Notify(signals, os.Interrupt, syscall.SIGTERM) }
	resubscribe()
	go func() {
		for range signals {
			stop()
		}
	}()
	return resubscribe, func() {
		signal.Stop(signals)
		close(signals)
	}
}

// serveHealth serves the monitor's latest report on ln until shutdown. It calls failed whenever serving ends, also
// after shutdown.
func serveHealth(ln net.Listener, monitor *health.Monitor, failed func()) (shutdown func() error) {
	srv := &http.Server{Handler: health.Handler(monitor.Latest, time.Now), ReadHeaderTimeout: 5 * time.Second}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln); failed() }()
	return func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx) // a slow client only delays the exit by the timeout
		if err := <-served; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("Error: health endpoint on %s stopped: %w", healthListenAddr, err)
		}
		return nil
	}
}

// runLoops runs the health monitor and loops until ctx ends, and waits for all of them.
func runLoops(ctx context.Context, monitor *health.Monitor, loops ...func(context.Context)) {
	var wg sync.WaitGroup
	ticker := time.NewTicker(time.Minute) // the monitor needs no alignment
	defer ticker.Stop()
	wg.Go(func() { monitor.Run(ctx, ticker.C) })
	for _, loop := range loops {
		wg.Go(func() { loop(ctx) })
	}
	wg.Wait()
}

// newCapture builds the log capture of composeFile's project, keeping daily files ARK_LOG_RETENTION_DAYS days.
func newCapture(d *core.AppDeps, composeFile string, logf func(string, ...any)) *logcapture.Capture {
	days := defaultLogRetentionDays
	if v := os.Getenv("ARK_LOG_RETENTION_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			core.Warnf("Warning: ARK_LOG_RETENTION_DAYS=%q is not a positive integer; keeping logs %d days\n", v, defaultLogRetentionDays)
		} else {
			days = n
		}
	}
	return &logcapture.Capture{Engine: d.Engine, Compose: d.ComposeService, ComposeFile: composeFile, RetentionDays: days, Now: time.Now, Logf: logf}
}

// minuteTicks ticks just after each wall-clock minute starts, so a schedule due at hh:mm runs then; a
// time.Ticker counts from the scheduler's start and ran schedules up to a minute late. Like a Ticker, it
// drops a tick the runner is too busy to take.
func minuteTicks(ctx context.Context) <-chan time.Time {
	c := make(chan time.Time, 1)
	go func() {
		for {
			timer := time.NewTimer(untilNextMinute(time.Now()))
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case t := <-timer.C:
				select {
				case c <- t:
				default:
				}
			}
		}
	}()
	return c
}

// untilNextMinute is the wait from now to the start of the next minute (a full minute when now is on one).
func untilNextMinute(now time.Time) time.Duration {
	return now.Truncate(time.Minute).Add(time.Minute).Sub(now)
}

// newMonitor wires the health monitor for composeFile; started is the scheduler's start time.
func newMonitor(d *core.AppDeps, composeFile string, started time.Time, logf func(string, ...any)) *health.Monitor {
	backupRoot := core.BackupRootDirForComposeFile(composeFile)
	return &health.Monitor{
		Probe:       &health.Probe{Compose: d.ComposeService, Engine: d.Engine, Checker: d.HealthChecker, UDP: host.ProbeUE5UDP, Now: time.Now},
		ComposeFile: composeFile,
		LoadProject: func(ctx context.Context) (*ark.ComposeProject, error) {
			return d.ComposeService.LoadProject(ctx, composeFile)
		},
		Schedules: func(now time.Time) []health.CheckResult {
			var checks []health.CheckResult
			for _, s := range d.ScheduleService.ForComposeFile(composeFile).Health(d.Context(), d.ComposeService, composeFile, now, started) {
				checks = append(checks, health.CheckResult{Name: s.Name, OK: s.OK, Detail: s.Detail})
			}
			return checks
		},
		LockHeld: func(inst string) (bool, error) {
			return backup.InstanceLockHeld(backup.InstanceLockDir(backupRoot, inst), inst)
		},
		Restart: func(ctx context.Context, inst string) error {
			release, err := backup.AcquireInstanceLock(backup.InstanceLockDir(backupRoot, inst), inst, 0)
			if errors.Is(err, backup.ErrLockHeld) {
				return health.ErrInstanceBusy
			}
			if err != nil {
				return err
			}
			defer release()
			// A stop signal must not leave the instance stopped halfway (stop_grace_period 8m covers both).
			noCancel := context.WithoutCancel(ctx)
			services := []string{inst}
			// Start even when the stop failed: a half-stopped instance is worse than a failed start attempt.
			stopErr := d.Lifecycle.Stop(noCancel, lifecycle.StopRequest{ComposeFile: composeFile, Services: services, Timeout: RestartStopTimeout})
			_, startErr := d.Lifecycle.Start(noCancel, lifecycle.StartRequest{ComposeFile: composeFile, Services: services, PullPolicy: "never"})
			return errors.Join(stopErr, startErr)
		},
		HealthPath: healthPath(composeFile),
		Now:        time.Now,
		Logf:       logf,
	}
}

// healthPath is the monitor's report file for composeFile.
func healthPath(composeFile string) string {
	return filepath.Join(update.StateDir(composeFile), "state", "scheduler", "health.json")
}
