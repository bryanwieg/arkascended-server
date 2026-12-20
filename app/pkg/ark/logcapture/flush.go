package logcapture

import (
	"context"
	"slices"

	"pkg/ark"
)

// flushingCompose saves the logs of the in-scope containers an Up, Down,
// Remove or Create is about to recreate or remove, then delegates to the
// wrapped service.
type flushingCompose struct {
	ark.ComposeService
	engine ark.ContainerEngine
	logf   func(format string, args ...any)
}

// flushTarget is one in-scope service's container to flush.
type flushTarget struct {
	service string
	id      string
}

// NewFlushingCompose wraps inner so that its recreate and remove actions save
// the affected containers' logs first; a failed save is only reported to logf.
func NewFlushingCompose(inner ark.ComposeService, engine ark.ContainerEngine, logf func(format string, args ...any)) ark.ComposeService {
	return &flushingCompose{ComposeService: inner, engine: engine, logf: logf}
}

func (f *flushingCompose) Up(ctx context.Context, composeFile string, services []string, opts ark.UpOptions) error {
	f.flush(ctx, composeFile, services)
	return f.ComposeService.Up(ctx, composeFile, services, opts)
}

func (f *flushingCompose) Down(ctx context.Context, composeFile string) error {
	f.flush(ctx, composeFile, nil)
	return f.ComposeService.Down(ctx, composeFile)
}

func (f *flushingCompose) Remove(ctx context.Context, composeFile string, services []string) error {
	f.flush(ctx, composeFile, services)
	return f.ComposeService.Remove(ctx, composeFile, services)
}

func (f *flushingCompose) Create(ctx context.Context, composeFile string, services []string) error {
	f.flush(ctx, composeFile, services)
	return f.ComposeService.Create(ctx, composeFile, services)
}

// flush saves the logs of the named in-scope containers, or of all of them
// when named is empty. Saving logs must never block the compose action, so
// every failure is only a warning.
func (f *flushingCompose) flush(ctx context.Context, composeFile string, named []string) {
	targets := f.targets(ctx, composeFile, named)
	if len(targets) == 0 {
		return
	}
	store := NewStore(composeFile)
	for _, t := range targets {
		if err := store.Flush(ctx, f.engine, t.id, t.service); err != nil {
			f.warn("Warning: log capture: could not save the log of %s: %v\n", t.service, err)
		}
	}
}

// targets lists the containers, in any state, of the in-scope services that
// are named, or of all of them when named is empty.
func (f *flushingCompose) targets(ctx context.Context, composeFile string, named []string) []flushTarget {
	project, err := f.ComposeService.LoadProject(ctx, composeFile)
	if err != nil {
		f.warn("Warning: log capture: could not load project %s: %v\n", composeFile, err)
		return nil
	}
	containers, err := f.ComposeService.ServiceContainers(ctx, composeFile)
	if err != nil {
		f.warn("Warning: log capture: could not list containers: %v\n", err)
		return nil
	}
	var targets []flushTarget
	for _, service := range append(project.ServiceNames(), ark.SchedulerService) {
		if len(named) > 0 && !slices.Contains(named, service) {
			continue
		}
		if sc, ok := containers[service]; ok && sc.ID != "" {
			targets = append(targets, flushTarget{service: service, id: sc.ID})
		}
	}
	return targets
}

func (f *flushingCompose) warn(format string, args ...any) {
	if f.logf != nil {
		f.logf(format, args...)
	}
}
