package sdkbackend

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/moby/moby/api/pkg/stdcopy"
)

// splitLines demultiplexes a stdcopy-framed log stream of a container whose
// frames start with the daemon timestamp and returns it as
// `<RFC3339Nano UTC, nine fraction digits> <stdout|stderr> <text>\n` lines. Closing the result
// closes src.
func splitLines(container string, src io.ReadCloser) io.ReadCloser {
	pr, pw := io.Pipe()
	go func() {
		out := &lineTagger{container: container, stream: "stdout", dst: pw}
		errw := &lineTagger{container: container, stream: "stderr", dst: pw}
		_, err := stdcopy.StdCopy(out, errw, src)
		if err == nil {
			err = out.flushPartial()
		}
		if err == nil {
			err = errw.flushPartial()
		}
		pw.CloseWithError(err)
	}()
	return &splitReader{PipeReader: pr, src: src}
}

type splitReader struct {
	*io.PipeReader
	src io.Closer
}

func (r *splitReader) Close() error {
	_ = r.PipeReader.Close()
	return r.src.Close()
}

// lineTagger buffers one stream's bytes into lines and writes each tagged.
type lineTagger struct {
	container string
	stream    string
	dst       io.Writer
	pending   []byte
}

func (l *lineTagger) Write(p []byte) (int, error) {
	n := len(p)
	if len(l.pending) > 0 {
		// The daemon splits a line over 16 KiB into frames that each start with
		// their own timestamp; the line keeps its first fragment's timestamp.
		if i := bytes.IndexByte(p, ' '); i >= 0 {
			p = p[i+1:]
		}
	}
	l.pending = append(l.pending, p...)
	for {
		i := bytes.IndexByte(l.pending, '\n')
		if i < 0 {
			return n, nil
		}
		line := string(l.pending[:i])
		l.pending = l.pending[i+1:]
		if err := l.emit(line); err != nil {
			return 0, err
		}
	}
}

func (l *lineTagger) flushPartial() error {
	if len(l.pending) == 0 {
		return nil
	}
	line := string(l.pending)
	l.pending = nil
	return l.emit(line)
}

func (l *lineTagger) emit(line string) error {
	line = strings.TrimSuffix(line, "\r")
	stamp, text, _ := strings.Cut(line, " ")
	ts, err := time.Parse(time.RFC3339Nano, stamp)
	if err != nil {
		return fmt.Errorf("log line of container %s has no timestamp: %w", l.container, err)
	}
	_, err = io.WriteString(l.dst, ts.UTC().Format(lineStampLayout)+" "+l.stream+" "+text+"\n")
	return err
}

// lineStampLayout is RFC3339Nano with all nine fraction digits kept, so the
// timestamps of saved lines sort and compare as plain text.
const lineStampLayout = "2006-01-02T15:04:05.000000000Z07:00"
