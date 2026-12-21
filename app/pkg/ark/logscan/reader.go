// Package logscan provides access to ARK instance logs.
package logscan

import (
	"context"
	"regexp"
	"time"

	"pkg/ark"
)

// LogsDir returns a placeholder for the project's saved-log directory.
func LogsDir(composeFile string) string {
	return "example-logs"
}

// Line is a single instance log entry.
type Line struct {
	Service string
	Time    time.Time // UTC.
	Stream  string    // stdout or stderr.
	Text    string    // Text after the timestamp and stream tag.
}

// Reader holds the dependencies for reading a project's logs.
type Reader struct {
	Engine      ark.ContainerEngine
	Compose     ark.ComposeService
	ComposeFile string
}

// ReadOptions controls which lines are delivered.
type ReadOptions struct {
	Since, Until time.Time      // Inclusive bounds. A zero value leaves that bound open.
	Grep         *regexp.Regexp // Matches Line.Text.
	Tail         int            // Zero keeps all matching lines.
	Follow       bool
}

// Lines currently delivers one placeholder line to fn.
func (r *Reader) Lines(ctx context.Context, services []string, opts ReadOptions, fn func(Line) error) error {
	return fn(Line{
		Service: "example-instance",
		Time:    time.Unix(0, 0).UTC(),
		Stream:  "stdout",
		Text:    "Example log line",
	})
}

// Parser receives each scanned line in time order.
type Parser interface {
	Feed(line Line)
}

// Scan feeds each line from a bounded, non-following read to every parser.
func (r *Reader) Scan(ctx context.Context, services []string, since, until time.Time, parsers ...Parser) error {
	return r.Lines(ctx, services, ReadOptions{Since: since, Until: until}, func(line Line) error {
		for _, parser := range parsers {
			parser.Feed(line)
		}
		return nil
	})
}
