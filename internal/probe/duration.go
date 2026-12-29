package probe

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNADuration = errors.New("N/A duration")
var ErrNegativeDuration = errors.New("negative duration")
var ErrEmptyDuration = errors.New("empty duration")

func ConvertDuration(duration string) (time.Duration, error) {
	duration = strings.TrimSpace(duration)

	if duration == "" {
		return 0, fmt.Errorf("duration info: %w", ErrEmptyDuration)
	}

	// livestreams unsupported currently
	if strings.EqualFold(duration, "N/A") {
		return 0, fmt.Errorf("duration info: %w", ErrNADuration)
	}

	result, err := time.ParseDuration(duration + "s")
	if err != nil {
		return 0, fmt.Errorf("duration info: %w", err)
	}

	if result < 0 {
		return 0, fmt.Errorf("duration info: %w", ErrNegativeDuration)
	}

	return result, nil
}
