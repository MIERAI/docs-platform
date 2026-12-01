package findings

import (
	"testing"

	"github.com/MIERAI/docs-platform/internal/match"
)

func TestStewardFirstLoc(t *testing.T) {
	cases := []struct {
		name string
		is   match.Issue
		want string
	}{
		{
			name: "empty locations uses anchor",
			is:   match.Issue{Anchor: "README.md"},
			want: "README.md",
		},
		{
			name: "single location uses path and line",
			is: match.Issue{
				Locations: []match.Location{{Path: "cmd/main.go", Line: 42}},
			},
			want: "cmd/main.go:42",
		},
		{
			name: "multiple locations uses first",
			is: match.Issue{
				Locations: []match.Location{
					{Path: "a.go", Line: 1},
					{Path: "b.go", Line: 2},
				},
			},
			want: "a.go:1",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := firstLoc(tc.is)
			if got != tc.want {
				t.Errorf("firstLoc(%+v) = %q, want %q", tc.is, got, tc.want)
			}
		})
	}
}
