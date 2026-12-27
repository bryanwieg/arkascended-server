package cliupdate

import (
	"ark-cli/internal/compose"
	"ark-cli/internal/core"
	"ark-cli/internal/scheduler"
	"fmt"
	"regexp"

	pkgcliupdate "pkg/ark/cliupdate"
)

var shellSpecialPattern = regexp.MustCompile(`[^\w/.,:=@%+-]`)

func RunUpdateCLI(d *core.AppDeps, args []string) error {
	fs := core.NewCommandFlagSet(
		"update cli",
		[]string{"update cli [--check] [--compose-file <path>]"},
		"Install the newest ark-cli release of the current major version, or print the sudo command that installs it when ark-cli cannot replace its own binary. Then move the project's scheduler to the newest published image of that major.",
	)
	checkOnly := fs.Bool("check", false, "Only report the current, newest in major and newest overall versions.")
	composeFileFlag := fs.String("compose-file", "", "Path to docker-compose.yaml (default: ./docker-compose.yaml or COMPOSE_FILE).")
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
	return scheduler.UpdateToNewestImage(d, compose.ResolveComposeFile(*composeFileFlag))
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
