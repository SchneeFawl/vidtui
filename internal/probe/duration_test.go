package probe

import (
	"errors"
	"testing"
	"time"
)

func TestConvertDuration(t *testing.T) {
	var durationTests = []struct {
		input string
		want time.Duration
		wantErr error
	}{
		{
			input: "24.917333",
			want: 24 * time.Second + 917333 * time.Microsecond,
			wantErr: nil,
		},
		{
			input: " 12.5 ",
			want: 12500 * time.Millisecond,
			wantErr: nil,
		},
		{
			input: "0",
			want: 0,
			wantErr: nil,
		},
		{
			input: "",
			want: 0,
			wantErr: ErrEmptyDuration,
		},
		{
			input: "N/A",
			want: 0,
			wantErr: ErrNADuration,
		},
		{
			input: "-5.0",
			want: 0,
			wantErr: ErrNegativeDuration,
		},
		{
			input: "abc",
			want: 0,
			wantErr: errors.New("invalid duration"),
		},
	}

	for _, tt := range durationTests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := ConvertDuration(tt.input)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v but got %v", tt.wantErr, err)
				}

				if tt.wantErr == ErrEmptyDuration ||
					tt.wantErr == ErrNADuration ||
					tt.wantErr == ErrNegativeDuration {

					// if !errors.Is(err, tt.wantErr) {
					// 	t.Fatalf("expected error %v but got %v", tt.wantErr, err)
					// }
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result != tt.want {
				t.Errorf(
					"expected %v but got %v with the input %v",
					tt.want, result, tt.input,
				)
			}
		})
	}
}
