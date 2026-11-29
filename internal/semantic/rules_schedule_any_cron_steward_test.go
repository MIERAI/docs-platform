package semantic

import (
	"testing"

	"github.com/MIERAI/docs-platform/internal/semantic/claim"
	"github.com/MIERAI/docs-platform/internal/semantic/evidence"
)

func TestStewardAnyCron(t *testing.T) {
	cases := []struct {
		name  string
		crons []evidence.Fact
		v     claim.Value
		want  bool
	}{
		{
			name:  "empty crons",
			crons: nil,
			v:     claim.Value{Kind: claim.Cron, Text: "0 0 * * *"},
			want:  false,
		},
		{
			name: "no cron values in facts",
			crons: []evidence.Fact{
				{Vals: []claim.Value{{Kind: claim.Clock, Num: 3600}}},
			},
			v:    claim.Value{Kind: claim.Cron, Text: "0 0 * * *"},
			want: false,
		},
		{
			name: "cron value but no match",
			crons: []evidence.Fact{
				{Vals: []claim.Value{{Kind: claim.Cron, Text: "0 12 * * *"}}},
			},
			v:    claim.Value{Kind: claim.Cron, Text: "0 0 * * *"},
			want: false,
		},
		{
			name: "cron value matches",
			crons: []evidence.Fact{
				{Vals: []claim.Value{{Kind: claim.Cron, Text: "0 0 * * *"}}},
			},
			v:    claim.Value{Kind: claim.Cron, Text: "0 0 * * *"},
			want: true,
		},
		{
			name: "multiple facts, second matches",
			crons: []evidence.Fact{
				{Vals: []claim.Value{{Kind: claim.Clock, Num: 3600}}},
				{Vals: []claim.Value{{Kind: claim.Cron, Text: "0 0 * * *"}}},
			},
			v:    claim.Value{Kind: claim.Cron, Text: "0 0 * * *"},
			want: true,
		},
		{
			name: "multiple values in one fact, second matches",
			crons: []evidence.Fact{
				{Vals: []claim.Value{{Kind: claim.Clock, Num: 3600}, {Kind: claim.Cron, Text: "0 0 * * *"}}},
			},
			v:    claim.Value{Kind: claim.Cron, Text: "0 0 * * *"},
			want: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := anyCron(tc.crons, tc.v)
			if got != tc.want {
				t.Errorf("anyCron(%v, %+v) = %v, want %v", tc.crons, tc.v, got, tc.want)
			}
		})
	}
}
