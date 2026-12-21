package compose

import (
	"cmp"
	"errors"
	"strconv"
	"time"

	"ark-cli/internal/core"
	"pkg/ark/logscan"
)

type runReportRequest struct {
	composeFile, instance string
	since, until          time.Time
	json                  bool
}

// RunListRuns reports runs reconstructed from the saved and live logs.
func RunListRuns(d *core.AppDeps, args []string) error {
	req, err := parseRunReportRequest(args)
	if err != nil {
		return err
	}
	composeFile, _, services, err := ResolveDockerComposeServiceTargets(d, req.composeFile, req.instance,
		"Error: compose config has no services to list runs for.")
	if err != nil {
		return err
	}
	ctx := d.Context()
	running, err := d.ComposeService.RunningServices(ctx, composeFile)
	if err != nil {
		return err
	}
	reader := logscan.Reader{Engine: d.Engine, Compose: d.ComposeService, ComposeFile: composeFile}
	parser := logscan.NewRunParser()
	if err := reader.Scan(ctx, services, time.Time{}, time.Time{}, parser); err != nil {
		return err
	}
	return req.printRuns(parser.Runs(running), time.Now())
}

func parseRunReportRequest(args []string) (runReportRequest, error) {
	fs := core.NewCommandFlagSet("list runs", []string{"list runs --instance <instance|all> [options]"},
		"List server runs from retained logs.")
	var req runReportRequest
	fs.StringVar(&req.composeFile, "compose-file", "", "Path to docker-compose.yaml (default: ./docker-compose.yaml or COMPOSE_FILE).")
	fs.StringVar(&req.instance, "instance", "", "Target instance name or 'all'.")
	fs.BoolVar(&req.json, "json", false, "Print JSON.")
	since := fs.String("since", "", "Window start as an RFC3339 time, UTC date, or duration ago.")
	until := fs.String("until", "", "Window end as an RFC3339 time, UTC date, or duration ago.")
	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return runReportRequest{}, err
	}
	if req.instance == "" {
		return runReportRequest{}, errors.New("Error: --instance is required.")
	}
	now := time.Now()
	var err error
	if req.since, err = ParseLogTime("since", *since, now); err != nil {
		return runReportRequest{}, err
	}
	req.until, err = ParseLogTime("until", *until, now)
	return req, err
}

func (req runReportRequest) printRuns(runs []logscan.Run, now time.Time) error {
	rows := make([]core.RunJSON, 0, len(runs))
	for _, run := range runs {
		end := cmp.Or(run.End, now)
		if (!req.since.IsZero() && end.Before(req.since)) ||
			(!req.until.IsZero() && run.Start.After(req.until)) ||
			(!req.since.IsZero() && !req.until.IsZero() && req.since.After(req.until)) {
			continue
		}
		rows = append(rows, runReportRow(run, end))
	}
	if req.json {
		return core.PrintJSONOutput(rows)
	}
	for _, row := range rows {
		printRunRow(row)
	}
	return nil
}

func runReportRow(run logscan.Run, effectiveEnd time.Time) core.RunJSON {
	row := core.RunJSON{Instance: run.Service, EndKind: string(run.EndKind), End: reportTime(run.End)}
	if run.StopReason != "" {
		row.StopReason = &run.StopReason
	}
	if run.StartKnown {
		row.Start = reportTime(run.Start)
		row.StartedAfterSeconds = reportSeconds(run.Start, run.StartedAt)
		row.ReadyAfterSeconds = reportSeconds(run.Start, run.ReadyAt)
		row.UptimeSeconds = reportSeconds(run.Start, effectiveEnd)
	}
	return row
}

func reportTime(at time.Time) *string {
	if at.IsZero() {
		return nil
	}
	formatted := at.UTC().Format(time.RFC3339)
	return &formatted
}

func reportSeconds(start, end time.Time) *int64 {
	if end.IsZero() {
		return nil
	}
	seconds := int64(end.Sub(start) / time.Second)
	return &seconds
}

func printRunRow(row core.RunJSON) {
	unknownReason := "unknown"
	if row.EndKind == string(logscan.EndRunning) {
		unknownReason = "-"
	}
	core.Infof("%s  %s  %s  %s  %s  %s  %s  %s\n", row.Instance, reportText(row.Start, "unknown"),
		reportDurationText(row.StartedAfterSeconds), reportDurationText(row.ReadyAfterSeconds),
		reportText(row.End, "-"), row.EndKind, reportText(row.StopReason, unknownReason), reportDurationText(row.UptimeSeconds))
}

func reportText(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
}

func reportDurationText(seconds *int64) string {
	if seconds == nil {
		return "-"
	}
	return strconv.FormatInt(*seconds, 10) + "s"
}
