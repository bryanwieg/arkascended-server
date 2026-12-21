package compose

import (
	"ark-cli/internal/core"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"pkg/ark"
	"pkg/ark/logscan"
	"pkg/ark/runtime"
)

func DoRestartStartInstance(d *core.AppDeps, req runtime.StartCommandRequest) error {
	if dep := d.RestartStartInstance; dep != nil {
		return dep(req)
	}
	return RunStartRequest(d, startCommandRequest(req))
}

func DoRestartStopInstance(d *core.AppDeps, req runtime.StopCommandRequest) error {
	if dep := d.RestartStopInstance; dep != nil {
		return dep(req)
	}
	return runStopRequest(stopCommandRequest(req))
}

func RunRestart(d *core.AppDeps, args []string) error {
	fs := core.NewCommandFlagSet(
		"restart",
		[]string{"restart instance --instance <instance|all> [options]"},
		"Restart one or more compose services (stop then start).",
	)
	timeoutFlag := fs.String("timeout", "", "Time to allow for graceful shutdown (e.g. 5m, 30s). Forwarded to stop.")
	composeFileFlag := fs.String("compose-file", "", "Path to docker-compose.yaml (forwarded to stop/start).")
	instanceFlag := fs.String("instance", "", "Target instance name or 'all'.")
	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return err
	}
	instance := *instanceFlag
	if instance == "" {
		return errors.New("Error: --instance is required.")
	}

	timeout, err := parseTimeoutFlag(*timeoutFlag, false)
	if err != nil {
		return err
	}
	// One lock span over stop and start, so the monitor never sees the gap between them.
	err = withTargetLocks(d, *composeFileFlag, instance, stopNoServicesErr, func() error {
		if err := DoRestartStopInstance(d, stopCommandRequest{
			Instance:        instance,
			ComposeFileFlag: *composeFileFlag,
			Timeout:         timeout,
		}); err != nil {
			return err
		}
		return DoRestartStartInstance(d, startCommandRequest{
			Instance:        instance,
			ComposeFileFlag: *composeFileFlag,
			// Restart uses the same readiness wait default as `start instance`.
			WaitTimeout: DefaultStartReadyWaitTimeout,
		})
	})
	if err != nil {
		return err
	}
	core.Infof("Restarted instance target %s\n", instance)
	return nil
}

func RunSave(d *core.AppDeps, args []string) error {
	fs := core.NewCommandFlagSet(
		"save",
		[]string{"save instance --instance <instance|all> [options]"},
		"Trigger an in-game saveworld via RCON for one or more running services.",
	)
	composeFileFlag := fs.String("compose-file", "", "Path to docker-compose.yaml (default: ./docker-compose.yaml or COMPOSE_FILE).")
	instanceFlag := fs.String("instance", "", "Target instance name or 'all'.")
	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return err
	}
	instance := *instanceFlag
	if instance == "" {
		return errors.New("Error: --instance is required.")
	}

	composeFile, _, services, err := ResolveDockerComposeServiceTargets(d,
		*composeFileFlag,
		instance,
		"Error: compose config has no services to save.",
	)
	if err != nil {
		return err
	}

	failures := 0
	for _, service := range services {
		result, err := rconExec(d, composeFile, service, "saveworld")
		if err != nil {
			return err
		}
		if result.ExitCode != 0 {
			failures++
		}
	}
	if failures > 0 {
		return fmt.Errorf("Error: failed to save %d service(s)", failures)
	}
	core.Infof("Triggered saveworld for %d service(s): %s\n", len(services), strings.Join(services, ", "))
	return nil
}

// rconExec runs one RCON command in service through ark-rcon.py. The script reads
// SERVER_ADMIN_PASSWORD from the container env, so the password stays off argv;
// RCON_HOST/RCON_PORT on the host override the container's values.
func rconExec(d *core.AppDeps, composeFile, service string, command ...string) (ark.ExecResult, error) {
	var envVars []string
	for _, key := range []string{"RCON_HOST", "RCON_PORT"} {
		if v := os.Getenv(key); v != "" {
			envVars = append(envVars, fmt.Sprintf("%s=%s", key, v))
		}
	}
	argv := append([]string{"/usr/bin/python3.14", "/home/ark-user/scripts/runtime/ark-rcon.py"}, command...)
	return d.ComposeService.Exec(d.Context(), composeFile, service, argv, ark.ExecOptions{DisableTTY: true, Env: envVars})
}

// RCONCommand sends one RCON command to a running service and returns its trimmed reply;
// a non-zero ark-rcon.py exit is an error.
func RCONCommand(d *core.AppDeps, composeFile, service, command string) (string, error) {
	result, err := rconExec(d, composeFile, service, command)
	if err == nil && result.ExitCode != 0 {
		err = fmt.Errorf("rcon exit code %d: %s", result.ExitCode, strings.TrimSpace(result.Stderr))
	}
	return strings.TrimSpace(result.Stdout), err
}

