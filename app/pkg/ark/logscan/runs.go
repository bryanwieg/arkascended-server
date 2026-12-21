package logscan

import "time"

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

type RunParser struct{}

func NewRunParser() *RunParser                              { return &RunParser{} }
func (p *RunParser) Feed(line Line)                         {}
func (p *RunParser) Runs(running map[string]struct{}) []Run { return nil }
