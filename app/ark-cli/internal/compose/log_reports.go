package compose

import (
	"cmp"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"

	"ark-cli/internal/core"
	"pkg/ark/logscan"
)

type logReportRequest struct {
	composeFile, instance, player string
	since, until                  time.Time
	json                          bool
}

// RunListRuns reports runs reconstructed from the saved and live logs.
func RunListRuns(d *core.AppDeps, args []string) error {
	req, err := parseLogReportRequest(args, "runs", "List server runs from retained logs.")
	if err != nil {
		return err
	}
	runs, err := req.scanRuns(d, "runs")
	if err != nil {
		return err
	}
	return req.printRuns(runs, time.Now())
}

// RunListLogins reports player sessions reconstructed from the saved and live logs.
func RunListLogins(d *core.AppDeps, args []string) error {
	req, err := parseLogReportRequest(args, "logins", "List player sessions from retained logs.")
	if err != nil {
		return err
	}
	parser := logscan.NewSessionParser()
	runs, err := req.scanRuns(d, "logins", parser)
	if err != nil {
		return err
	}
	return req.printLogins(parser.Sessions(runs), time.Now())
}

func (req logReportRequest) scanRuns(d *core.AppDeps, object string, additional ...logscan.Parser) ([]logscan.Run, error) {
	composeFile, _, services, err := ResolveDockerComposeServiceTargets(d, req.composeFile, req.instance,
		"Error: compose config has no services to list "+object+" for.")
	if err != nil {
		return nil, err
	}
	ctx := d.Context()
	running, err := d.ComposeService.RunningServices(ctx, composeFile)
	if err != nil {
		return nil, err
	}
	reader := logscan.Reader{Engine: d.Engine, Compose: d.ComposeService, ComposeFile: composeFile}
	parser := logscan.NewRunParser()
	parsers := append([]logscan.Parser{parser}, additional...)
	if err := reader.Scan(ctx, services, time.Time{}, time.Time{}, parsers...); err != nil {
		return nil, err
	}
	return parser.Runs(running), nil
}

func parseLogReportRequest(args []string, object, summary string) (logReportRequest, error) {
	command := "list " + object
	fs := core.NewCommandFlagSet(command, []string{command + " --instance <instance|all> [options]"}, summary)
	var req logReportRequest
	fs.StringVar(&req.composeFile, "compose-file", "", "Path to docker-compose.yaml (default: ./docker-compose.yaml or COMPOSE_FILE).")
	fs.StringVar(&req.instance, "instance", "", "Target instance name or 'all'.")
	fs.BoolVar(&req.json, "json", false, "Print JSON.")
	if object == "logins" {
		fs.StringVar(&req.player, "player", "", "Match a player by UniqueNetId or latest name (case-insensitive).")
	}
	since := fs.String("since", "", "Window start as an RFC3339 time, UTC date, or duration ago.")
	until := fs.String("until", "", "Window end as an RFC3339 time, UTC date, or duration ago.")
	if err := core.ParseNoPositionalArgs(fs, args); err != nil {
		return logReportRequest{}, err
	}
	if req.instance == "" {
		return logReportRequest{}, errors.New("Error: --instance is required.")
	}
	now := time.Now()
	var err error
	if req.since, err = ParseLogTime("since", *since, now); err != nil {
		return logReportRequest{}, err
	}
	req.until, err = ParseLogTime("until", *until, now)
	return req, err
}

func (req logReportRequest) overlaps(start, end time.Time) bool {
	return (req.since.IsZero() || !end.Before(req.since)) &&
		(req.until.IsZero() || !start.After(req.until)) &&
		(req.since.IsZero() || req.until.IsZero() || !req.since.After(req.until))
}

func (req logReportRequest) printRuns(runs []logscan.Run, now time.Time) error {
	rows := make([]core.RunJSON, 0, len(runs))
	for _, run := range runs {
		end := cmp.Or(run.End, now)
		if req.overlaps(run.Start, end) {
			rows = append(rows, runReportRow(run, end))
		}
	}
	if req.json {
		return core.PrintJSONOutput(rows)
	}
	for _, row := range rows {
		printRunRow(row)
	}
	return nil
}

func (req logReportRequest) printLogins(sessions []logscan.Session, now time.Time) error {
	rows := make([]core.LoginJSON, 0, len(sessions))
	for _, session := range sessions {
		end := cmp.Or(session.Leave, now)
		if !req.overlaps(session.Join, end) || (req.player != "" &&
			!strings.EqualFold(req.player, session.PlayerID) && !strings.EqualFold(req.player, session.Name)) {
			continue
		}
		rows = append(rows, core.LoginJSON{
			Instance: session.Service, PlayerID: session.PlayerID, Name: session.Name,
			Join: session.Join.UTC().Format(time.RFC3339), Leave: reportTime(session.Leave),
			DurationSeconds: *reportSeconds(session.Join, end), ClosedByRunEnd: session.ClosedByRunEnd,
		})
	}
	if req.json {
		return core.PrintJSONOutput(rows)
	}
	table := [][]string{{"INSTANCE", "NAME", "PLAYER_ID", "JOIN", "LEAVE", "DURATION", "END"}}
	for _, row := range rows {
		table = append(table, loginTableRow(row))
	}
	core.PrintTable(table)
	return nil
}

func loginTableRow(row core.LoginJSON) []string {
	name := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return '\uFFFD'
		}
		return r
	}, row.Name)
	end := "left"
	switch {
	case row.Leave == nil:
		end = "online"
	case row.ClosedByRunEnd:
		end = "server stopped"
	}
	return []string{row.Instance, name, row.PlayerID, row.Join, reportText(row.Leave, "-"),
		reportDurationText(&row.DurationSeconds), end}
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
