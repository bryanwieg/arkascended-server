package logcapture

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"pkg/ark"
)

const (
	projectLabel = "com.docker.compose.project"
	// unfollowedMax is how long a running container may go without a follower
	// before Health fails.
	unfollowedMax = 2 * time.Minute
	retryBackoff  = 5 * time.Second
	batchInterval = time.Second
	pruneInterval = 24 * time.Hour
)

// Capture follows the logs of every in-scope container of the project (its
// ARK instances and ark-scheduler) into a Store.
type Capture struct {
	Engine        ark.ContainerEngine
	Compose       ark.ComposeService
	ComposeFile   string
	RetentionDays int
	Now           func() time.Time
	Logf          func(format string, args ...any)

	mu         sync.Mutex
	store      *Store
	unfollowed map[string]unfollowedContainer // by container ID
}

// unfollowedContainer is a running in-scope container without an attached
// follower since a time.
type unfollowedContainer struct {
	service string
	since   time.Time
}

// runner is the state of one Run, owned by its loop.
type runner struct {
	c         *Capture
	ctx       context.Context
	store     *Store
	wg        sync.WaitGroup
	ended     chan string              // container IDs whose follower ended
	following map[string]bool          // container IDs with a follower
	lastDone  map[string]chan struct{} // by service: closed when its latest follower ends
	relist    <-chan time.Time         // when to list the containers again; nil for never
}

// Run follows every in-scope container of the project until ctx ends, and
// prunes old files at start and once a day.
func (c *Capture) Run(ctx context.Context) {
	r := c.newRunner(ctx)
	defer r.wg.Wait()
	daily := time.NewTicker(pruneInterval)
	defer daily.Stop()
	r.prune()
	for ctx.Err() == nil {
		events, errs := r.subscribe()
		for events != nil && r.next(events, errs, daily.C) {
		}
		select {
		case <-ctx.Done():
		case <-time.After(retryBackoff):
		}
	}
}

// Health reports whether the capture is saving logs, with a detail when not.
func (c *Capture) Health(now time.Time) (ok bool, detail string) {
	c.mu.Lock()
	store := c.store
	var problems []string
	for _, u := range c.unfollowed {
		if now.Sub(u.since) > unfollowedMax {
			problems = append(problems, fmt.Sprintf("no log follower for %s since %s", u.service, u.since.UTC().Format(time.RFC3339)))
		}
	}
	c.mu.Unlock()
	sort.Strings(problems)
	if store != nil {
		if _, err := store.Status(); err != nil {
			problems = append(problems, "writing logs failed: "+err.Error())
		}
	}
	return len(problems) == 0, strings.Join(problems, "; ")
}

func (c *Capture) newRunner(ctx context.Context) *runner {
	store := NewStore(c.ComposeFile)
	c.mu.Lock()
	c.store, c.unfollowed = store, map[string]unfollowedContainer{}
	c.mu.Unlock()
	return &runner{c: c, ctx: ctx, store: store, ended: make(chan string), following: map[string]bool{}, lastDone: map[string]chan struct{}{}}
}

func (c *Capture) now() time.Time {
	if c.Now == nil {
		return time.Now()
	}
	return c.Now()
}

func (c *Capture) logf(format string, args ...any) {
	if c.Logf != nil {
		c.Logf(format, args...)
	}
}

// track keeps the unfollowed containers among the running ones and adds the
// running ones without a follower.
func (c *Capture) track(running map[string]string, following map[string]bool) {
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	next := map[string]unfollowedContainer{}
	for id, service := range running {
		entry, seen := c.unfollowed[id]
		if !seen && following[id] {
			continue
		}
		if !seen {
			entry = unfollowedContainer{service: service, since: now}
		}
		next[id] = entry
	}
	c.unfollowed = next
}

func (c *Capture) markFollowed(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.unfollowed, id)
}

func (c *Capture) markUnfollowed(id, service string) {
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, seen := c.unfollowed[id]; !seen {
		c.unfollowed[id] = unfollowedContainer{service: service, since: now}
	}
}

func (r *runner) prune() {
	if r.c.RetentionDays <= 0 {
		return
	}
	if err := r.store.Prune(r.c.now(), r.c.RetentionDays); err != nil {
		r.c.logf("log capture: prune old log files: %v", err)
	}
}

// subscribe loads the project, subscribes to its container events and only
// then lists its containers, so a container started in between is not
// missed; nil channels when the project does not load.
func (r *runner) subscribe() (<-chan ark.ContainerEvent, <-chan error) {
	project := r.load()
	if project == nil {
		return nil, nil
	}
	events, errs := r.c.Engine.ContainerEvents(r.ctx, map[string]string{projectLabel: project.Project.Name})
	r.relist = nil
	if !r.attach(project) {
		r.relist = time.After(retryBackoff)
	}
	return events, errs
}

