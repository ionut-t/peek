package main

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ionut-t/peek/internal/input"
)

// batchInterval bounds redraws while following a busy stream: each append
// re-lays the whole buffer, so chunks are sent at most this often.
const batchInterval = 50 * time.Millisecond

// chunkMsg carries input that arrived after peek opened.
type chunkMsg []byte

// eofMsg says the input ended. err is a read error, nil at a normal EOF.
type eofMsg struct{ err error }

// forward sends what arrives on ch to the program as chunkMsgs, at most one
// every interval, then an eofMsg when the input ends.
func forward(ch <-chan input.Chunk, send func(tea.Msg), interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var (
		pending []byte
		readErr error
	)

	for {
		select {
		case c, ok := <-ch:
			if !ok {
				if len(pending) > 0 {
					send(chunkMsg(pending))
				}

				send(eofMsg{err: readErr})

				return
			}

			if c.Err != nil {
				readErr = c.Err
			}

			pending = append(pending, c.Data...)

		case <-ticker.C:
			if len(pending) > 0 {
				send(chunkMsg(pending))
				pending = nil
			}
		}
	}
}
