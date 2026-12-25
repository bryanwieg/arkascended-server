package cliupdate

import (
	"ark-cli/internal/core"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"pkg/ark"
	pkgcliupdate "pkg/ark/cliupdate"
)

const skipVariable = "ARK_SKIP_UPDATE_CHECK"

var shellSpecialPattern = regexp.MustCompile(`[^\w/.,:=@%+-]`)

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

func RunUpdateCLI(d *core.AppDeps, args []string) error {
	fs := core.NewCommandFlagSet(
		"update cli",
		[]string{"update cli [--check]"},
		"Install the newest ark-cli release of the current major version, or print the sudo command that installs it when ark-cli cannot replace its own binary.",
	)
	checkOnly := fs.Bool("check", false, "Only report the current, newest in major and newest overall versions.")
	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return err
	}
	status, err := d.CLIUpdate.Check(d.Context(), true)
	if err != nil {
		return fmt.Errorf("Error: could not check for a newer ark-cli: %w", err)
	}
	newMajor := status.Newest.Major > status.Current.Major
	if *checkOnly {
		printVersions(status, newMajor)
		return nil
	}
	if err := installLatest(d, status); err != nil {
		return err
	}
	if newMajor {
		core.Infof("ark-cli %s is a new major version, which update cli does not install: %s\n", status.Newest, status.NewestURL)
	}
	return nil
}

func printVersions(status pkgcliupdate.Status, newMajor bool) {
	newest := status.Newest.String()
	if newMajor {
		newest += " (" + status.NewestURL + ")"
	}
	core.PrintDetailKV([][2]string{
		{"current", status.Current.String()},
		{"newest in major", status.Latest.String()},
		{"newest overall", newest},
	})
}

func installLatest(d *core.AppDeps, status pkgcliupdate.Status) error {
	if status.Latest.Compare(status.Current) <= 0 {
		core.Infof("ark-cli %s is up to date in major version %d.\n", status.Current, status.Current.Major)
		return nil
	}
	result, err := d.CLIUpdate.Install(d.Context(), status.Latest)
	if err != nil {
		return fmt.Errorf("Error: could not install ark-cli %s: %w", status.Latest, err)
	}
	if result.Replaced {
		core.Infof("Updated ark-cli from %s to %s.\n", status.Current, status.Latest)
		return nil
	}
	core.Infof("ark-cli cannot replace %s. Install the downloaded ark-cli %s with:\n", result.BinaryPath, status.Latest)
	core.Infof("sudo install -m 0755 %s %s\n", shellEscape(result.Downloaded), shellEscape(result.BinaryPath))
	return nil
}

func shellEscape(path string) string {
	return shellSpecialPattern.ReplaceAllString(path, `\$0`)
}
