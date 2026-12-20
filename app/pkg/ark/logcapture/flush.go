package logcapture

import (
	"pkg/ark"
)

// flushingCompose saves the logs of the in-scope containers an Up, Down,
// Remove or Create is about to recreate or remove, then delegates to the
// wrapped service.
type flushingCompose struct {
	ark.ComposeService
	engine ark.ContainerEngine
	logf   func(format string, args ...any)
}

// NewFlushingCompose wraps inner so that its recreate and remove actions save
// the affected containers' logs first; a failed save is only reported to logf.
func NewFlushingCompose(inner ark.ComposeService, engine ark.ContainerEngine, logf func(format string, args ...any)) ark.ComposeService {
	return &flushingCompose{ComposeService: inner, engine: engine, logf: logf}
}
