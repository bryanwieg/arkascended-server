// Package logscan provides access to ARK instance logs.
package logscan

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"pkg/ark"
	"pkg/ark/update"
)

// LogsDir returns the project's saved-log directory.
func LogsDir(composeFile string) string {
	return filepath.Join(filepath.Dir(update.StateDir(composeFile)), "logs")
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

// Lines delivers merged history to fn, then follows each live stream if requested.
func (r *Reader) Lines(ctx context.Context, services []string, opts ReadOptions, fn func(Line) error) error {
	for _, service := range services {
		if service == "" || service == "." || service == ".." || strings.ContainsAny(service, `/\`) {
			return fmt.Errorf("invalid log service name %q: empty, a path separator, . or ..", service)
		}
	}
	if len(services) == 0 {
		return nil
	}
	lines, sources, err := r.readHistory(ctx, services, opts)
	if err == nil {
		err = opts.deliverHistory(ctx, lines, fn)
	}
	if err == nil && opts.Follow {
		err = r.follow(ctx, sources, func(line Line) error {
			if opts.matches(line) {
				return fn(line)
			}
			return nil
		})
	}
	if opts.Follow && ctx.Err() != nil && errors.Is(err, ctx.Err()) {
		return nil
	}
	return err
}

func (opts ReadOptions) deliverHistory(ctx context.Context, lines []Line, fn func(Line) error) error {
	slices.SortStableFunc(lines, func(a, b Line) int { return a.Time.Compare(b.Time) })
	if opts.Tail > 0 && len(lines) > opts.Tail {
		lines = lines[len(lines)-opts.Tail:]
	}
	for _, line := range lines {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := fn(line); err != nil {
			return err
		}
	}
	return nil
}

func (opts ReadOptions) matches(line Line) bool {
	return (opts.Since.IsZero() || !line.Time.Before(opts.Since)) &&
		(opts.Until.IsZero() || !line.Time.After(opts.Until)) &&
		(opts.Grep == nil || opts.Grep.MatchString(line.Text))
}

type serviceLog struct {
	name, container string
	cursor          logCursor
}

type logCursor struct {
	time *time.Time
	// The saved/live boundary excludes all ties. A live resume skips only
	// the ties already seen in the history stream.
	replayed int
}

func (c *logCursor) skip(at time.Time) bool {
	if c.time == nil || at.After(*c.time) {
		return false
	}
	if at.Before(*c.time) || c.replayed < 0 {
		return true
	}
	if c.replayed > 0 {
		c.replayed--
		return true
	}
	return false
}

func (r *Reader) readHistory(ctx context.Context, services []string, opts ReadOptions) ([]Line, []serviceLog, error) {
	containers, err := r.Compose.ServiceContainers(ctx, r.ComposeFile)
	if err != nil {
		return nil, nil, err
	}
	root, err := os.OpenRoot(LogsDir(r.ComposeFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, nil, err
	}
	if root != nil {
		defer root.Close()
	}
	var lines []Line
	collect := func(line Line) error {
		if opts.matches(line) {
			lines = append(lines, line)
		}
		return nil
	}
	sources := make([]serviceLog, 0, len(services))
	for _, name := range services {
		source := serviceLog{name: name, container: containers[name].ID}
		if err := source.readSaved(ctx, root, collect); err != nil {
			return nil, nil, err
		}
		if err := r.readLive(ctx, source, false, source.recordLive(collect)); err != nil {
			return nil, nil, err
		}
		sources = append(sources, source)
	}
	return lines, sources, nil
}

func (s *serviceLog) readSaved(ctx context.Context, root *os.Root, collect func(Line) error) error {
	if root == nil {
		return nil
	}
	entries, err := fs.ReadDir(root.FS(), s.name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	record := func(line Line) error {
		if s.cursor.time == nil || line.Time.After(*s.cursor.time) {
			s.cursor = logCursor{time: &line.Time, replayed: -1}
		}
		return collect(line)
	}
	for _, entry := range entries {
		date, prefixed := strings.CutPrefix(entry.Name(), s.name+"-")
		if _, err := time.Parse(time.DateOnly+".log", date); !prefixed || !entry.Type().IsRegular() || err != nil {
			continue
		}
		file, err := root.Open(filepath.Join(s.name, entry.Name()))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		err = readLogLines(ctx, file, s.name, record)
		_ = file.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *serviceLog) recordLive(collect func(Line) error) func(Line) error {
	return func(line Line) error {
		if s.cursor.time == nil || line.Time.After(*s.cursor.time) {
			s.cursor = logCursor{time: &line.Time, replayed: 1}
		} else if line.Time.Equal(*s.cursor.time) {
			s.cursor.replayed++
		}
		return collect(line)
	}
}

func (r *Reader) readLive(ctx context.Context, source serviceLog, follow bool, fn func(Line) error) error {
	if source.container == "" {
		return nil
	}
	opts := ark.LogOptions{Since: source.cursor.time, Follow: follow, SplitLines: true}
	stream, err := r.Engine.ContainerLogs(ctx, source.container, opts)
	if errors.Is(err, ark.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = stream.Close() })
	defer func() {
		if stop() {
			_ = stream.Close()
		}
	}()
	return readLogLines(ctx, stream, source.name, func(line Line) error {
		if source.cursor.skip(line.Time) {
			return nil
		}
		return fn(line)
	})
}

type followEvent struct {
	line Line
	err  error
}

func (r *Reader) follow(ctx context.Context, sources []serviceLog, fn func(Line) error) error {
	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer func() {
		cancel()
		workers.Wait()
	}()
	events := make(chan followEvent)
	for _, source := range sources {
		workers.Go(func() { r.followSource(ctx, source, events) })
	}
	go func() {
		workers.Wait()
		close(events)
	}()
	for event := range events {
		if err := ctx.Err(); err != nil {
			return err
		}
		if event.err != nil {
			return event.err
		}
		if err := fn(event.line); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (r *Reader) followSource(ctx context.Context, source serviceLog, events chan<- followEvent) {
	send := func(event followEvent) error {
		select {
		case events <- event:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	err := r.readLive(ctx, source, true, func(line Line) error { return send(followEvent{line: line}) })
	if err != nil {
		_ = send(followEvent{err: err})
	}
}

func readLogLines(ctx context.Context, stream io.Reader, service string, fn func(Line) error) error {
	reader := bufio.NewReader(stream)
	for ctx.Err() == nil {
		raw, err := reader.ReadString('\n')
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if line, ok := parseLogLine(service, strings.TrimSuffix(raw, "\n")); ok {
			if err := fn(line); err != nil {
				return err
			}
		}
	}
	return ctx.Err()
}

func parseLogLine(service, raw string) (Line, bool) {
	stamp, rest, _ := strings.Cut(raw, " ")
	stream, message, tagged := strings.Cut(rest, " ")
	at, err := time.Parse(time.RFC3339Nano, stamp)
	ok := tagged && err == nil && (stream == "stdout" || stream == "stderr")
	return Line{Service: service, Time: at.UTC(), Stream: stream, Text: message}, ok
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
