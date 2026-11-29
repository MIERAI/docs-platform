package semantic

import (
	"testing"

	"github.com/MIERAI/docs-platform/internal/semantic/evidence"
)

func TestStewardNotIn(t *testing.T) {
	cases := []struct {
		name  string
		items []string
		set   evidence.Set
		want  []string
	}{
		{
			name:  "empty items",
			items: nil,
			set:   evidence.Set{Name: "files", Items: map[string]bool{"a": true}},
			want:  nil,
		},
		{
			name:  "all in set",
			items: []string{"a", "b"},
			set:   evidence.Set{Name: "files", Items: map[string]bool{"a": true, "b": true}},
			want:  nil,
		},
		{
			name:  "none in set",
			items: []string{"x", "y"},
			set:   evidence.Set{Name: "files", Items: map[string]bool{"a": true}},
			want:  []string{"x", "y"},
		},
		{
			name:  "mixed with variant match",
			items: []string{"dir/file.txt", "other.txt"},
			set:   evidence.Set{Name: "files", Items: map[string]bool{"file.txt": true}},
			want:  []string{"dir/file.txt", "other.txt"},
		},
		{
			name:  "variant match on prefix",
			items: []string{"a/b/c", "d/e/f"},
			set:   evidence.Set{Name: "files", Items: map[string]bool{"a": true}},
			want:  []string{"d/e/f"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := notIn(tc.items, tc.set)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d items, want %d: got %v", len(got), len(tc.want), got)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("got[%d] = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}