// SetStopReason tells a running instance why its next stop happens ("updating to 98.9"), so the
// stop's player countdown can name it. Images older than ark-stop-reason.py fail the exec; the
// caller only warns, since the stop itself does not depend on it.
func SetStopReason(d *core.AppDeps, composeFile, service, reason string) error {
	argv := []string{"/usr/bin/python3.14", "/home/ark-user/scripts/runtime/ark-stop-reason.py", reason}
	result, err := d.ComposeService.Exec(d.Context(), composeFile, service, argv, ark.ExecOptions{DisableTTY: true})
	if err == nil && result.ExitCode != 0 {
		err = fmt.Errorf("exit code %d: %s", result.ExitCode, strings.TrimSpace(result.Stderr))
	}
	return err
}

// ParseLogTime parses a log boundary relative to now or on the UTC calendar.
func ParseLogTime(flag, value string, now time.Time) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	if at, err := time.Parse(time.RFC3339, value); err == nil {
		return at.UTC(), nil
	}
	if day, err := time.Parse(time.DateOnly, value); err == nil {
		if flag == "until" {
			return day.Add(24*time.Hour - time.Nanosecond), nil
		}
		return day, nil
	}
	if elapsed, err := time.ParseDuration(value); err == nil && elapsed > 0 {
		return now.Add(-elapsed).UTC(), nil
	}
	return time.Time{}, fmt.Errorf("Error: --%s must be an RFC3339 time, a UTC date (YYYY-MM-DD), or a positive duration such as 24h, got %q.", flag, value)
}

type logsRequest struct {
	composeFile, instance string
	timestamps            bool
	options               logscan.ReadOptions
}

func parseLogsRequest(args []string) (logsRequest, error) {
	fs := core.NewCommandFlagSet(
		"logs",
		[]string{"logs instance --instance <instance|all> [options]"},
		"Show saved and live logs for ARK instances.",
	)
	var req logsRequest
	var until *string
	fs.StringVar(&req.composeFile, "compose-file", "", "Path to docker-compose.yaml (default: ./docker-compose.yaml or COMPOSE_FILE).")
	fs.StringVar(&req.instance, "instance", "", "Target instance name or 'all'.")
	fs.BoolVar(&req.options.Follow, "follow", false, "Follow log output.")
	fs.BoolVar(&req.timestamps, "timestamps", false, "Include UTC timestamps.")
	fs.IntVar(&req.options.Tail, "tail", 200, "Number of matching lines to show from the end (0 for all).")
	since := fs.String("since", "", "Include lines from this RFC3339 time, UTC date, or duration ago.")
	fs.Func("until", "Include lines through this RFC3339 time, UTC date, or duration ago.", func(value string) error {
		until = &value
		return nil
	})
	grep := fs.String("grep", "", "Include lines whose text matches this Go regular expression.")
	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return logsRequest{}, err
	}
	err := req.setFilters(*since, until, *grep)
	return req, err
}

func (req *logsRequest) setFilters(since string, until *string, grep string) error {
	if req.instance == "" {
		return errors.New("Error: --instance is required.")
	}
	if req.options.Tail < 0 {
		return errors.New("Error: tail must be >= 0.")
	}
	if req.options.Follow && until != nil {
		return errors.New("Error: --follow cannot be used with --until.")
	}
	now := time.Now()
	var err error
	if req.options.Since, err = ParseLogTime("since", since, now); err != nil {
		return err
	}
	if until != nil {
		if req.options.Until, err = ParseLogTime("until", *until, now); err != nil {
			return err
		}
	}
	if grep != "" {
		req.options.Grep, err = regexp.Compile(grep)
		if err != nil {
			return fmt.Errorf("Error: --grep must be a Go regular expression: %w", err)
		}
	}
	return nil
}

func RunLogs(d *core.AppDeps, args []string) error {
	req, err := parseLogsRequest(args)
	if err != nil {
		return err
	}
	composeFile, _, services, err := ResolveDockerComposeServiceTargets(d, req.composeFile, req.instance,
		"Error: compose config has no services to show logs for.")
	if err != nil {
		return err
	}
	reader := logscan.Reader{Engine: d.Engine, Compose: d.ComposeService, ComposeFile: composeFile}
	return reader.Lines(d.Context(), services, req.options, func(line logscan.Line) error {
		text := line.Text
		if req.timestamps {
			text = line.Time.Format(time.RFC3339Nano) + " " + text
		}
		if req.instance == "all" {
			text = line.Service + " " + text
		}
		core.Infoln(text)
		return nil
	})
}
