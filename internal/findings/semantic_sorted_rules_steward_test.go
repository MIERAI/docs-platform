package findings

import (
	"testing"
)

func TestStewardSortedRules(t *testing.T) {
	cases := []struct {
		name string
		m    map[string]int
		want []string
	}{
		{
			name: "empty",
			m:    map[string]int{},
			want: []string{},
		},
		{
			name: "single",
			m:    map[string]int{"a": 1},
			want: []string{"a"},
		},
		{
			name: "two sorted",
			m:    map[string]int{"a": 1, "b": 2},
			want: []string{"a", "b"},
		},
		{
			name: "two reversed",
			m:    map[string]int{"b": 1, "a": 2},
			want: []string{"a", "b"},
		},
		{
			name: "three unsorted",
			m:    map[string]int{"c": 1, "a": 2, "b": 3},
			want: []string{"a", "b", "c"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := sortedRules(c.m)
			if len(got) != len(c.want) {
				t.Fatalf("len = %d, want %d", len(got), len(c.want))
			}
			for i, w := range c.want {
				if got[i] != w {
					t.Errorf("[%d] = %q, want %q", i, got[i], w)
				}
			}
		})
	}
}
