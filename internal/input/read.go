package input

import (
	"bytes"
	"io"
	"os"
	"time"
)

const (
	// startWait is how long Read waits for the input to end before it
	// returns and leaves the rest to follow. Output that ends sooner (most
	// commands) is read whole, so its language is detected from all of it.
	startWait = 200 * time.Millisecond

	readSize = 32 * 1024
)

// Chunk is one read from the input. A Chunk with Err set is the last one
// before the channel closes.
type Chunk struct {
	Data []byte
	Err  error
}

// Read reads f whole when it is a regular file or ends within startWait.
// Otherwise it returns what arrived so far and rest, which delivers the
// remainder; rest is nil when the input was read whole.
func Read(f *os.File) (data []byte, rest <-chan Chunk, err error) {
	if IsRegular(f) {
		data, err = io.ReadAll(f)
		return data, nil, err
	}

	ch := readChunks(f)

	data, ended, err := collect(ch, startWait)
	if ended {
		return data, nil, err
	}

	return data, ch, nil
}

// readChunks reads r in a goroutine. The channel closes when r ends; a read
// error other than io.EOF is sent first.
func readChunks(r io.Reader) <-chan Chunk {
	ch := make(chan Chunk, 16)

	go func() {
		defer close(ch)

		buf := make([]byte, readSize)

		for {
			n, err := r.Read(buf)
			if n > 0 {
				// A copy of what was read, not the whole buffer: a slow
				// stream reads a line at a time.
				ch <- Chunk{Data: bytes.Clone(buf[:n])}
			}

			if err == io.EOF {
				return
			}

			if err != nil {
				ch <- Chunk{Err: err}
				return
			}
		}
	}()

	return ch
}

// collect gathers input from ch until it ends or wait passes. ended reports
// whether the input ended in time; err is its read error, if any.
func collect(ch <-chan Chunk, wait time.Duration) (data []byte, ended bool, err error) {
	timer := time.NewTimer(wait)
	defer timer.Stop()

	for {
		select {
		case c, ok := <-ch:
			if !ok {
				return data, true, err
			}

			// An error chunk is the last one: return it now, before the
			// timer can win the select and drop it.
			if c.Err != nil {
				return data, true, c.Err
			}

			data = append(data, c.Data...)

		case <-timer.C:
			return data, false, nil
		}
	}
}
