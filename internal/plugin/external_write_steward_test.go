package plugin

import (
	"bytes"
	"errors"
	"testing"
)

func TestStewardWrite(t *testing.T) {
	tests := []struct {
		name      string
		limit     int
		input     []byte
		wantN     int
		wantErr   error
		wantBytes []byte
	}{
		{
			name:      "exact fit",
			limit:     5,
			input:     []byte("hello"),
			wantN:     5,
			wantErr:   nil,
			wantBytes: []byte("hello"),
		},
		{
			name:      "partial write within limit",
			limit:     10,
			input:     []byte("hi"),
			wantN:     2,
			wantErr:   nil,
			wantBytes: []byte("hi"),
		},
		{
			name:      "exceeds limit",
			limit:     3,
			input:     []byte("hello"),
			wantN:     0,
			wantErr:   errors.New("output limit exceeded"),
			wantBytes: nil,
		},
		{
			name:      "writer error",
			limit:     10,
			input:     []byte("hi"),
			wantN:     2,
			wantErr:   errors.New("buffer: write error"),
			wantBytes: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			lw := &limitedWriter{w: &buf, n: tt.limit}

			if tt.wantErr != nil && tt.wantErr.Error() == "buffer: write error" {
				lw.w = &erroringWriter{}
			}

			n, err := lw.Write(tt.input)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if !errors.Is(err, tt.wantErr) && err.Error() != tt.wantErr.Error() {
					t.Errorf("error = %q, want %q", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if n != tt.wantN {
				t.Errorf("n = %d, want %d", n, tt.wantN)
			}

			gotBytes := buf.Bytes()
			if len(gotBytes) != len(tt.wantBytes) {
				t.Errorf("buffer content length = %d, want %d", len(gotBytes), len(tt.wantBytes))
			} else if string(gotBytes) != string(tt.wantBytes) {
				t.Errorf("buffer content = %q, want %q", gotBytes, tt.wantBytes)
			}

			if tt.wantErr == nil && lw.n != tt.limit-len(tt.input) {
				t.Errorf("remaining limit = %d, want %d", lw.n, tt.limit-len(tt.input))
			}
		})
	}
}

type erroringWriter struct{}

func (e *erroringWriter) Write(p []byte) (int, error) {
	return len(p), errors.New("write error")
}
