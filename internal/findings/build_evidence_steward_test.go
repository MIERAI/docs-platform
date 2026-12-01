package findings

import (
	"strings"
	"testing"

	"github.com/MIERAI/docs-platform/internal/match"
)

func TestStewardEvidence(t *testing.T) {
	cases := []struct {
		name   string
		is     match.Issue
		expect string
	}{
		{
			name:   "empty locations",
			is:     match.Issue{},
			expect: "",
		},
		{
			name: "single location",
			is: match.Issue{
				Locations: []match.Location{{Path: "README.md", Line: 42}},
			},
			expect: "README.md:42",
		},
		{
			name: "multiple locations",
			is: match.Issue{
				Locations: []match.Location{
					{Path: "a.go", Line: 1},
					{Path: "b.go", Line: 2},
				},
			},
			expect: "a.go:1, b.go:2",
		},
		{
			name: "truncation",
			is: match.Issue{
				Locations: func() []match.Location {
					locs := make([]match.Location, 0, 50)
					for range 50 {
						locs = append(locs, match.Location{Path: "longpathfile.go", Line: len(locs)})
					}
					return locs
				}(),
			},
			expect: truncate(strings.Join([]string{
				"longpathfile.go:0", "longpathfile.go:1", "longpathfile.go:2", "longpathfile.go:3", "longpathfile.go:4",
				"longpathfile.go:5", "longpathfile.go:6", "longpathfile.go:7", "longpathfile.go:8", "longpathfile.go:9",
				"longpathfile.go:10", "longpathfile.go:11", "longpathfile.go:12", "longpathfile.go:13", "longpathfile.go:14",
				"longpathfile.go:15", "longpathfile.go:16", "longpathfile.go:17", "longpathfile.go:18", "longpathfile.go:19",
				"longpathfile.go:20", "longpathfile.go:21", "longpathfile.go:22", "longpathfile.go:23", "longpathfile.go:24",
				"longpathfile.go:25", "longpathfile.go:26", "longpathfile.go:27", "longpathfile.go:28", "longpathfile.go:29",
				"longpathfile.go:30", "longpathfile.go:31", "longpathfile.go:32", "longpathfile.go:33", "longpathfile.go:34",
				"longpathfile.go:35", "longpathfile.go:36", "longpathfile.go:37", "longpathfile.go:38", "longpathfile.go:39",
				"longpathfile.go:40", "longpathfile.go:41", "longpathfile.go:42", "longpathfile.go:43", "longpathfile.go:44",
				"longpathfile.go:45", "longpathfile.go:46", "longpathfile.go:47", "longpathfile.go:48", "longpathfile.go:49",
			}, ", "), 2000),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := evidence(tc.is)
			if got != tc.expect {
				t.Errorf("evidence() = %q, want %q", got, tc.expect)
			}
		})
	}
}
