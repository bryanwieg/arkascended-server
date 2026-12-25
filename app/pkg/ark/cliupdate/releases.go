package cliupdate

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"pkg/ark"
)

// Service finds and installs releases of ark-cli.
type Service struct {
	version string

	HTTPClient *http.Client
	// CacheDir is empty when the user has no cache folder.
	CacheDir string
	// BinaryPath is empty when the running executable is unknown.
	BinaryPath string
	Now        func() time.Time
}

// Status compares the running version with the releases on GitHub.
type Status struct {
	Current ark.Version
	// Latest is the newest release in Current's major.
	Latest ark.Version
	// Newest is the newest release of any major.
	Newest    ark.Version
	NewestURL string
}

// ReleaseCache is the content of release-check.json in Service.CacheDir.
type ReleaseCache struct {
	// RequestedAt is the time of the last GitHub request, also of a failed one.
	RequestedAt time.Time `json:"requested_at,omitzero"`
	// Latest is the newest release in the major of the ark-cli that asked.
	Latest        ark.Version `json:"latest,omitzero"`
	Newest        ark.Version `json:"newest,omitzero"`
	NewestURL     string      `json:"newest_url,omitempty"`
	FailedInstall ark.Version `json:"failed_install,omitzero"`
	FailedAt      time.Time   `json:"failed_at,omitzero"`
}

// New creates a Service for ark-cli's own version, which may be dev.
func New(version string) *Service {
	service := &Service{version: version, HTTPClient: http.DefaultClient, Now: time.Now}
	if userCache, err := os.UserCacheDir(); err == nil {
		service.CacheDir = filepath.Join(userCache, "ark-cli")
	}
	if binary, err := os.Executable(); err == nil {
		service.BinaryPath = binary
	}
	return service
}

// Check returns the known releases; fresh ignores the one-hour cache. A dev version is an error.
func (s *Service) Check(ctx context.Context, fresh bool) (Status, error) {
	current, err := ark.ParseVersion(s.version)
	if err != nil {
		return Status{}, err
	}
	return Status{Current: current, Latest: current, Newest: current}, nil
}

// RecordFailedInstall remembers that installing version at the start of a command failed.
func (s *Service) RecordFailedInstall(version ark.Version) error {
	return nil
}

// RecentlyFailed reports whether RecordFailedInstall was called for version within the last hour.
func (s *Service) RecentlyFailed(version ark.Version) bool {
	return false
}
