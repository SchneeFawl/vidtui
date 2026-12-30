package probe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

type Info struct {
	Format  *Format  `json:"format"`
	Streams []Stream `json:"streams"`
}

type Format struct {
	Filename   string `json:"filename"`
	FormatName string `json:"format_name"`
	Duration   string `json:"duration"`
}

type Stream struct {
	Index     int    `json:"index"`
	CodecName string `json:"codec_name"`
	CodecType string `json:"codec_type"`
}

var ErrNilReader = errors.New("nil reader")
var ErrMissingFormat = errors.New("missing format")
var ErrEmptyPath = errors.New("empty path")

func Parse(r io.Reader) (Info, error) {
	if r == nil {
		return Info{}, fmt.Errorf("parse info: %w", ErrNilReader)
	}
	var info Info

	err := json.NewDecoder(r).Decode(&info)

	if err != nil {
		return Info{}, fmt.Errorf("parse info: %w", err)
	}

	if info.Format == nil {
		return Info{}, fmt.Errorf("parse info: %w", ErrMissingFormat)
	}

	return info, nil
}

func Probe(ctx context.Context, path string) (Info, error) {
	if strings.TrimSpace(path) == "" {
		return Info{}, fmt.Errorf("probe info: %w", ErrEmptyPath)
	}

	cmd := exec.CommandContext(ctx,
		"ffprobe", "-v", "error", "-show_format", "-show_streams", "-of", "json", path)

	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return Info{}, fmt.Errorf("ffprobe execution cancelled: %w", ctx.Err())
		}

		if errors.Is(err, exec.ErrNotFound) {
			return Info{}, fmt.Errorf("ffprobe not found in PATH (install ffmpeg): %w", err)
		}

		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return Info{}, fmt.Errorf(
				"ffprobe exited with error code %d: %s",
				exitErr.ExitCode(),
				strings.TrimSpace(string(exitErr.Stderr)),
			)
		}

		return Info{}, fmt.Errorf("ffprobe failed: %w", err)
	}

	info, err := Parse(bytes.NewReader(output))
	if err != nil {
		return Info{}, fmt.Errorf("ffprobe: %w", err)
	}

	return info, nil
}
