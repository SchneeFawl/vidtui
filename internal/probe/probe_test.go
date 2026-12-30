package probe_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/SchneeFawl/vidtui/internal/probe"
)

func TestParseValidFixture(t *testing.T) {
	f, err := os.Open("testdata/valid.json")
	if err != nil {
		t.Fatalf("failed to open fixture: %v", err)
	}

	defer f.Close()

	info, err := probe.Parse(f)
	if err != nil {
		t.Fatalf("unexpected error parsing valid fixture: %v", err)
	}

	if info.Format.Filename != "valid_video.mp4" {
		t.Errorf("expected filename 'valid_video.mp4' but got '%s'", info.Format.Filename)
	}

	if len(info.Streams) != 2 {
		t.Errorf("expected 2 streams but got %d", len(info.Streams))
	}
}

func TestParseCorruptFixture(t *testing.T) {
	f, err := os.Open("testdata/truncated.json")
	if err != nil {
		t.Fatalf("failed to open fixture: %v", err)
	}
	defer f.Close()

	_, err = probe.Parse(f)
	if err == nil {
		t.Fatalf("expected error for corrupt JSON but got nil")
	}

	if !strings.Contains(err.Error(), "parse info") {
		t.Errorf("expected wrapped error containing 'parse info' but got '%v'", err.Error())
	}
}

func TestNilReader(t *testing.T) {
	_, err := probe.Parse(nil)
	if err == nil {
		t.Fatalf("expected error for nil reader but got nil")
	}

	if !strings.Contains(err.Error(), "nil reader") {
		t.Errorf("expected wrapped error containing 'nil reader' but got '%v'", err.Error())
	}

	if !errors.Is(err, probe.ErrNilReader) {
		t.Errorf("expected wrapped error containing 'nil reader' but got '%v'", err.Error())
	}
}

func TestMissingFormatKey(t *testing.T) {
	f, err := os.Open("testdata/missing_key.json")
	if err != nil {
		t.Fatalf("failed to open fixture: %v", err)
	}
	defer f.Close()

	_, err = probe.Parse(f)
	if err == nil {
		t.Fatalf("expected error for missing key but got nil")
	}

	if !strings.Contains(err.Error(), "missing format") {
		t.Errorf("expected missing format error but got %v", err)
	}

	if !errors.Is(err, probe.ErrMissingFormat) {
		t.Errorf("expected missing format error but got %v", err)
	}
}

func TestMissingFfprobe(t *testing.T) {
	t.Setenv("PATH", "/nonexistent")
	_, err := probe.Probe(context.Background(), "x.mp4")

	if err == nil {
		t.Fatalf("expected error for missing ffprobe in PATH but got nil")
	}

	if !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("expected ErrNotFound but got %v", err)
	}
}

func TestEmptyPath(t *testing.T) {
	_, err := probe.Probe(context.Background(), "")
	if err == nil {
		t.Fatalf("expected error for empty path")
	}

	if !errors.Is(err, probe.ErrEmptyPath) {
		t.Errorf("expected ErrEmptyPath but got %v", err)
	}
}
