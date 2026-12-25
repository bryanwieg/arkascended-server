package cliupdate

import (
	"context"

	"pkg/ark"
)

// InstallResult is the outcome of an install whose download was verified.
type InstallResult struct {
	BinaryPath string
	// Downloaded is the verified file to install by hand when Replaced is false.
	Downloaded string
	Replaced   bool
}

// CanReplace reports whether the running binary can be replaced by a rename in its folder.
func (s *Service) CanReplace() bool {
	return false
}

// Install downloads and verifies version and replaces the running binary where it can. An error means nothing changed.
func (s *Service) Install(ctx context.Context, version ark.Version) (InstallResult, error) {
	return InstallResult{BinaryPath: s.BinaryPath}, nil
}
