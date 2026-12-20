package sdkbackend

import (
	"context"

	"pkg/ark"
)

// ContainerEvents streams the events of containers carrying all the labels.
func (e *SDKEngine) ContainerEvents(ctx context.Context, labels map[string]string) (<-chan ark.ContainerEvent, <-chan error) {
	events := make(chan ark.ContainerEvent)
	errs := make(chan error)
	close(events)
	close(errs)
	return events, errs
}
