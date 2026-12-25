package scheduler

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"time"

	"ark-cli/internal/compose"
	"ark-cli/internal/core"

	"pkg/ark"
	"pkg/ark/health"
	"pkg/ark/runtime"
	"pkg/ark/schedule"
)

// RunCheckScheduler prints the scheduler's health report; an error (exit 1) when it is missing, stale or
// unhealthy. The scheduler service uses it as its Docker healthcheck.
func RunCheckScheduler(d *core.AppDeps, args []string) error {
	flags := core.NewCommandFlagSet("check scheduler", []string{"check scheduler [--json]"}, "Show scheduler health (exit 1 when unhealthy, stale or missing).")
	composeFileFlag := flags.String("compose-file", "", "Path to docker-compose.yaml (default: ./docker-compose.yaml or COMPOSE_FILE).")
	jsonFlag := flags.Bool("json", false, "Print the health report as JSON.")
	if err := core.ParseNoPositionalArgs(flags, args); err != nil {
		return err
	}
	composeFile := compose.ResolveComposeFile(*composeFileFlag)
	warnImageMismatch(d, composeFile)
	path := healthPath(composeFile)
	report, err := health.LoadReport(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("Error: no scheduler health report at %s; is the scheduler running?", path)
	case err != nil:
		return fmt.Errorf("Error: unreadable scheduler health report: %w", err)
	case time.Since(report.Time) > health.ReportStaleAfter:
		return fmt.Errorf("Error: scheduler health report is stale (last update %s)", report.Time.Format(time.RFC3339))
	}
	warnSelfUpdateFailed(report.SelfUpdate)
	if *jsonFlag {
		if err := core.PrintJSONOutput(report); err != nil { // a core.SchedulerHealthJSON (alias; a conversion trips unconvert)
			return err
		}
	} else {
		printReport(report)
	}
	if !report.Healthy {
		return errors.New("Error: scheduler reports unhealthy")
	}
	return nil
}

// printReport prints the report as a table of checks, then the last self-update check, the compose error and
// recent restarts.
func printReport(r health.Report) {
	core.Infof("Health report of %s\n", r.Time.Format(time.RFC3339))
	rows := [][]string{{"INSTANCE", "STATE", "CHECK", "RESULT", "DETAIL"}}
	for _, name := range slices.Sorted(maps.Keys(r.Instances)) {
		inst := r.Instances[name]
		for _, check := range health.InstanceChecks {
			rows = append(rows, []string{name, inst.State, check, inst.Checks[check], inst.Details[check]})
		}
	}
	for _, name := range slices.Sorted(maps.Keys(r.Schedules)) {
		rows = append(rows, []string{"-", "-", name, r.Schedules[name], r.ScheduleDetails[name]})
	}
	rows = append(rows, []string{"-", "-", "log_capture", r.LogCapture, r.LogCaptureDetail})
	core.PrintTable(rows)
	if u := r.SelfUpdate; u != nil {
		core.Infof("Last self-update check at %s: %s (%s)\n", u.Time.Format(time.RFC3339), u.Result, u.Image)
	}
	if r.Error != "" {
		core.Infof("Compose error: %s\n", r.Error)
	}
	for _, rec := range r.Restarts {
		failed := ""
		if rec.Error != "" {
			failed = ", failed: " + rec.Error
		}
		core.Infof("Restarted %s at %s (%s%s)\n", rec.Instance, rec.Time.Format(time.RFC3339), rec.Reason, failed)
	}
}

func warnSelfUpdateFailed(u *health.SelfUpdate) {
	if u != nil && u.Result == health.CheckFail {
		core.Warnf("Warning: the scheduler's last self-update check failed: %s\n", u.Detail)
	}
}

var (
	legacyImageRE = regexp.MustCompile(`^` + regexp.QuoteMeta(schedule.LegacyImageRepo) + `:[0-9a-f]{12}$`)
	// releaseImageRE matches the X, X.Y and X.Y.Z tags of a release and captures the major.
	releaseImageRE = regexp.MustCompile(`^` + regexp.QuoteMeta(schedule.ImageRepo) + `:(0|[1-9][0-9]*)(?:\.(?:0|[1-9][0-9]*)){0,2}$`)
)

// warnImageMismatch warns when the compose file's scheduler runs a locally built image or another major than this
// ark-cli, or a published image with self-update off. Silent when the project does not load: the check is about
// health, the image is a hint. Silent too for any other image (such as the dev compose's ark-scheduler:dev): enable
// scheduler would replace the user's choice.
func warnImageMismatch(d *core.AppDeps, composeFile string) {
	project, err := d.ComposeService.LoadProject(d.Context(), composeFile)
	if err != nil || !project.HasScheduler() {
		return
	}
	service := project.Project.Services[ark.SchedulerService]
	image := service.Image
	if legacyImageRE.MatchString(image) {
		core.Warnf("Warning: the scheduler runs %s, which is no longer updated; run 'ark-cli enable scheduler' to switch it to the published image\n", image)
		return
	}
	release := releaseImageRE.FindStringSubmatch(image)
	if release == nil {
		return
	}
	if runtime.ServiceEnvValue(service, "ARK_SCHEDULER_AUTO_UPDATE") == "false" {
		core.Warnf("Warning: the scheduler's self-update is off; run 'ark-cli enable scheduler --auto-update=true' to turn it on\n")
	}
	version, err := ark.ParseVersion(d.Version)
	if err != nil {
		return
	}
	if own := strconv.Itoa(version.Major); release[1] != own {
		core.Warnf("Warning: the scheduler runs ark-cli major %s (%s), but this ark-cli is major %s; 'ark-cli enable scheduler' switches it to %s\n",
			release[1], image, own, schedule.ImageRef(version))
	}
}
