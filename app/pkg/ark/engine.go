package ark

import (
	"context"
	"io"
	"time"
)

// ContainerEngine abstracts container runtime operations (Docker Engine,
// Podman, or test mocks). All methods take context.Context as the first
// argument. Backends map native errors to sentinel types (ErrNotFound, etc.)
// so callers can branch with errors.Is.
type ContainerEngine interface {
	// Container operations

	// InspectState returns the runtime state of the named container.
	// Returns ErrNotFound if the container does not exist.
	InspectState(ctx context.Context, container string) (ContainerState, error)

	// RunContainer runs a container to completion, streams its output to
	// req.Output and returns its exit code. The container is always removed,
	// and a leftover container named req.Name is removed first. Returns
	// ErrNotFound if the image does not exist; when ctx is cancelled the
	// container is stopped and the error wraps ctx.Err().
	RunContainer(ctx context.Context, req RunContainerRequest) (exitCode int, err error)

	// RemoveContainer force-removes the named container.
	// Returns ErrNotFound if the container does not exist.
	RemoveContainer(ctx context.Context, container string) error

	// ContainerLogs returns a reader for the container's combined stdout/stderr.
	// With opts.SplitLines the stream is demultiplexed into one
	// "<RFC3339Nano UTC> <stdout|stderr> <text>" line per log line, oldest
	// first. opts.Since is a lower bound at whole-second precision, so lines
	// up to a second before it may come back.
	ContainerLogs(ctx context.Context, container string, opts LogOptions) (io.ReadCloser, error)

	// ContainerEvents streams container events of the containers carrying all
	// the given labels until ctx ends; a stream failure arrives on the error
	// channel.
	ContainerEvents(ctx context.Context, labels map[string]string) (<-chan ContainerEvent, <-chan error)

	// Image operations

	// ImageExists reports whether the named image exists locally.
	ImageExists(ctx context.Context, image string) (bool, error)

	// ImageLabels returns the OCI labels for the named image.
	// Returns ErrNotFound if the image does not exist.
	ImageLabels(ctx context.Context, image string) (map[string]string, error)

	// PullImage pulls ref (registry/repo:tag) anonymously and returns once the
	// pull has finished; an error reported during the pull is returned.
	PullImage(ctx context.Context, ref string) error

	// BuildImage builds an image from the given request.
	BuildImage(ctx context.Context, req BuildRequest) error

	// ReadFileFromImage runs a throwaway container from the image and returns
	// the contents of the given path. The container is removed after reading.
	ReadFileFromImage(ctx context.Context, image, path string) (string, error)

	// CopyFromImage copies a file or directory out of an image to a local host
	// path, like `docker create` + `docker cp` + `docker rm`. Returns
	// ErrNotFound if the image or the path does not exist.
	CopyFromImage(ctx context.Context, image, srcPath, dstPath string) error

	// ImageTags returns the local tags of a repository (e.g. "ark-server"),
	// each as a full reference ("ark-server:latest") mapped to its image ID.
	ImageTags(ctx context.Context, repo string) (map[string]string, error)

	// RemoveImage removes one image reference without forcing; the image is
	// deleted once its last tag is gone. An image a container (running or
	// stopped) uses is never deleted: removing its last tag returns
	// ErrConflict (other tags are simply removed). Returns ErrNotFound if the
	// reference does not exist.
	RemoveImage(ctx context.Context, ref string) error

	// ImagesInUse returns the IDs (as ImageTags reports them) of the images that
	// any container on the host uses, running or stopped, in any compose project.
	ImagesInUse(ctx context.Context) (map[string]bool, error)

	// PruneDangling removes untagged images. Build cache is left alone: it may
	// belong to other projects on the same daemon.
	PruneDangling(ctx context.Context) error

	// BuildCacheRecords lists every build-cache record; nil when there are none.
	BuildCacheRecords(ctx context.Context) ([]BuildCacheRecord, error)

	// PruneBuildCacheRecord removes the one build-cache record with the given
	// ID and returns the bytes reclaimed. The daemon keeps a record while one
	// built on it exists: then nothing is removed and the result is 0. An
	// empty id is an error.
	PruneBuildCacheRecord(ctx context.Context, id string) (int64, error)

	// ImageCreated returns the image's creation time.
	// Returns ErrNotFound if the image does not exist.
	ImageCreated(ctx context.Context, image string) (time.Time, error)

	// Engine operations

	// Rootless reports whether the engine runs without root on the host (Docker rootless mode or rootless
	// Podman): its /info SecurityOptions contain "name=rootless".
	Rootless(ctx context.Context) (bool, error)

	// Volume operations

	// VolumeMountpoint returns the host path where the named volume is
	// mounted. Returns ("", false) if the volume does not exist or has no
	// mountpoint.
	VolumeMountpoint(ctx context.Context, volume string) (string, bool)

	// RemoveVolume removes the named volume. Returns ErrNotFound if it does
	// not exist; returns ErrConflict if it is in use.
	RemoveVolume(ctx context.Context, volume string) error

	// Copy operations

	// CopyFromContainer copies a file or directory from a container to a
	// local host path.
	CopyFromContainer(ctx context.Context, container, srcPath, dstPath string) error
}
