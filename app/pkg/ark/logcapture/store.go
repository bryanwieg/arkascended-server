// Package logcapture saves the logs of the compose project's containers to
// daily files next to the compose file, so they survive a recreate or remove.
package logcapture

import (
	"context"
	"path/filepath"
	"time"

	"pkg/ark"
	"pkg/ark/update"
)

// Store writes saved log files and the log capture state. One Store is safe
// for concurrent use by several followers.
type Store struct {
	logsDir   string
	stateFile string
	lockFile  string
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
	return time.Time{}, false, nil
}

// Append saves SplitLines lines, oldest first, of the container: it drops
// those at or before the saved timestamp, appends the rest to the service's
// daily files and saves the state, all under the lock.
func (s *Store) Append(containerID, service string, lines []string) error {
	return nil
}

// Flush reads the container's SplitLines log since its saved timestamp,
// without following, and Appends it.
func (s *Store) Flush(ctx context.Context, engine ark.ContainerEngine, containerID, service string) error {
	return nil
}

// Prune deletes <service>-YYYY-MM-DD.log files under the logs directory dated
// more than retentionDays days before now's UTC date.
func (s *Store) Prune(now time.Time, retentionDays int) error {
	return nil
}

// Status returns the time of this Store's last successful write, and the
// error of its latest write if that failed.
func (s *Store) Status() (lastSaved time.Time, writeErr error) {
	return time.Time{}, nil
}
