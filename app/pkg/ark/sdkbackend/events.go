package sdkbackend

import (
	"context"
	"time"

	dockerclient "github.com/moby/moby/client"

	"pkg/ark"
)

// ContainerEvents streams the events of containers carrying all the labels.
// The event channel closes when ctx ends or the stream fails; a failure is
// sent on the error channel first.
func (e *SDKEngine) ContainerEvents(ctx context.Context, labels map[string]string) (<-chan ark.ContainerEvent, <-chan error) {
	filters := make(dockerclient.Filters).Add("type", "container")
	for k, v := range labels {
		filters.Add("label", k+"="+v)
	}
	res := e.cli.Events(ctx, dockerclient.EventsListOptions{Filters: filters})
	events := make(chan ark.ContainerEvent)
	errs := make(chan error, 1)
	go func() {
		defer close(events)
		defer close(errs)
		for {
			select {
			case msg, ok := <-res.Messages:
				if !ok {
					return
				}
				select {
				case events <- ark.ContainerEvent{
					ID:     msg.Actor.ID,
					Name:   msg.Actor.Attributes["name"],
					Action: string(msg.Action),
					Labels: msg.Actor.Attributes,
					Time:   time.Unix(0, msg.TimeNano),
				}:
				case <-ctx.Done():
					return
				}
			case err, ok := <-res.Err:
				if ok && err != nil && ctx.Err() == nil {
					errs <- err
				}
				return
			case <-ctx.Done():
				return
			}
		}
	}()
	return events, errs
}
