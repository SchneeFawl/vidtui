package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	// tea "charm.land/bubbletea/v2"
	"github.com/SchneeFawl/vidtui/internal/probe"
)

func main() {
	os.Exit(realMain())
}

func realMain() int {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "vidtui: missing operand")
		fmt.Fprintln(os.Stderr, "usage: vidtui <path>")
		return 2
	}

	err := run(ctx, os.Args[1])

	if errors.Is(ctx.Err(), context.Canceled) {
		fmt.Fprintln(os.Stderr, "vidtui: interrupted by user")
		return 130
	}

	if err != nil {
		switch {
		case errors.Is(err, probe.ErrEmptyPath):
			fmt.Fprintln(os.Stderr, "vidtui:", err)
			fmt.Fprintln(os.Stderr, "hint: use a valid video path")
			return 2
		case errors.Is(err, exec.ErrNotFound):
			fmt.Fprintln(os.Stderr, "vidtui:", err)
			fmt.Fprintln(os.Stderr, "hint: install ffprobe or add it to PATH")
			return 127
		default:
			fmt.Fprintln(os.Stderr, "vidtui:", err)
			return 1
		}
	}

	return 0
}

func run(ctx context.Context, path string) error {
	info, err := probe.Probe(ctx, path)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stdout, "File: %q\n", info.Format.Filename)
	fmt.Fprintf(os.Stdout, "Duration: %s\n", info.Format.Duration)
	fmt.Fprintf(os.Stdout, "Streams: %d\n", len(info.Streams))

	return nil
}
