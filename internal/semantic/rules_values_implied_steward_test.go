package semantic

import (
	"testing"

	"github.com/MIERAI/docs-platform/internal/semantic/claim"
	"github.com/MIERAI/docs-platform/internal/semantic/evidence"
)

func TestStewardImplied(t *testing.T) {
	cases := []struct {
		name string
		f    evidence.Fact
		k    claim.ValueKind
		want float64
		ok   bool
	}{
		{
			name: "duration suffix ms",
			f:    evidence.Fact{Leaf: "timeout_ms", Num: 500},
			k:    claim.Duration,
			want: 0.5,
			ok:   true,
		},
		{
			name: "duration suffix millis",
			f:    evidence.Fact{Leaf: "timeout_millis", Num: 1000},
			k:    claim.Duration,
			want: 1.0,
			ok:   true,
		},
		{
			name: "duration suffix seconds",
			f:    evidence.Fact{Leaf: "timeout_seconds", Num: 30},
			k:    claim.Duration,
			want: 30.0,
			ok:   true,
		},
		{
			name: "duration suffix minutes",
			f:    evidence.Fact{Leaf: "timeout_minutes", Num: 2},
			k:    claim.Duration,
			want: 120.0,
			ok:   true,
		},
		{
			name: "duration suffix hours",
			f:    evidence.Fact{Leaf: "timeout_hours", Num: 1},
			k:    claim.Duration,
			want: 3600.0,
			ok:   true,
		},
		{
			name: "duration suffix days",
			f:    evidence.Fact{Leaf: "timeout_days", Num: 7},
			k:    claim.Duration,
			want: 604800.0,
			ok:   true,
		},
		{
			name: "duration suffix weeks",
			f:    evidence.Fact{Leaf: "timeout_weeks", Num: 2},
			k:    claim.Duration,
			want: 1209600.0,
			ok:   true,
		},
		{
			name: "duration no suffix",
			f:    evidence.Fact{Leaf: "timeout", Num: 30},
			k:    claim.Duration,
			want: 0,
			ok:   false,
		},
		{
			name: "percent valid",
			f:    evidence.Fact{Leaf: "ratio", Num: 0.5},
			k:    claim.Percent,
			want: 0.5,
			ok:   true,
		},
		{
			name: "percent zero",
			f:    evidence.Fact{Leaf: "ratio", Num: 0},
			k:    claim.Percent,
			want: 0,
			ok:   true,
		},
		{
			name: "percent one",
			f:    evidence.Fact{Leaf: "ratio", Num: 1},
			k:    claim.Percent,
			want: 1.0,
			ok:   true,
		},
		{
			name: "percent negative",
			f:    evidence.Fact{Leaf: "ratio", Num: -0.1},
			k:    claim.Percent,
			want: 0,
			ok:   false,
		},
		{
			name: "percent over one",
			f:    evidence.Fact{Leaf: "ratio", Num: 1.1},
			k:    claim.Percent,
			want: 0,
			ok:   false,
		},
		{
			name: "size no implication",
			f:    evidence.Fact{Leaf: "size", Num: 1024},
			k:    claim.Size,
			want: 0,
			ok:   false,
		},
		{
			name: "count no implication",
			f:    evidence.Fact{Leaf: "count", Num: 5},
			k:    claim.Count,
			want: 0,
			ok:   false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := implied(c.f, c.k)
			if ok != c.ok {
				t.Errorf("implied(%+v, %v) ok = %v, want %v", c.f, c.k, ok, c.ok)
			}
			if got != c.want {
				t.Errorf("implied(%+v, %v) got = %v, want %v", c.f, c.k, got, c.want)
			}
		})
	}
}
