package logs

import (
	"bytes"
	"fmt"
	"io"

	"github.com/docker/docker/pkg/stdcopy"
)

// Stream decodes Docker's multiplexed log format from rc and writes each line
// to w, prefixed with "[name] ". Blocks until rc is closed or an error occurs.
func Stream(rc io.ReadCloser, name string, w io.Writer) error {
	defer rc.Close()
	pw := &prefixWriter{prefix: fmt.Sprintf("[%s] ", name), w: w}
	_, err := stdcopy.StdCopy(pw, pw, rc)
	return err
}

// prefixWriter prepends a fixed string to every newline-terminated line.
// Incomplete lines (no trailing newline) are buffered until the stream closes.
type prefixWriter struct {
	prefix  string
	w       io.Writer
	partial []byte
}

func (pw *prefixWriter) Write(p []byte) (int, error) {
	total := len(p)

	// Combine any buffered partial line with the new bytes.
	buf := make([]byte, len(pw.partial)+len(p))
	copy(buf, pw.partial)
	copy(buf[len(pw.partial):], p)
	pw.partial = nil

	for len(buf) > 0 {
		idx := bytes.IndexByte(buf, '\n')
		if idx == -1 {
			pw.partial = buf
			break
		}
		if _, err := fmt.Fprintf(pw.w, "%s%s", pw.prefix, buf[:idx+1]); err != nil {
			return 0, err
		}
		buf = buf[idx+1:]
	}
	return total, nil
}
