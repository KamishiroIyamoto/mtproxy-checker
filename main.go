package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/KamishiroIyamoto/mtproxy-checker-core/core"
)

var version = "dev"

func main() {
	flag.Usage = usage
	lightweight := flag.Bool("lightweight", false, "less stringent check")
	cleanOnly := flag.Bool("clean", false, "delete the saved proxy lists")
	updateOnly := flag.Bool("update", false, "update to the latest version")
	customFile := flag.String("file", "", "check proxies from this file instead of downloading")
	singleProxy := flag.String("proxy", "", "check a single proxy URL")
	flag.Parse()

	if flag.NArg() > 0 {
		ui.fail(fmt.Errorf("unexpected argument %q", flag.Arg(0)))
		flag.Usage()
		os.Exit(2)
	}
	if *customFile != "" && *singleProxy != "" {
		ui.fail(errors.New("--file and --proxy cannot be used together"))
		os.Exit(2)
	}
	if (*customFile != "" || *singleProxy != "") && (*updateOnly || *cleanOnly) {
		ui.fail(errors.New("--file/--proxy cannot be combined with --update or --clean"))
		os.Exit(2)
	}

	var err error
	switch {
	case *updateOnly:
		err = updateFromGitHub(version)
	case *cleanOnly:
		err = cleanDataFiles()
	case *singleProxy != "":
		err = runSingle(*singleProxy, *lightweight)
	default:
		err = run(*lightweight, *customFile)
	}

	switch {
	case err == nil:
	case errors.Is(err, context.Canceled):
		ui.say(ui.icons.Stop, "Cancelled - nothing was checked.")
		os.Exit(130)
	default:
		ui.fail(err)
		os.Exit(1)
	}
}

func usage() {
	w := flag.CommandLine.Output()
	_, _ = fmt.Fprintf(w, `Usage: mtproxy-checker [--lightweight] [--file PATH] [--proxy URL] [--update] [--clean]

Downloads a fresh MTProto proxy list, checks every proxy and prints
the working ones, fastest first.

Options:
	--lightweight less stringent check with a single round of verification
	--file PATH   check proxies from a file instead of downloading a fresh list
	--proxy URL   check a single proxy URL (t.me/proxy, tg://proxy, mtproxy://)
	--update      update to the latest version
	--clean       delete %s and %s, then exit
	-h, --help    show this help

Files are kept in: %s

Environment:
  MTPROXY_CHECKER_EMOJI=0|1   force plain-text or emoji output
`, inputFileName, outputFileName, storageDir())
}

func run(lightweight bool, customFile string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); stop() }()

	updateCh := startUpdateCheck(version)
	defer reportUpdate(updateCh, version)

	dir := storageDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("can't create folder %s: %w", dir, err)
	}

	inputFile := customFile
	if customFile == "" {
		inputFile = filepath.Join(dir, inputFileName)
		ui.say(ui.icons.Download, "Downloading a fresh proxy list...")
		if err := core.DownloadProxyList(ctx, inputFile); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			fi, statErr := os.Stat(inputFile)
			if statErr != nil {
				return fmt.Errorf("couldn't download the proxy list (%v) - check your internet connection and try again", err)
			}
			ui.say(ui.icons.Warn, "Couldn't download a fresh list: %v", err)
			ui.say(ui.icons.Info, "Falling back to the copy saved %s ago", humanAge(time.Since(fi.ModTime())))
		}
	} else {
		ui.say(ui.icons.List, "Using local file: %s", inputFile)
		if _, err := os.Stat(inputFile); err != nil {
			return fmt.Errorf("can't read %s: %w", inputFile, err)
		}
	}

	proxies, dupes, err := core.ParseFile(inputFile)
	if err != nil {
		return fmt.Errorf("couldn't read %s: %w", inputFile, err)
	}
	if len(proxies) == 0 {
		return fmt.Errorf("no usable proxies in %s - the list looks empty or malformed", inputFile)
	}

	msg := fmt.Sprintf("Got %s to check", count(len(proxies), "proxy", "proxies"))
	if dupes > 0 {
		msg += fmt.Sprintf(" (skipped %s)", count(dupes, "duplicate", "duplicates"))
	}
	ui.say(ui.icons.List, "%s", msg)

	opts := core.DefaultOptions()
	opts.Lightweight = lightweight

	if lightweight {
		ui.say(ui.icons.Check, "Checking them now - this usually takes under a minute. Press Ctrl+C to stop early.")
	} else {
		ui.say(ui.icons.Check, "Deep check: every proxy must pass %d rounds in a row - this takes a few minutes. Press Ctrl+C to stop early.", opts.DeepRounds)
	}

	start := time.Now()
	resultsCh, st := core.Check(ctx, proxies, opts)
	done := make(chan struct{})
	var progressWG sync.WaitGroup
	progressWG.Go(func() { renderProgress(st, opts, start, done) })

	var working []core.Result
	for r := range resultsCh {
		working = append(working, r)
	}
	close(done)
	progressWG.Wait()

	elapsed := time.Since(start).Round(100 * time.Millisecond)
	interrupted := ctx.Err() != nil

	slices.SortFunc(working, func(a, b core.Result) int {
		return cmp.Compare(a.Latency, b.Latency)
	})

	outputFile := filepath.Join(dir, outputFileName)

	if len(working) == 0 {
		if interrupted {
			ui.say(ui.icons.Stop, "Stopped after %s - no working proxies found yet. Previous results were left untouched.", elapsed)
			return nil
		}
		if err := saveResults(outputFile, nil); err != nil {
			return err
		}
		ui.say(ui.icons.Empty, "No working proxies this time (%s checked in %s).",
			count(len(proxies), "proxy", "proxies"), elapsed)
		ui.say(ui.icons.Info, "Public lists change often - try again in a while.")
		return nil
	}

	if err := saveResults(outputFile, working); err != nil {
		return err
	}

	found := count(len(working), "working proxy", "working proxies")
	if interrupted {
		ui.say(ui.icons.Stop, "Stopped early after %s - kept the %s found so far.", elapsed, found)
	} else {
		ui.say(ui.icons.Party, "Done in %s: %s out of %d!", elapsed, found, len(proxies))
	}

	if lightweight {
		ui.say(ui.icons.Fast, "Fastest one answered in %s", working[0].Latency.Round(time.Millisecond))
	} else {
		ui.say(ui.icons.Fast, "Fastest one: median ping %s", working[0].Latency.Round(time.Millisecond))
	}

	ui.say(ui.icons.Save, "Saved to %s", outputFile)
	fmt.Fprintln(os.Stderr)
	ui.say(ui.icons.OK, "Working proxies, fastest first:")
	for _, r := range working {
		fmt.Println(r.Proxy.Raw)
	}
	return nil
}

func saveResults(path string, working []core.Result) error {
	err := writeFileAtomic(path, func(w io.Writer) error {
		for _, r := range working {
			if _, err := fmt.Fprintln(w, r.Proxy.Raw); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("couldn't save results to %s: %w", path, err)
	}
	return nil
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func humanAge(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "less than a minute"
	case d < time.Hour:
		return count(int(d/time.Minute), "minute", "minutes")
	case d < 48*time.Hour:
		return count(int(d/time.Hour), "hour", "hours")
	default:
		return count(int(d/(24*time.Hour)), "day", "days")
	}
}
