package logs

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"time"
)

// Follow calls emit for every line appended to the file at path after the
// call started, until ctx ends. It copes with log rotation (the file is
// replaced or truncated) and with a file that does not exist yet. The web
// panel feeds this into Server-Sent Events.
func Follow(ctx context.Context, path string, poll time.Duration, emit func(line string)) error {
	if poll <= 0 {
		poll = 500 * time.Millisecond
	}
	var (
		f       *os.File
		r       *bufio.Reader
		partial string
		first   = true
	)
	defer func() {
		if f != nil {
			f.Close()
		}
	}()
	open := func() error {
		nf, err := os.Open(path)
		if err != nil {
			return err
		}
		if first {
			// Only new lines, so start at the end.
			if _, err := nf.Seek(0, io.SeekEnd); err != nil {
				nf.Close()
				return err
			}
		}
		first = false
		if f != nil {
			f.Close()
		}
		f, r, partial = nf, bufio.NewReader(nf), ""
		return nil
	}
	if err := open(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if f == nil {
		first = false // a file that appears later is read from its start
	}
	tick := time.NewTicker(poll)
	defer tick.Stop()
	for {
		if f != nil {
			for {
				s, err := r.ReadString('\n')
				partial += s
				if err != nil {
					break
				}
				emit(partial[:len(partial)-1])
				partial = ""
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
		cur, err := os.Stat(path)
		if err != nil {
			continue // rotated away; wait for the new file
		}
		if f == nil {
			if err := open(); err != nil {
				continue
			}
			continue
		}
		if fi, err := f.Stat(); err == nil && !os.SameFile(fi, cur) {
			if err := open(); err != nil {
				continue
			}
		} else if err == nil {
			if pos, _ := f.Seek(0, io.SeekCurrent); cur.Size() < pos-int64(r.Buffered()) {
				_, _ = f.Seek(0, io.SeekStart) // truncated
				r.Reset(f)
				partial = ""
			}
		}
	}
}
