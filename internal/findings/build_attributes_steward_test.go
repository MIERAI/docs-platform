package findings

import (
	"testing"

	"github.com/MIERAI/docs-platform/internal/match"
	"github.com/MIERAI/docs-platform/internal/model"
)

func TestStewardAttributes(t *testing.T) {
	cases := []struct {
		name string
		is   match.Issue
		want DocsAttributes
	}{
		{
			name: "empty locations",
			is: match.Issue{
				Type:       match.TypeWrong,
				Kind:       model.KindEnvVar,
				Subject:    "FOO",
				Program:    "app",
				Confidence: model.ConfHigh,
				Suggestion: "set FOO",
			},
			want: DocsAttributes{
				FindingType:   match.TypeWrong,
				RefKind:       "env_var",
				Subject:       "FOO",
				Program:       "app",
				Confidence:    model.ConfHigh.String(),
				DetectorLayer: "reference",
				Suggestion:    "set FOO",
			},
		},
		{
			name: "with locations",
			is: match.Issue{
				Type:       match.TypeUndocumented,
				Kind:       model.KindCLIFlag,
				Subject:    "--bar",
				Program:    "cli",
				Confidence: model.ConfMedium,
				Suggestion: "document --bar",
				Locations: []match.Location{
					{Path: "cmd/cli/main.go", Line: 10},
					{Path: "cmd/cli/flags.go", Line: 25},
				},
			},
			want: DocsAttributes{
				FindingType:   match.TypeUndocumented,
				RefKind:       "cli_flag",
				Subject:       "--bar",
				Program:       "cli",
				Confidence:    model.ConfMedium.String(),
				DetectorLayer: "reference",
				Suggestion:    "document --bar",
				Locations: []Location{
					{Path: "cmd/cli/main.go", Line: 10},
					{Path: "cmd/cli/flags.go", Line: 25},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := attributes(tc.is)
			if got.FindingType != tc.want.FindingType {
				t.Errorf("FindingType = %q, want %q", got.FindingType, tc.want.FindingType)
			}
			if got.RefKind != tc.want.RefKind {
				t.Errorf("RefKind = %q, want %q", got.RefKind, tc.want.RefKind)
			}
			if got.Subject != tc.want.Subject {
				t.Errorf("Subject = %q, want %q", got.Subject, tc.want.Subject)
			}
			if got.Program != tc.want.Program {
				t.Errorf("Program = %q, want %q", got.Program, tc.want.Program)
			}
			if got.Confidence != tc.want.Confidence {
				t.Errorf("Confidence = %q, want %q", got.Confidence, tc.want.Confidence)
			}
			if got.DetectorLayer != tc.want.DetectorLayer {
				t.Errorf("DetectorLayer = %q, want %q", got.DetectorLayer, tc.want.DetectorLayer)
			}
			if got.Suggestion != tc.want.Suggestion {
				t.Errorf("Suggestion = %q, want %q", got.Suggestion, tc.want.Suggestion)
			}
			if len(got.Locations) != len(tc.want.Locations) {
				t.Fatalf("Locations count = %d, want %d", len(got.Locations), len(tc.want.Locations))
			}
			for i := range got.Locations {
				if got.Locations[i] != tc.want.Locations[i] {
					t.Errorf("Location[%d] = %+v, want %+v", i, got.Locations[i], tc.want.Locations[i])
				}
			}
		})
	}
}
