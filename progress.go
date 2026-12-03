package main

import (
	"fmt"
	"time"
)

func renderProgress(st *stats, start time.Time, done <-chan struct{}) {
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
			alive := st.tcpAlive.Load()
			stage := fmt.Sprintf("Deep %dx", deepRounds)
			if st.lightweight {
				stage = "Handshake"
			}
			line.set(fmt.Sprintf("%c Reachable: %d/%d (%d open) | %s: %d/%d | Working: %d | %s",
				frames[i%len(frames)],
				st.tcpDone.Load(), st.total, alive,
				stage, st.mtDone.Load(), alive,
				st.working.Load(),
				time.Since(start).Truncate(time.Second)))
		}
	}
}
