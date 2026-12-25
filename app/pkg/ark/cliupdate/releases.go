package cliupdate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"pkg/ark"
)

const (
	releasesURL    = "https://api.github.com/repos/bryanwieg/arkascended-server/releases?per_page=100"
	tagPrefix      = "cli-v"
	checksumSuffix = ".sha256"

	requestTimeout   = 5 * time.Second
	maxReleasesBytes = 8 << 20
	cacheLifetime    = time.Hour
	releaseCacheFile = "release-check.json"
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

type githubAsset struct {
	Name string `json:"name"`
}

type githubRelease struct {
	TagName    string        `json:"tag_name"`
	Draft      bool          `json:"draft"`
	Prerelease bool          `json:"prerelease"`
	Assets     []githubAsset `json:"assets"`
}

func binaryAsset(version ark.Version) string {
	return "ark-cli-" + version.String() + "-linux-amd64"
}

func releasePage(version ark.Version) string {
	return "https://github.com/bryanwieg/arkascended-server/releases/tag/" + tagPrefix + version.String()
}

// installableVersion skips a release without its assets: they are attached some time after it is created.
func (r githubRelease) installableVersion() (ark.Version, bool) {
	tagVersion, isCLI := strings.CutPrefix(r.TagName, tagPrefix)
	version, err := ark.ParseVersion(tagVersion)
	if !isCLI || err != nil || r.Draft || r.Prerelease {
		return ark.Version{}, false
	}
	binary := binaryAsset(version)
	complete := slices.Contains(r.Assets, githubAsset{binary}) && slices.Contains(r.Assets, githubAsset{binary + checksumSuffix})
	return version, complete
}

// Check returns the known releases; fresh ignores the one-hour cache. A dev version is an error.
func (s *Service) Check(ctx context.Context, fresh bool) (Status, error) {
	current, err := ark.ParseVersion(s.version)
	if err != nil {
		return Status{}, err
	}
	if cached, ok := s.cachedStatus(current); ok && !fresh {
		return cached, nil
	}
	requestedAt := s.Now()
	// Recorded before the request, so that a failed or killed one counts and an unwritable cache prevents it.
	if err := s.recordRequest(requestedAt, Status{}); err != nil && !fresh {
		return Status{}, err
	}
	versions, err := s.requestVersions(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("asking GitHub for ark-cli releases: %w", err)
	}
	status := newStatus(current, versions)
	if err := s.recordRequest(requestedAt, status); err != nil && !fresh {
		return Status{}, err
	}
	return status, nil
}

func newStatus(current ark.Version, released []ark.Version) Status {
	status := Status{Current: current, Latest: current, Newest: current}
	if len(released) == 0 {
		return status
	}
	status.Newest = slices.MaxFunc(released, ark.Version.Compare)
	status.NewestURL = releasePage(status.Newest)
	inMajor := slices.DeleteFunc(slices.Clone(released), func(v ark.Version) bool { return v.Major != current.Major })
	if len(inMajor) > 0 {
		status.Latest = slices.MaxFunc(inMajor, ark.Version.Compare)
	}
	return status
}

func (s *Service) requestVersions(ctx context.Context) ([]ark.Version, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxReleasesBytes))
	if err != nil {
		return nil, err
	}
	return completeVersions(body)
}

func completeVersions(releasesJSON []byte) ([]ark.Version, error) {
	var releases []githubRelease
	if err := json.Unmarshal(releasesJSON, &releases); err != nil {
		return nil, fmt.Errorf("decoding the releases list: %w", err)
	}
	if releases == nil {
		return nil, errors.New("the releases list is null")
	}
	var versions []ark.Version
	for _, release := range releases {
		if version, ok := release.installableVersion(); ok {
			versions = append(versions, version)
		}
	}
	return versions, nil
}

// cachedStatus reports false when GitHub has to be asked again.
func (s *Service) cachedStatus(current ark.Version) (Status, bool) {
	cache := s.loadCache()
	if !s.withinCacheLifetime(cache.RequestedAt) {
		return Status{}, false
	}
	if cache.NewestURL == "" {
		return newStatus(current, nil), true
	}
	status := Status{Current: current, Latest: cache.Latest, Newest: cache.Newest, NewestURL: releasePage(cache.Newest)}
	return status, cache.Latest.Major == current.Major
}

func (s *Service) withinCacheLifetime(t time.Time) bool {
	age := s.Now().Sub(t)
	return age >= 0 && age < cacheLifetime
}

// RecordFailedInstall remembers that installing version at the start of a command failed.
func (s *Service) RecordFailedInstall(version ark.Version) error {
	cache := s.loadCache()
	cache.FailedInstall, cache.FailedAt = version, s.Now()
	return s.saveCache(cache)
}

// RecentlyFailed reports whether RecordFailedInstall was called for version within the last hour.
func (s *Service) RecentlyFailed(version ark.Version) bool {
	cache := s.loadCache()
	return cache.FailedInstall == version && s.withinCacheLifetime(cache.FailedAt)
}

func (s *Service) recordRequest(at time.Time, status Status) error {
	cache := s.loadCache()
	cache.RequestedAt = at
	cache.Latest, cache.Newest, cache.NewestURL = status.Latest, status.Newest, status.NewestURL
	return s.saveCache(cache)
}

// loadCache returns an empty cache when the file is missing or not valid.
func (s *Service) loadCache() ReleaseCache {
	if s.CacheDir == "" {
		return ReleaseCache{}
	}
	data, err := os.ReadFile(filepath.Join(s.CacheDir, releaseCacheFile))
	if err != nil {
		return ReleaseCache{}
	}
	var cache ReleaseCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return ReleaseCache{}
	}
	for _, version := range []ark.Version{cache.Latest, cache.Newest, cache.FailedInstall} {
		if _, err := ark.ParseVersion(version.String()); err != nil {
			return ReleaseCache{}
		}
	}
	return cache
}

// saveCache replaces the file whole through a temporary file of its own, as several ark-cli processes may write at once.
// shortcut: the last of two such writers wins, lock the file when a lost entry matters.
func (s *Service) saveCache(cache ReleaseCache) error {
	if s.CacheDir == "" {
		return errors.New("no user cache folder for the ark-cli release cache")
	}
	data, err := json.Marshal(cache)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.CacheDir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.CacheDir, releaseCacheFile+".*.tmp")
	if err != nil {
		return err
	}
	_, writeErr := tmp.Write(data)
	err = errors.Join(writeErr, tmp.Close())
	if err == nil {
		err = os.Rename(tmp.Name(), filepath.Join(s.CacheDir, releaseCacheFile))
	}
	if err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return nil
}
