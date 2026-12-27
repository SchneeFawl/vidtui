package probe_test

import (
	"os"
	"testing"

	"github.com/SchneeFawl/vidtui/internal/probe"
)

func TestParseValidFixture(t *testing.T) {
	f, err := os.Open("testdata/valid.json")
	if err != nil {
		t.Fatalf("failed to open file: %v", err)
	}

	defer f.Close()

	info, err := probe.Parse(f)
	if err != nil {
		t.Fatalf("unexpected error parsing valid file: %v", err)
	}

	if info.Format.Filename != "valid_video.mp4" {
		t.Errorf("expected filename 'valid_video.mp4' but got '%s'", info.Format.FormatName)
	}

	if len(info.Streams) != 2 {
		t.Errorf("expected 2 streams but got %d", len(info.Streams))
	}
}
