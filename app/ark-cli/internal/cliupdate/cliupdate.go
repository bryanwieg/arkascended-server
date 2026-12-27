package cliupdate

import (
	"ark-cli/internal/compose"
	"ark-cli/internal/core"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"syscall"

	"pkg/ark"
	pkgcliupdate "pkg/ark/cliupdate"
	"pkg/ark/update"
)

const skipVariable = "ARK_SKIP_UPDATE_CHECK"

// booleanFlags names every command's flags that take no value. A boolean flag missing here hides a --compose-file
// after it from the startup check. They are listed because the registry that knows the commands imports this package.
var booleanFlags = []string{
	"all", "auto-start", "auto-update", "check", "disabled", "dry-run", "enabled", "follow", "force", "h", "help",
	"interactive", "json", "kill", "listen", "no-server-password", "no-wait", "patch", "recreate", "replace-all",
	"restart", "rollout", "skip-backup", "skip-confirm", "timestamps", "user-only",
}

// CheckAtStart installs a newer release and reruns the command on it when the project enables auto-update, or warns.
// args start at the verb.
func CheckAtStart(d *core.AppDeps, args []string) {
	command := strings.Join(args[:min(2, len(args))], " ")
	if d.CLIUpdate == nil || os.Getenv(skipVariable) == "1" || slices.Contains([]string{"", "run scheduler", "update cli"}, command) {
		return
	}
	autoUpdate, err := pkgcliupdate.LoadAutoUpdate(update.StateDir(selectedComposeFile(args)))
	if err != nil {
		core.Warnf("Warning: auto-update is off: %v\n", err)
	}
	status, err := d.CLIUpdate.Check(d.Context(), false)
	if err != nil {
		return
	}
	if status.Newest.Major > status.Current.Major {
		core.Warnf("ark-cli %s is a new major version, which ark-cli does not install itself: %s\n", status.Newest, status.NewestURL)
	}
	if status.Latest.Compare(status.Current) <= 0 {
		return
	}
	if !autoUpdate || d.CLIUpdate.RecentlyFailed(status.Latest) || !d.CLIUpdate.CanReplace() {
		core.Warnf("Warning: ark-cli %s is available. Install it with: ark-cli update cli\n", status.Latest)
		return
	}
	installAndRerun(d, status.Latest)
}

// selectedComposeFile returns the compose file the command in args will use, before the command parses its flags.
func selectedComposeFile(args []string) string {
	fs := flag.NewFlagSet("", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	composeFileFlag := fs.String("compose-file", "", "")
	for _, name := range booleanFlags {
		fs.Bool(name, false, "")
	}
	for _, arg := range args {
		name, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if strings.HasPrefix(arg, "-") && name != "" && fs.Lookup(name) == nil {
			fs.String(name, "", "")
		}
	}
	// The command stops at the same bad argument and reports it itself.
	_, _ = core.ParseCommandArgs(fs, args, core.CommandArgSpec{MaxPositionals: -1})
	return compose.ResolveComposeFile(*composeFileFlag)
}

// installAndRerun returns only when the current process has to run the command itself.
func installAndRerun(d *core.AppDeps, version ark.Version) {
	result, err := d.CLIUpdate.Install(d.Context(), version)
	if err == nil && !result.Replaced {
		err = fmt.Errorf("cannot replace %s", result.BinaryPath)
	}
	if err != nil {
		reason := errors.Join(err, d.CLIUpdate.RecordFailedInstall(version)).Error()
		core.Warnf("Warning: could not install ark-cli %s: %s\n", version, strings.ReplaceAll(reason, "\n", "; "))
		return
	}
	core.Warnf("Updated ark-cli to %s.\n", version)
	inherited := slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(entry, skipVariable+"=") })
	err = syscall.Exec(result.BinaryPath, os.Args, append(inherited, skipVariable+"=1")) //nolint:gosec // runs the binary Install just verified with the user's own arguments
	core.Warnf("Warning: could not run the updated %s: %v\n", result.BinaryPath, err)
}

func RunEnableAutoUpdate(_ *core.AppDeps, args []string) error {
	return runAutoUpdateChoice(args, "enable auto-update", true)
}

func RunDisableAutoUpdate(_ *core.AppDeps, args []string) error {
	return runAutoUpdateChoice(args, "disable auto-update", false)
}

func runAutoUpdateChoice(args []string, name string, enabled bool) error {
	state := "off"
	if enabled {
		state = "on"
	}
	fs := core.NewCommandFlagSet(name, []string{name + " [--compose-file <path>]"}, "Turn automatic updates of ark-cli and the scheduler "+state+" for this project.")
	composeFileFlag := fs.String("compose-file", "", "Path to docker-compose.yaml (default: ./docker-compose.yaml or COMPOSE_FILE).")
	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return err
	}
	composeFile := compose.ResolveComposeFile(*composeFileFlag)
	if err := compose.RequireComposeFile(composeFile); err != nil {
		return err
	}
	if err := pkgcliupdate.SaveAutoUpdate(update.StateDir(composeFile), enabled); err != nil {
		return fmt.Errorf("Error: could not save the auto-update setting: %w", err)
	}
	core.Infof("Auto-update is %s for ark-cli and the scheduler.\n", state)
	return nil
}
