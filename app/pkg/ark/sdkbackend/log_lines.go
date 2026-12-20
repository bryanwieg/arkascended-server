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
// `<RFC3339Nano UTC> <stdout|stderr> <text>\n` lines. Closing the result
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
	r.PipeReader.Close()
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
	l.pending = append(l.pending, p...)
	for {
		i := bytes.IndexByte(l.pending, '\n')
		if i < 0 {
			return len(p), nil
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
	_, err = io.WriteString(l.dst, ts.UTC().Format(time.RFC3339Nano)+" "+l.stream+" "+text+"\n")
	return err
}
