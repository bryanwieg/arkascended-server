// Package logcapture saves the logs of the compose project's containers to
// daily files next to the compose file, so they survive a recreate or remove.
package logcapture

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"pkg/ark"
	"pkg/ark/filelock"
	"pkg/ark/update"
)

const (
	dateLayout = "2006-01-02"
	// lockWait bounds how long a write waits for another writer's batch.
	lockWait  = 10 * time.Second
	lockRetry = 50 * time.Millisecond
)

// Store writes saved log files and the log capture state. One Store is safe
// for concurrent use by several followers.
type Store struct {
	logsDir   string
	stateFile string
	lockFile  string

	mu        sync.Mutex
	lastSaved time.Time
	writeErr  error
}

// savedState is one container's entry in the state file.
type savedState struct {
	Service string    `json:"service"`
	Last    time.Time `json:"last"`
}

// logLine is one valid SplitLines line and its timestamp.
type logLine struct {
	at   time.Time
	text string
}

// NewStore returns a Store for the project of composeFile: logs under
// <compose dir>/logs, state and lock under update.StateDir(composeFile).
func NewStore(composeFile string) *Store {
	stateDir := update.StateDir(composeFile)
	return &Store{
		logsDir:   filepath.Join(filepath.Dir(stateDir), "logs"),
		stateFile: filepath.Join(stateDir, "state", "log-capture.json"),
		lockFile:  filepath.Join(stateDir, "locks", "log-capture.lock"),
	}
}

// Last returns the saved timestamp of the container's last line; ok is false
// when none is saved.
func (s *Store) Last(containerID string) (last time.Time, ok bool, err error) {
	state, err := s.load()
	if err != nil {
		return time.Time{}, false, err
	}
	entry, ok := state[containerID]
	return entry.Last, ok, nil
}

// Append saves SplitLines lines, oldest first, of the container: it drops
// those at or before the saved timestamp, appends the rest to the service's
// daily files and saves the state, all under the lock.
func (s *Store) Append(containerID, service string, lines []string) error {
	if err := checkNames(containerID, service); err != nil {
		return err
	}
	return s.appendChecked(containerID, service, lines)
}

// Flush reads the container's SplitLines log since its saved timestamp,
// without following, and Appends it.
func (s *Store) Flush(ctx context.Context, engine ark.ContainerEngine, containerID, service string) error {
	if err := checkNames(containerID, service); err != nil {
		return err
	}
	last, ok, err := s.Last(containerID)
	if err != nil {
		return err
	}
	opts := ark.LogOptions{SplitLines: true}
	if ok {
		opts.Since = &last
	}
	logs, err := engine.ContainerLogs(ctx, containerID, opts)
	if err != nil {
		return fmt.Errorf("read logs of container %s: %w", containerID, err)
	}
	defer logs.Close()
	data, err := io.ReadAll(logs)
	if err != nil {
		return fmt.Errorf("read logs of container %s: %w", containerID, err)
	}
	text := strings.TrimSuffix(string(data), "\n")
	if text == "" {
		return nil
	}
	return s.appendChecked(containerID, service, strings.Split(text, "\n"))
}

// Prune deletes <service>-YYYY-MM-DD.log files under the logs directory dated
// more than retentionDays days before now's UTC date.
func (s *Store) Prune(now time.Time, retentionDays int) error {
	y, m, d := now.UTC().Date()
	cutoff := time.Date(y, m, d-retentionDays, 0, 0, 0, 0, time.UTC)
	return s.withLock(func() error { return s.pruneLocked(cutoff) })
}

// Status returns the time of this Store's last successful write, and the
// error of its latest write if that failed.
func (s *Store) Status() (lastSaved time.Time, writeErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastSaved, s.writeErr
}

// appendChecked is Append after its names are checked; invalid lines are
// skipped and counted in the returned error.
func (s *Store) appendChecked(containerID, service string, lines []string) error {
	valid := make([]logLine, 0, len(lines))
	for _, line := range lines {
		if parsed, ok := parseLine(line); ok {
			valid = append(valid, parsed)
		}
	}
	if len(valid) > 0 {
		err := s.withLock(func() error { return s.appendLocked(containerID, service, valid) })
		if err := s.record(err); err != nil {
			return err
		}
	}
	if skipped := len(lines) - len(valid); skipped > 0 {
		return fmt.Errorf("skipped %d log lines of container %s without a timestamp and stream", skipped, containerID)
	}
	return nil
}

func (s *Store) appendLocked(containerID, service string, lines []logLine) error {
	state, err := s.load()
	if err != nil {
		return err
	}
	prev, seen := state[containerID]
	fresh := slices.DeleteFunc(slices.Clone(lines), func(l logLine) bool { return seen && !l.at.After(prev.Last) })
	if len(fresh) == 0 {
		return nil
	}
	slices.SortStableFunc(fresh, func(a, b logLine) int { return a.at.Compare(b.at) })
	newest, writeErr := s.writeDaily(service, fresh)
	if newest.IsZero() {
		return writeErr
	}
	next := map[string]savedState{}
	maps.Copy(next, state)
	next[containerID] = savedState{Service: service, Last: newest}
	return errors.Join(writeErr, s.save(next))
}

