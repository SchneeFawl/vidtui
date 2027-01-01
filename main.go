package main

import (
	"fmt"
	"context"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	// tea "charm.land/bubbletea/v2"
	"github.com/SchneeFawl/vidtui/internal/probe"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	err := run(ctx, os.Args[1])
	if err != nil {
		switch {
		case errors.Is(err, probe.ErrEmptyPath):
			fmt.Fprintln(os.Stderr, "vidtui:", err)
			fmt.Println("hint: use a valid path to the video")
			os.Exit(2)
		case errors.Is(err, exec.ErrNotFound):
			fmt.Fprintln(os.Stderr, "vidtui:", err)
			fmt.Println("hint: install ffprobe or add it to PATH")
			os.Exit(127)
		default:
			fmt.Fprintln(os.Stderr, "vidtui:", err)
			os.Exit(1)
		}
	}
}

func run(ctx context.Context, path string) error {
	_, err := probe.Probe(ctx, path)
	if err != nil {
		return err
	}

	return nil
}
