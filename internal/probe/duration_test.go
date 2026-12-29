package probe

import (
	// "strings"
	// "errors"
	"testing"
)

func TestValidDuration(t *testing.T) {
	duration := "24.917323"
	_, err := ConvertDuration(duration)

	if err != nil {
		t.Fatalf("unexpected error converting valid duration: %v", err.Error())
	}
}

func TestWhitespaceDuration(t *testing.T) {
	duration := " 12.5 "
	_, err := ConvertDuration(duration)

	if err != nil {
		t.Fatalf("unexpected error converting valid duration: %v", err.Error())
	}
}
