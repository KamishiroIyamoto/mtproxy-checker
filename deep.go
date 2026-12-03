package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/dcs"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

func checkDeep(ctx context.Context, e proxyEntry, st *stats) (time.Duration, bool) {
	rtts := make([]time.Duration, 0, deepRounds*deepPings)
	for round := range deepRounds {
		if round > 0 && !sleepCtx(ctx, deepRoundPause) {
			return 0, false
		}

		for roundDeepDC := 1; roundDeepDC <= deepNumberOfDC; roundDeepDC++ {
			r, err := deepRound(ctx, e, roundDeepDC)
			if err != nil {
				return 0, false
			}

			rtts = append(rtts, r...)
		}

		st.roundsOK.Add(1)
	}
	return median(rtts), true
}

func deepRound(parent context.Context, e proxyEntry, roundDeepDC int) ([]time.Duration, error) {
	ctx, cancel := context.WithTimeout(parent, deepRoundTimeout)
	defer cancel()

	base, err := dcs.MTProxy(e.addr, e.secret, dcs.MTProxyOptions{})
	if err != nil {
		return nil, err
	}

	client := telegram.NewClient(telegram.TestAppID, telegram.TestAppHash, telegram.Options{
		DC:        roundDeepDC,
		Resolver:  &failFastResolver{Resolver: base, cancel: cancel, limit: 1},
		NoUpdates: true,
	})

	type outcome struct {
		rtts []time.Duration
		err  error
	}
	done := make(chan outcome, 1)

	go func() {
		var rtts []time.Duration
		err := client.Run(ctx, func(ctx context.Context) error {
			var err error
			rtts, err = deepProbe(ctx, client, roundDeepDC)
			return err
		})
		done <- outcome{rtts: rtts, err: err}
	}()

	select {
	case o := <-done:
		return o.rtts, o.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func deepProbe(ctx context.Context, client *telegram.Client, roundDeepDC int) ([]time.Duration, error) {
	api := client.API()

	cfg, err := api.HelpGetConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("help.getConfig: %w", err)
	}
	if cfg.ThisDC != roundDeepDC {
		return nil, fmt.Errorf("proxy routed to DC %d instead of %d", cfg.ThisDC, roundDeepDC)
	}
	if len(cfg.DCOptions) == 0 {
		return nil, errors.New("config has an empty DC list")
	}

	_, err = api.HelpGetCountriesList(ctx, &tg.HelpGetCountriesListRequest{LangCode: "en"})
	if err != nil {
		if _, ok := tgerr.As(err); !ok {
			return nil, fmt.Errorf("help.getCountriesList: %w", err)
		}
	}

	rtts := make([]time.Duration, 0, deepPings)
	for i := range deepPings {
		if i > 0 && !sleepCtx(ctx, deepPingInterval) {
			return nil, ctx.Err()
		}
		start := time.Now()
		if err := client.Ping(ctx); err != nil {
			return nil, fmt.Errorf("ping: %w", err)
		}
		rtts = append(rtts, time.Since(start))
	}
	return rtts, nil
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func median(ds []time.Duration) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	s := slices.Clone(ds)
	slices.Sort(s)
	return s[len(s)/2]
}
