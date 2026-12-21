package compose

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"ark-cli/internal/core"

	"pkg/ark"
	"pkg/ark/arktest"
)

const playerID = "0002aaaabbbbccccddddeeeeffff0001"

func sessionText(stamp, name, verb string) string {
	return "[2026.12.21-" + stamp + ":000][  1]2026.12.21_" + stamp + ": " + name +
		" [UniqueNetId:" + playerID + " Platform:None] " + verb + " this ARK!"
}

// runLogReport runs one list command against fixed per-service Docker logs and returns its stdout.
func runLogReport(t *testing.T, logs map[string]string, run func(*core.AppDeps, []string) error, args ...string) string {
	t.Helper()
	var names []string
	containers := map[string]ark.ServiceContainer{}
	for name := range logs {
		names = append(names, name)
		containers[name] = ark.ServiceContainer{ID: "id-" + name}
	}
	var out string
	var err error
	withPatchedAppDeps(t, func(d *core.AppDeps) {
		d.ComposeService = &arktest.MockCompose{
			LoadProjectFn: func(context.Context, string) (*ark.ComposeProject, error) {
				return fakeProject(emptyServices(names...)), nil
			},
			RunningServicesFn: func(context.Context, string) (map[string]struct{}, error) { return nil, nil },
			ServiceContainersFn: func(context.Context, string) (map[string]ark.ServiceContainer, error) {
				return containers, nil
			},
		}
		d.Engine = &arktest.MockEngine{ContainerLogsFn: func(_ context.Context, id string, _ ark.LogOptions) (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader(logs[strings.TrimPrefix(id, "id-")])), nil
		}}
	}, func() {
		out = captureStdout(t, func() { err = run(core.CurrentAppDeps(), args) })
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func decodeJSON[T any](t *testing.T, out string) []T {
	t.Helper()
	var rows []T
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	return rows
}

func TestListRunsReportsStartupTimesEndKindStopReasonAndUptime(t *testing.T) {
	out := runLogReport(t, map[string]string{"asa1": strings.Join([]string{
		"2026-12-21T00:52:00Z stdout [entrypoint] default server startup workflow selected.",
		"2026-12-21T00:53:45Z stdout [server] Server has successfully started!",
		"2026-12-21T00:55:00Z stdout Server has completed startup and is now advertising for join.",
		"2026-12-21T01:59:59Z stdout [stop] Stop reason: scheduled restart",
		"2026-12-21T02:00:00Z stdout [server] Server exited cleanly (code 0)",
		"2026-12-21T02:01:00Z stdout [entrypoint] default server startup workflow selected.",
		"2026-12-21T02:05:00Z stdout some last line",
		"2026-12-21T03:00:00Z stdout [entrypoint] default server startup workflow selected.",
		"",
	}, "\n")}, RunListRuns, "--instance", "asa1", "--json")
	rows := decodeJSON[core.RunJSON](t, out)
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want 3\n%s", len(rows), out)
	}
	first := rows[0]
	if *first.StartedAfterSeconds != 105 || *first.ReadyAfterSeconds != 180 || first.EndKind != "clean" ||
		*first.StopReason != "scheduled restart" || *first.UptimeSeconds != 4080 {
		t.Fatalf("run 1 = %+v", first)
	}
	if rows[1].EndKind != "unexpected" || *rows[1].End != "2026-12-21T02:05:00Z" || rows[1].StopReason != nil {
		t.Fatalf("run 2 = %+v", rows[1])
	}
}

func TestListLoginsClosesOnlyTheSessionOpenAtRunEnd(t *testing.T) {
	start := "2026-12-21T00:00:00Z stdout [entrypoint] default server startup workflow selected."
	logs := map[string]string{
		"asa1": start + "\n" +
			"2026-12-21T01:00:22Z stdout " + sessionText("01.00.22", "ExamplePlayer42", "joined") + "\n" +
			"2026-12-21T01:30:22Z stdout " + sessionText("01.30.22", "ExamplePlayer42", "left") + "\n",
		"asa2": start + "\n" +
			"2026-12-21T01:40:00Z stdout " + sessionText("01.40.00", "Example Player", "joined") + "\n" +
			"2026-12-21T02:00:00Z stdout [server] Server exited cleanly (code 0)\n",
	}
	type row struct {
		Instance, Name, Leave string
		Seconds               int64
		Closed                bool
	}
	read := func(args ...string) []row {
		out := runLogReport(t, logs, RunListLogins, append([]string{"--instance", "all", "--json"}, args...)...)
		got := decodeJSON[core.LoginJSON](t, out)
		var rows []row
		for _, l := range got {
			rows = append(rows, row{l.Instance, l.Name, *l.Leave, l.DurationSeconds, l.ClosedByRunEnd})
		}
		return rows
	}
	want := []row{
		{"asa1", "Example Player", "2026-12-21T01:30:22Z", 1800, false},
		{"asa2", "Example Player", "2026-12-21T02:00:00Z", 1200, true},
	}
	for _, args := range [][]string{nil, {"--player", playerID}, {"--player", "example player"}} {
		got := read(args...)
		if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
			t.Fatalf("args %v: sessions = %+v, want %+v", args, got, want)
		}
	}
	if got := read("--player", "someone else"); len(got) != 0 {
		t.Fatalf("other player: %+v", got)
	}
}

func TestListLoginsTextHasHeaderAndEndColumn(t *testing.T) {
	start := "2026-12-21T00:00:00Z stdout [entrypoint] default server startup workflow selected."
	logs := map[string]string{
		"asa1": start + "\n" +
			"2026-12-21T01:00:22Z stdout " + sessionText("01.00.22", "ExamplePlayer42", "joined") + "\n" +
			"2026-12-21T01:30:22Z stdout " + sessionText("01.30.22", "ExamplePlayer42", "left") + "\n",
		"asa2": start + "\n" +
			"2026-12-21T01:40:00Z stdout " + sessionText("01.40.00", "ExamplePlayer42", "joined") + "\n" +
			"2026-12-21T02:00:00Z stdout [server] Server exited cleanly (code 0)\n",
	}
	lines := strings.Split(strings.TrimSpace(runLogReport(t, logs, RunListLogins, "--instance", "all")), "\n")
	if len(lines) != 3 || strings.Join(strings.Fields(lines[0]), " ") != "INSTANCE NAME PLAYER_ID JOIN LEAVE DURATION END" {
		t.Fatalf("output:\n%s", strings.Join(lines, "\n"))
	}
	for i, want := range []string{"left", "server stopped"} {
		if !strings.HasSuffix(lines[i+1], "  "+want) {
			t.Errorf("row %d = %q, want END %q", i+1, lines[i+1], want)
		}
	}
	// A session still open in a running server has no leave time.
	if row := loginTableRow(core.LoginJSON{Instance: "asa1", Join: "2026-12-21T01:45:00Z"}); row[4] != "-" || row[6] != "online" {
		t.Errorf("open session row = %q, want leave - and END online", row)
	}
}
