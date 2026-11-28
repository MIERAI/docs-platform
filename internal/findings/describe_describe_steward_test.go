package findings

import (
	"testing"

	"github.com/MIERAI/docs-platform/internal/match"
)

func TestStewardDescribe(t *testing.T) {
	cases := []struct {
		name     string
		is       match.Issue
		wantHead string
		wantRem  string
	}{
		{
			name: "undocumented",
			is: match.Issue{
				Type:    match.TypeUndocumented,
				Kind:    "cli_command",
				Subject: "my-cmd",
				Anchor:  "docs/cli.md",
			},
			wantHead: "Undocumented command my-cmd (defined in docs/cli.md)",
			wantRem:  "Document the command my-cmd (defined at docs/cli.md) in the user-facing docs, or add an ignore rule with a reason if it is internal.",
		},
		{
			name: "undocumented with program",
			is: match.Issue{
				Type:    match.TypeUndocumented,
				Kind:    "env_var",
				Subject: "FOO",
				Program: "app",
				Anchor:  "docs/env.md",
			},
			wantHead: "Undocumented environment variable app FOO (defined in docs/env.md)",
			wantRem:  "Document the environment variable app FOO (defined at docs/env.md) in the user-facing docs, or add an ignore rule with a reason if it is internal.",
		},
		{
			name: "undocumented with location",
			is: match.Issue{
				Type:    match.TypeUndocumented,
				Kind:    "cli_flag",
				Subject: "--bar",
				Anchor:  "docs/flags.md",
				Locations: []match.Location{
					{Path: "cmd/main.go", Line: 42},
				},
			},
			wantHead: "Undocumented flag --bar (defined in docs/flags.md)",
			wantRem:  "Document the flag --bar (defined at cmd/main.go:42) in the user-facing docs, or add an ignore rule with a reason if it is internal.",
		},
		{
			name: "outside",
			is: match.Issue{
				Type:    match.TypeOutside,
				Kind:    "link",
				Subject: "external-api",
				Anchor:  "docs/links.md",
			},
			wantHead: "docs/links.md refers to external-api outside the repository",
			wantRem:  "Readers of this repository cannot follow it: inline the needed information, link a public source, or remove the reference.",
		},
		{
			name: "outside with program",
			is: match.Issue{
				Type:    match.TypeOutside,
				Kind:    "link",
				Subject: "external-api",
				Program: "app",
				Anchor:  "docs/links.md",
			},
			wantHead: "docs/links.md refers to app external-api outside the repository",
			wantRem:  "Readers of this repository cannot follow it: inline the needed information, link a public source, or remove the reference.",
		},
		{
			name: "residue",
			is: match.Issue{
				Type:    match.TypeResidue,
				Kind:    "config_key",
				Subject: "secret-key",
				Anchor:  "docs/config.md",
			},
			wantHead: "docs/config.md mentions a denylisted term",
			wantRem:  "Remove or neutralise the term (instance denylist: names of private or unrelated projects, internal hosts, personal paths).",
		},
		{
			name: "unknown type with suggestion",
			is: match.Issue{
				Type:       match.TypeWrong,
				Kind:       "metric",
				Subject:    "cpu_usage",
				Anchor:     "docs/metrics.md",
				Suggestion: "cpu_utilization",
			},
			wantHead: "Docs mention metric cpu_usage that does not exist",
			wantRem:  "docs/metrics.md at docs/metrics.md mentions the metric cpu_usage, which this repository does not define. Fix the docs or restore the metric. Did you mean cpu_utilization?",
		},
		{
			name: "unknown type without suggestion",
			is: match.Issue{
				Type:    match.TypeWrong,
				Kind:    "file_path",
				Subject: "/tmp/data",
				Anchor:  "docs/files.md",
			},
			wantHead: "Docs mention path /tmp/data that does not exist",
			wantRem:  "docs/files.md at docs/files.md mentions the path /tmp/data, which this repository does not define. Fix the docs or restore the path.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotHead, gotRem := describe(tc.is)
			if gotHead != tc.wantHead {
				t.Errorf("head = %q, want %q", gotHead, tc.wantHead)
			}
			if gotRem != tc.wantRem {
				t.Errorf("rem = %q, want %q", gotRem, tc.wantRem)
			}
		})
	}
}
