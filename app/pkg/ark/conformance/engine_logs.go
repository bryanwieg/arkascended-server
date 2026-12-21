//go:build integration

package conformance

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
	dockerclient "github.com/moby/moby/client"

	"pkg/ark"
)

// testEngineLogsAndEvents covers split log lines and labelled container events.
func testEngineLogsAndEvents(t *testing.T, engine ark.ContainerEngine) {
	testBasicLogs(t, engine)
	testSplitLogs(t, engine)
	t.Run("ContainerLogs/missing_returns_ErrNotFound", func(t *testing.T) {
		logs, err := engine.ContainerLogs(t.Context(), "ark-conformance-nonexistent-container", ark.LogOptions{SplitLines: true})
		if logs != nil {
			defer logs.Close()
		}
		if !errors.Is(err, ark.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got: %v", err)
		}
	})
	testLabelledStart(t, engine)
}

func testBasicLogs(t *testing.T, engine ark.ContainerEngine) {
	ctx := context.Background()
	t.Run("ContainerLogs/basic", func(t *testing.T) {
		pullAlpine(t)
		id := createAndStartContainer(t, "echo hello-conformance")
		CleanupContainer(t, engine, id)
		waitForExit(t, id)

		reader, err := engine.ContainerLogs(ctx, id, ark.LogOptions{Tail: 10})
		if err != nil {
			t.Fatalf("ContainerLogs: %v", err)
		}
		defer reader.Close()
		buf := make([]byte, 4096)
		n, _ := reader.Read(buf)
		output := string(buf[:n])
		if !strings.Contains(output, "hello-conformance") {
			t.Fatalf("expected logs to contain 'hello-conformance', got: %q", output)
		}
	})
}

func testSplitLogs(t *testing.T, engine ark.ContainerEngine) {
	ctx := context.Background()
	t.Run("ContainerLogs/split", func(t *testing.T) {
		pullAlpine(t)
		id := createAndStartContainer(t, "echo out-line; echo err-line >&2")
		CleanupContainer(t, engine, id)
		waitForExit(t, id)

		reader, err := engine.ContainerLogs(ctx, id, ark.LogOptions{SplitLines: true})
		if err != nil {
			t.Fatalf("ContainerLogs: %v", err)
		}
		defer reader.Close()
		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("read split logs: %v", err)
		}
		var gotOut, gotErr bool
		for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
			parts := strings.SplitN(line, " ", 3)
			if len(parts) != 3 {
				t.Fatalf("malformed line %q", line)
			}
			if _, err := time.Parse(time.RFC3339Nano, parts[0]); err != nil {
				t.Fatalf("line %q: bad timestamp: %v", line, err)
			}
			if len(parts[0]) != len("2006-01-02T15:04:05.000000000Z") {
				t.Fatalf("line %q: timestamp is not fixed-width with nine fraction digits", line)
			}
			gotOut = gotOut || (parts[1] == "stdout" && parts[2] == "out-line")
			gotErr = gotErr || (parts[1] == "stderr" && parts[2] == "err-line")
		}
		if !gotOut || !gotErr {
			t.Fatalf("expected tagged stdout and stderr lines, got %q", data)
		}
	})
}

// awaitStart waits for the start event of container id. A stream failure
// closes events, so the error channel needs no read here.
func awaitStart(t *testing.T, events <-chan ark.ContainerEvent, id string) {
	t.Helper()
	for ev := range events {
		if ev.Action != "start" || ev.ID != id {
			continue
		}
		if ev.Time.IsZero() || ev.Labels["ark.conformance.events"] == "" {
			t.Fatalf("incomplete event: %+v", ev)
		}
		return
	}
	t.Fatal("events closed before a start event")
}

func testLabelledStart(t *testing.T, engine ark.ContainerEngine) {
	ctx := context.Background()
	t.Run("ContainerEvents/labelled_start", func(t *testing.T) {
		pullAlpine(t)
		labels := map[string]string{"ark.conformance.events": t.Name()}
		evCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		events, _ := engine.ContainerEvents(evCtx, labels)

		cli := sharedClient(t)
		resp, err := cli.ContainerCreate(ctx, dockerclient.ContainerCreateOptions{
			Config: &container.Config{Image: "alpine:latest", Cmd: []string{"true"}, Labels: labels},
		})
		if err != nil {
			t.Fatalf("create container: %v", err)
		}
		CleanupContainer(t, engine, resp.ID)
		if _, err := cli.ContainerStart(ctx, resp.ID, dockerclient.ContainerStartOptions{}); err != nil {
			t.Fatalf("start container: %v", err)
		}
		awaitStart(t, events, resp.ID)
	})
}