// next handles one event of the loop; false when ctx ended or the events
// subscription has to be renewed.
func (r *runner) next(events <-chan ark.ContainerEvent, errs <-chan error, daily <-chan time.Time) bool {
	select {
	case <-r.ctx.Done():
		return false
	case ev, ok := <-events:
		if !ok {
			return r.streamLost(nil)
		}
		if !strings.HasPrefix(ev.Action, "exec_") && !strings.HasPrefix(ev.Action, "health_status") {
			r.relist = r.refresh()
		}
	case err := <-errs:
		return r.streamLost(err)
	case id := <-r.ended:
		delete(r.following, id)
		r.relist = time.After(retryBackoff)
	case <-r.relist:
		r.relist = r.refresh()
	case <-daily:
		r.prune()
	}
	return true
}

func (r *runner) streamLost(err error) bool {
	if err == nil {
		err = errors.New("stream ended")
	}
	if r.ctx.Err() == nil {
		r.c.logf("log capture: container events: %v", err)
	}
	return false
}

// refresh lists the containers again and attaches followers; on a failure it
// returns when to retry.
func (r *runner) refresh() <-chan time.Time {
	if project := r.load(); project != nil && r.attach(project) {
		return nil
	}
	return time.After(retryBackoff)
}

func (r *runner) load() *ark.ComposeProject {
	project, err := r.c.Compose.LoadProject(r.ctx, r.c.ComposeFile)
	if err != nil {
		r.c.logf("log capture: load project %s: %v", r.c.ComposeFile, err)
		return nil
	}
	return project
}

// attach starts a follower for each running in-scope container without one.
func (r *runner) attach(project *ark.ComposeProject) bool {
	containers, err := r.c.Compose.ServiceContainers(r.ctx, r.c.ComposeFile)
	if err != nil {
		r.c.logf("log capture: list containers: %v", err)
		return false
	}
	running := map[string]string{} // container ID to service
	for _, service := range append(project.ServiceNames(), ark.SchedulerService) {
		if sc, ok := containers[service]; ok && sc.State == "running" && sc.ID != "" {
			running[sc.ID] = service
		}
	}
	r.c.track(running, r.following)
	for id, service := range running {
		if !r.following[id] {
			r.follow(id, service)
		}
	}
	return true
}

// follow starts a follower that reads only after the service's previous
// follower ended, so the old container's lines precede the new one's.
func (r *runner) follow(id, service string) {
	prev := r.lastDone[service]
	done := make(chan struct{})
	r.lastDone[service] = done
	r.following[id] = true
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		r.read(id, service, prev)
		close(done)
		if r.ctx.Err() == nil {
			r.c.markUnfollowed(id, service)
		}
		select {
		case r.ended <- id:
		case <-r.ctx.Done():
		}
	}()
}

func (r *runner) read(id, service string, prev <-chan struct{}) {
	if prev != nil {
		select {
		case <-prev:
		case <-r.ctx.Done():
			return
		}
	}
	opts := ark.LogOptions{Follow: true, SplitLines: true}
	last, ok, err := r.store.Last(id)
	if err != nil {
		r.c.logf("log capture: saved position of %s: %v", service, err)
	}
	if ok {
		opts.Since = &last
	}
	logs, err := r.c.Engine.ContainerLogs(r.ctx, id, opts)
	if err != nil {
		r.c.logf("log capture: follow logs of %s: %v", service, err)
		return
	}
	// Closing the stream when ctx ends stops a read that ignores ctx.
	stop := context.AfterFunc(r.ctx, func() { logs.Close() })
	defer func() {
		if stop() {
			logs.Close()
		}
	}()
	r.c.markFollowed(id)
	r.save(id, service, readLines(logs))
}

// save passes the lines to the store in batches, at least every
// batchInterval, until the lines end.
func (r *runner) save(id, service string, lines <-chan string) {
	tick := time.NewTicker(batchInterval)
	defer tick.Stop()
	var batch []string
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				r.appendBatch(id, service, batch)
				return
			}
			batch = append(batch, line)
		case <-tick.C:
			batch = r.appendBatch(id, service, batch)
		}
	}
}

// appendBatch saves the batch and returns an empty one.
func (r *runner) appendBatch(id, service string, batch []string) []string {
	if len(batch) == 0 {
		return nil
	}
	if err := r.store.Append(id, service, batch); err != nil {
		r.c.logf("log capture: save logs of %s: %v", service, err)
	}
	return nil
}

// readLines sends each line of the stream, its newline included, until the
// stream ends.
func readLines(stream io.Reader) <-chan string {
	lines := make(chan string, 256)
	go func() {
		defer close(lines)
		reader := bufio.NewReader(stream)
		for {
			line, err := reader.ReadString('\n')
			if line != "" {
				lines <- line
			}
			if err != nil {
				return
			}
		}
	}()
	return lines
}
