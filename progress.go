package main

import (
	"fmt"
	"time"

	"github.com/KamishiroIyamoto/mtproxy-checker-core/core"
)

func renderProgress(st *core.Stats, opts core.Options, start time.Time, done <-chan struct{}) {
	if !ui.tty {
		<-done
		return
	}

	frames := ui.spinner()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	var line statusLine
	for i := 0; ; i++ {
		select {
		case <-done:
			line.clear()
			return
		case <-ticker.C:
			alive := st.TCPAlive.Load()
			stage := fmt.Sprintf("Deep %dx", opts.DeepRounds)
			if opts.Lightweight {
				stage = "Handshake"
			}
			line.set(fmt.Sprintf("%c Reachable: %d/%d (%d open) | %s: %d/%d | Working: %d | %s",
				frames[i%len(frames)],
				st.TCPDone.Load(), st.Total, alive,
				stage, st.MTDone.Load(), alive,
				st.Working.Load(),
				time.Since(start).Truncate(time.Second)))
		}
	}
}
