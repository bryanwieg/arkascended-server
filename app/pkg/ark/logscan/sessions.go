package logscan

import (
	"cmp"
	"regexp"
	"slices"
	"time"
)

type Session struct {
	Service, PlayerID, Name string
	Join, Leave             time.Time
	ClosedByRunEnd          bool
}

type SessionParser struct {
	events []sessionEvent
}

type sessionEvent struct {
	service, id, name string
	at                time.Time
	join              bool
}

type sessionKey struct {
	service, id string
	run         *Run
}

// The greedy name keeps any embedded tags ahead of the final player tag.
var sessionLinePattern = regexp.MustCompile(`^\x{FEFF}?\[\d{4}\.\d{2}\.\d{2}-\d{2}\.\d{2}\.\d{2}:\d{3}\]\[ *\d+\]\d{4}\.\d{2}\.\d{2}_\d{2}\.\d{2}\.\d{2}: (.*) \[UniqueNetId:([[:xdigit:]]+) Platform:\w+\] (joined|left) this ARK!$`)

func NewSessionParser() *SessionParser { return &SessionParser{} }

func (p *SessionParser) Feed(line Line) {
	if line.Stream != "stdout" {
		return
	}
	match := sessionLinePattern.FindStringSubmatch(line.Text)
	if match != nil {
		p.events = append(p.events, sessionEvent{
			service: line.Service, id: match[2], name: match[1], at: line.Time, join: match[3] == "joined",
		})
	}
}

// Replay events once run boundaries are known so a leave cannot close a session from another run.
func (p *SessionParser) Sessions(runs []Run) []Session {
	var sessions []Session
	open := make(map[sessionKey]int)
	names := make(map[string]string)
	for _, event := range p.events {
		key := sessionKey{service: event.service, id: event.id, run: sessionRun(runs, event)}
		index, exists := open[key]
		if !exists && !event.join {
			continue
		}
		if exists {
			sessions[index].Leave = event.at
		}
		names[event.id] = event.name
		if event.join {
			open[key] = len(sessions)
			sessions = append(sessions, Session{Service: event.service, PlayerID: event.id, Join: event.at})
		} else {
			delete(open, key)
		}
	}
	for key, index := range open {
		if key.run != nil && !key.run.End.IsZero() {
			sessions[index].Leave = key.run.End
			sessions[index].ClosedByRunEnd = true
		}
	}
	for i := range sessions {
		sessions[i].Name = names[sessions[i].PlayerID]
	}
	slices.SortStableFunc(sessions, func(a, b Session) int {
		return cmp.Or(a.Join.Compare(b.Join), cmp.Compare(a.Service, b.Service), cmp.Compare(a.PlayerID, b.PlayerID))
	})
	return sessions
}

func sessionRun(runs []Run, event sessionEvent) *Run {
	var latest *Run
	for i := range runs {
		run := &runs[i]
		if run.Service == event.service && !run.Start.After(event.at) &&
			(latest == nil || !run.Start.Before(latest.Start)) {
			latest = run
		}
	}
	return latest
}
