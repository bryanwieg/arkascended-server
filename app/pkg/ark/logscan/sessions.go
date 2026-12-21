package logscan

import "time"

type Session struct {
	Service, PlayerID, Name string
	Join, Leave             time.Time
	ClosedByRunEnd          bool
}

type SessionParser struct{}

func NewSessionParser() *SessionParser                 { return &SessionParser{} }
func (p *SessionParser) Feed(line Line)                {}
func (p *SessionParser) Sessions(runs []Run) []Session { return nil }
