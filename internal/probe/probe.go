package probe

import (
	"fmt"
	"errors"
	"io"
	"encoding/json"
)

type Info struct {
	Format *Format `json:"format"`
	Streams []Stream `json:"streams"`
}

type Format struct {
	Filename string `json:"filename"`
	FormatName string `json:"format_name"`
	Duration string `json:"duration"`
}

type Stream struct {
	Index int `json:"index"`
	CodecName string `json:"codec_name"`
	CodecType string `json:"codec_type"`
}

func Parse(r io.Reader) (Info, error) {
	if r == nil {
		return Info{}, fmt.Errorf("parse info: %w", errors.New("nil reader"))
	}

	var info Info

	err := json.NewDecoder(r).Decode(&info)

	if (info.Format == nil) {
		return Info{}, fmt.Errorf("parse info: %w", errors.New("missing format"))
	}

	if err != nil {
		return Info{}, fmt.Errorf("parse info: %w", err)
	}
	return info, nil
}
