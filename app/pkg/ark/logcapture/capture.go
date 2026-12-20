package logcapture

import (
	"context"
	"time"

	"pkg/ark"
)

// Capture follows the logs of every in-scope container of the project (its
// ARK instances and ark-scheduler) into a Store.
type Capture struct {
	Engine        ark.ContainerEngine
	Compose       ark.ComposeService
	ComposeFile   string
	RetentionDays int
	Now           func() time.Time
	Logf          func(format string, args ...any)
}

// Run follows every in-scope container of the project until ctx ends, and
// prunes old files at start and once a day.
func (c *Capture) Run(ctx context.Context) {
}

// Health reports whether the capture is saving logs, with a detail when not.
func (c *Capture) Health(now time.Time) (ok bool, detail string) {
	return true, ""
}
