package cliupdate

import (
	"ark-cli/internal/core"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"syscall"

	"pkg/ark"
)

const skipVariable = "ARK_SKIP_UPDATE_CHECK"

// CheckAtStart installs a newer release and reruns the command on it, or warns. args start at the verb.
func CheckAtStart(d *core.AppDeps, args []string) {
	command := strings.Join(args[:min(2, len(args))], " ")
	if d.CLIUpdate == nil || os.Getenv(skipVariable) == "1" || slices.Contains([]string{"", "run scheduler", "update cli"}, command) {
		return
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
	if d.CLIUpdate.RecentlyFailed(status.Latest) || !d.CLIUpdate.CanReplace() {
		core.Warnf("Warning: ark-cli %s is available. Install it with: ark-cli update cli\n", status.Latest)
		return
	}
	installAndRerun(d, status.Latest)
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

func RunEnableAutoUpdate(d *core.AppDeps, args []string) error {
	return nil
}

func RunDisableAutoUpdate(d *core.AppDeps, args []string) error {
	return nil
}
