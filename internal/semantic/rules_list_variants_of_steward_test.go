package semantic

import "testing"

func TestStewardVariantsOf(t *testing.T) {
	cases := []struct {
		item string
		want []string
	}{
		{"simple", []string{"simple"}},
		{"a/b", []string{"a/b", "a"}},
		{"x/y/z", []string{"x/y/z", "x"}},
		{"", []string{""}},
	}
	for _, c := range cases {
		t.Run(c.item, func(t *testing.T) {
			got := variantsOf(c.item)
			if len(got) != len(c.want) {
				t.Fatalf("variantsOf(%q) length: got %d, want %d", c.item, len(got), len(c.want))
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Errorf("variantsOf(%q)[%d]: got %q, want %q", c.item, i, got[i], c.want[i])
				}
			}
		})
	}
}
