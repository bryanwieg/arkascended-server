package cliupdate

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"pkg/ark"
)

const (
	downloadURL = "https://github.com/bryanwieg/arkascended-server/releases/download/"

	downloadTimeout  = 5 * time.Minute
	maxBinaryBytes   = 256 << 20
	maxChecksumBytes = 1 << 10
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
	binary, err := s.resolvedBinary()
	return err == nil && replaceable(binary)
}

// Install downloads and verifies version and replaces the running binary where it can. An error means nothing changed.
func (s *Service) Install(ctx context.Context, version ark.Version) (InstallResult, error) {
	binary, err := s.resolvedBinary()
	if err != nil {
		return InstallResult{}, err
	}
	info, err := os.Stat(binary)
	if err != nil {
		return InstallResult{}, err
	}
	result := InstallResult{BinaryPath: binary, Replaced: replaceable(binary)}
	target := binary
	if !result.Replaced {
		if target, err = s.cachedDownload(version); err != nil {
			return InstallResult{}, err
		}
		result.Downloaded = target
	}
	verified, err := s.downloadVerified(ctx, version, filepath.Dir(target))
	if err != nil {
		return InstallResult{}, err
	}
	err = os.Chmod(verified, info.Mode().Perm())
	if err == nil {
		err = os.Rename(verified, target)
	}
	if err != nil {
		return InstallResult{}, errors.Join(err, os.Remove(verified))
	}
	return result, nil
}

// resolvedBinary follows symlinks, as renaming over a link would replace the link with a copy.
func (s *Service) resolvedBinary() (string, error) {
	if s.BinaryPath == "" {
		return "", errors.New("the path of the running ark-cli is unknown")
	}
	return filepath.EvalSymlinks(s.BinaryPath)
}

// replaceable tries to rename an empty folder over binary. That never succeeds, and Linux gives ENOTDIR as the reason
// only when the rename is permitted, which a writable folder alone does not show: a sticky one protects others' files.
func replaceable(binary string) bool {
	probe, err := os.MkdirTemp(filepath.Dir(binary), ".ark-cli-probe-*")
	if err != nil {
		return false
	}
	renameErr := os.Rename(probe, binary)
	return os.Remove(probe) == nil && errors.Is(renameErr, syscall.ENOTDIR)
}

// cachedDownload returns the path in CacheDir, which it creates, for the binary of version.
func (s *Service) cachedDownload(version ark.Version) (string, error) {
	if s.CacheDir == "" {
		return "", errors.New("no user cache folder for the ark-cli download")
	}
	return filepath.Join(s.CacheDir, binaryAsset(version)), os.MkdirAll(s.CacheDir, 0o755)
}

// downloadVerified returns the path of a new temporary file in dir that holds the verified binary.
func (s *Service) downloadVerified(ctx context.Context, version ark.Version, dir string) (string, error) {
	tmp, err := os.CreateTemp(dir, "."+binaryAsset(version)+".*.tmp")
	if err != nil {
		return "", err
	}
	err = errors.Join(s.fetchVerified(ctx, version, tmp), tmp.Sync(), tmp.Close())
	if err != nil {
		return "", errors.Join(err, os.Remove(tmp.Name()))
	}
	return tmp.Name(), nil
}

// fetchVerified writes the binary to dst while it checks it: dst must be discarded on an error.
func (s *Service) fetchVerified(ctx context.Context, version ark.Version, dst io.Writer) error {
	asset := binaryAsset(version)
	assetURL := downloadURL + tagPrefix + version.String() + "/" + asset
	var checksum strings.Builder
	if err := s.fetch(ctx, assetURL+checksumSuffix, maxChecksumBytes, &checksum); err != nil {
		return err
	}
	fields := strings.Fields(checksum.String())
	if len(fields) != 2 || fields[1] != asset {
		return fmt.Errorf("%s%s is not a checksum of %s", asset, checksumSuffix, asset)
	}
	digest := sha256.New()
	if err := s.fetch(ctx, assetURL, maxBinaryBytes, io.MultiWriter(dst, digest)); err != nil {
		return err
	}
	if fmt.Sprintf("%x", digest.Sum(nil)) != fields[0] {
		return fmt.Errorf("%s does not match its SHA-256 checksum", asset)
	}
	return nil
}

func (s *Service) fetch(ctx context.Context, url string, maxBytes int64, dst io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading %s: GitHub returned HTTP %d", url, resp.StatusCode)
	}
	written, err := io.Copy(dst, io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return fmt.Errorf("downloading %s: %w", url, err)
	}
	if written > maxBytes {
		return fmt.Errorf("downloading %s: larger than %d bytes", url, maxBytes)
	}
	return nil
}
