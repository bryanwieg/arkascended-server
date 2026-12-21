package logscan

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

type EndKind string

const (
	EndClean      EndKind = "clean"
	EndFailed     EndKind = "failed"
	EndOOM        EndKind = "oom"
	EndCrash      EndKind = "crash"
	EndUnexpected EndKind = "unexpected"
	EndRunning    EndKind = "running"
)

type Run struct {
	Service                 string
	Start                   time.Time
	StartKnown              bool
	StartedAt, ReadyAt, End time.Time
	EndKind                 EndKind
	StopReason              string
}

type RunParser struct {
	active   map[string]*activeRun
	finished []Run
}

type activeRun struct {
	Run
	lastLine time.Time
}

func NewRunParser() *RunParser { return &RunParser{} }

func (p *RunParser) Feed(line Line) {
	const startPrefix = "[entrypoint] default server startup workflow selected."
	starts := line.Stream == "stdout" && strings.HasPrefix(line.Text, startPrefix)
	current := p.active[line.Service]
	if starts && current != nil {
		p.finished = append(p.finished, current.finish(false))
	}
	if starts || current == nil {
		current = &activeRun{Run: Run{Service: line.Service, Start: line.Time, StartKnown: starts}}
		if p.active == nil {
			p.active = make(map[string]*activeRun)
		}
		p.active[line.Service] = current
	}
	current.record(line)
}

func (r *activeRun) record(line Line) {
	const startedMarker = "has successfully started!"
	const readyMarker = "Server has completed startup and is now advertising for join."
	r.lastLine = line.Time
	if r.StartedAt.IsZero() && strings.Contains(line.Text, startedMarker) {
		r.StartedAt = line.Time
	}
	if r.ReadyAt.IsZero() && strings.Contains(line.Text, readyMarker) {
		r.ReadyAt = line.Time
	}
	if reason, ok := strings.CutPrefix(line.Text, "[stop] Stop reason: "); ok && line.Stream == "stdout" {
		r.StopReason = reason
	}
	if kind := classifyRunEnd(line.Text); kind != "" {
		r.End = line.Time
		if endPriority[kind] > endPriority[r.EndKind] {
			r.EndKind = kind
		}
	}
}

var endPriority = map[EndKind]int{EndClean: 1, EndFailed: 2, EndCrash: 3, EndOOM: 4}

func classifyRunEnd(text string) EndKind {
	switch {
	case strings.HasPrefix(text, "[server-oom] Error: the kernel OOM killer killed"):
		return EndOOM
	case strings.HasPrefix(text, "[server] Crash log detected at"):
		return EndCrash
	case strings.HasPrefix(text, "[stop] Error: Safe stop failed"),
		strings.HasPrefix(text, "[server] Error:"),
		strings.HasPrefix(text, "[server] Warning: server exited with code"):
		return EndFailed
	case strings.HasPrefix(text, "[server] Server exited cleanly ("):
		return EndClean
	default:
		return ""
	}
}

func (r *activeRun) finish(running bool) Run {
	run := r.Run
	if run.EndKind != "" {
		return run
	}
	if running {
		run.EndKind = EndRunning
	} else {
		run.EndKind, run.End = EndUnexpected, r.lastLine
	}
	return run
}

func (p *RunParser) Runs(running map[string]struct{}) []Run {
	runs := slices.Clone(p.finished)
	for service, current := range p.active {
		_, isRunning := running[service]
		runs = append(runs, current.finish(isRunning))
	}
	slices.SortStableFunc(runs, func(a, b Run) int {
		if byStart := a.Start.Compare(b.Start); byStart != 0 {
			return byStart
		}
		return cmp.Compare(a.Service, b.Service)
	})
	return runs
}