// writeDaily appends lines, sorted by time, to the service's daily files and
// returns the timestamp of the newest line written before any failure.
func (s *Store) writeDaily(service string, lines []logLine) (time.Time, error) {
	dir := filepath.Join(s.logsDir, service)
	if err := os.MkdirAll(dir, 0o775); err != nil {
		return time.Time{}, err
	}
	var newest time.Time
	for start := 0; start < len(lines); {
		day := lines[start].at.Format(dateLayout)
		end := start + 1
		for end < len(lines) && lines[end].at.Format(dateLayout) == day {
			end++
		}
		if err := appendFile(filepath.Join(dir, service+"-"+day+".log"), lines[start:end]); err != nil {
			return newest, err
		}
		newest = lines[end-1].at
		start = end
	}
	return newest, nil
}

func appendFile(path string, lines []logLine) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o664)
	if err != nil {
		return err
	}
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l.text)
		b.WriteByte('\n')
	}
	_, err = f.WriteString(b.String())
	return errors.Join(err, f.Close())
}

func (s *Store) pruneLocked(cutoff time.Time) error {
	paths, err := filepath.Glob(filepath.Join(s.logsDir, "*", "*.log"))
	if err != nil {
		return err
	}
	var errs []error
	for _, path := range paths {
		if day, ok := fileDay(path); ok && day.Before(cutoff) {
			errs = append(errs, os.Remove(path))
		}
	}
	return errors.Join(errs...)
}

// fileDay returns the date of a <service>-YYYY-MM-DD.log file in the
// service's directory; ok is false for any other name.
func fileDay(path string) (time.Time, bool) {
	service := filepath.Base(filepath.Dir(path))
	rest, prefixed := strings.CutPrefix(filepath.Base(path), service+"-")
	date, isLog := strings.CutSuffix(rest, ".log")
	day, err := time.Parse(dateLayout, date)
	return day, prefixed && isLog && err == nil
}

// withLock runs fn while holding the log capture lock, retrying it until
// lockWait passes.
func (s *Store) withLock(fn func() error) error {
	if err := s.createLockFile(); err != nil {
		return err
	}
	deadline := time.Now().Add(lockWait)
	for {
		release, held, err := filelock.TryLock(s.lockFile)
		if err != nil {
			return fmt.Errorf("log capture lock %s: %w", s.lockFile, err)
		}
		if !held {
			defer release()
			return fn()
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("log capture lock is held: %s", s.lockFile)
		}
		time.Sleep(lockRetry)
	}
}

// createLockFile creates the lock file group-writable, because filelock
// creates it 0o644 and the scheduler and host users must both lock it.
func (s *Store) createLockFile() error {
	if err := os.MkdirAll(filepath.Dir(s.lockFile), 0o775); err != nil {
		return err
	}
	f, err := os.OpenFile(s.lockFile, os.O_CREATE|os.O_RDONLY, 0o664)
	if err != nil {
		return err
	}
	return f.Close()
}

func (s *Store) load() (map[string]savedState, error) {
	data, err := os.ReadFile(s.stateFile)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]savedState{}, nil
	}
	if err != nil {
		return nil, err
	}
	var state map[string]savedState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("invalid log capture state %s: %w", s.stateFile, err)
	}
	return state, nil
}

// save replaces the state file atomically through a temporary file in its
// directory.
func (s *Store) save(state map[string]savedState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.stateFile)
	if err := os.MkdirAll(dir, 0o775); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".log-capture-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, werr := tmp.Write(append(data, '\n'))
	if err := errors.Join(werr, tmp.Chmod(0o664), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.stateFile)
}

// record keeps the outcome of a write for Status and returns err.
func (s *Store) record(err error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.writeErr = err
		return err
	}
	s.lastSaved, s.writeErr = time.Now(), nil
	return nil
}

// parseLine accepts `<RFC3339Nano> <stdout|stderr> <text>`.
func parseLine(line string) (logLine, bool) {
	text := strings.TrimSuffix(line, "\n")
	stamp, rest, spaced := strings.Cut(text, " ")
	stream, _, tagged := strings.Cut(rest, " ")
	at, err := time.Parse(time.RFC3339Nano, stamp)
	ok := spaced && tagged && err == nil && (stream == "stdout" || stream == "stderr")
	return logLine{at: at.UTC(), text: text}, ok
}

func checkNames(containerID, service string) error {
	for _, v := range []string{containerID, service} {
		if v == "" || v == "." || v == ".." || strings.ContainsAny(v, `/\`) {
			return fmt.Errorf("invalid log capture name %q: empty, a path separator, . or ..", v)
		}
	}
	return nil
}
