package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/KamishiroIyamoto/mtproxy-checker-core/core"
)

func runSingle(rawURL string, lightweight bool) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); stop() }()

	p, err := core.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid proxy URL: %w", err)
	}

	opts := core.DefaultOptions()
	opts.Lightweight = lightweight

	ui.say(ui.icons.Check, "Checking proxy...")
	start := time.Now()

	latency, ok := core.CheckOne(ctx, p, opts)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	elapsed := time.Since(start)

	if !ok {
		ui.say(ui.icons.Error, "Proxy didn't respond within %s", elapsed.Round(100*time.Millisecond))
		return nil
	}
	if lightweight {
		ui.say(ui.icons.OK, "Proxy responded in %s", latency.Round(time.Millisecond))
	} else {
		ui.say(ui.icons.OK, "Proxy passed deep check, median ping %s", latency.Round(time.Millisecond))
	}
	fmt.Println(p.Raw)
	return nil
}
