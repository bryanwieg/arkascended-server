package logscan

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"pkg/ark"
	"pkg/ark/arktest"
)

func newTestReader(t *testing.T, saved map[string]string, live func(container string, opts ark.LogOptions) string) *Reader {
	t.Helper()
	composeFile := filepath.Join(t.TempDir(), "docker-compose.yaml")
	for name, content := range saved {
		service := name[:4]
		path := filepath.Join(LogsDir(composeFile), service, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return &Reader{
		ComposeFile: composeFile,
		Compose: &arktest.MockCompose{ServiceContainersFn: func(context.Context, string) (map[string]ark.ServiceContainer, error) {
			return map[string]ark.ServiceContainer{"asa1": {ID: "c1"}, "asa2": {ID: "c2"}}, nil
		}},
		Engine: &arktest.MockEngine{ContainerLogsFn: func(_ context.Context, container string, opts ark.LogOptions) (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader(live(container, opts))), nil
		}},
	}
}

func collect(t *testing.T, r *Reader, services []string, opts ReadOptions) []string {
	t.Helper()
	var got []string
	err := r.Lines(context.Background(), services, opts, func(l Line) error {
		got = append(got, l.Service+" "+l.Time.Format("15:04:05")+" "+l.Text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestLinesMergesSavedAndLiveOnceAcrossServices(t *testing.T) {
	r := newTestReader(t, map[string]string{
		"asa1-2026-12-21.log": "2026-12-21T10:00:01Z stdout a1 first\nbroken line\n2026-12-21T10:00:03Z stderr a1 boundary\n",
		"asa1-notes.log":      "2026-12-21T09:00:00Z stdout ignored file\n",
		"asa2-2026-12-21.log": "2026-12-21T10:00:02Z stdout a2 saved\n",
	}, func(container string, _ ark.LogOptions) string {
		if container == "c1" {
			// The line at the newest saved timestamp is already saved.
			return "2026-12-21T10:00:03Z stderr a1 boundary replay\n2026-12-21T10:00:04Z stdout a1 live\n"
		}
		return "2026-12-21T10:00:05Z stdout a2 live\n"
	})
	want := []string{
		"asa1 10:00:01 a1 first", "asa2 10:00:02 a2 saved", "asa1 10:00:03 a1 boundary",
		"asa1 10:00:04 a1 live", "asa2 10:00:05 a2 live",
	}
	if got := collect(t, r, []string{"asa1", "asa2"}, ReadOptions{}); !reflect.DeepEqual(got, want) {
		t.Fatalf("lines = %q, want %q", got, want)
	}
	opts := ReadOptions{Grep: regexp.MustCompile("a[12] (first|live)"), Tail: 2}
	want = []string{"asa1 10:00:04 a1 live", "asa2 10:00:05 a2 live"}
	if got := collect(t, r, []string{"asa1", "asa2"}, opts); !reflect.DeepEqual(got, want) {
		t.Fatalf("tail after grep = %q, want %q", got, want)
	}
}

func TestLinesFollowSkipsReplayedTiesAndDeliversNewLines(t *testing.T) {
	r := newTestReader(t, nil, func(_ string, opts ark.LogOptions) string {
		if !opts.Follow {
			return "2026-12-21T10:00:01Z stdout one\n2026-12-21T10:00:02Z stdout two\n"
		}
		return "2026-12-21T10:00:02Z stdout two\n2026-12-21T10:00:03Z stdout three\n"
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var got []string
	err := r.Lines(ctx, []string{"asa1"}, ReadOptions{Follow: true}, func(l Line) error {
		got = append(got, l.Text)
		if l.Text == "three" {
			cancel()
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"one", "two", "three"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("followed lines = %q, want %q", got, want)
	}
}
