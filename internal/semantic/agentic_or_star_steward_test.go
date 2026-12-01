package semantic

import "testing"

func TestStewardOrStar(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", "*"},
		{"  ", "*"},
		{"\t\n", "*"},
		{"x", "x"},
		{" a ", " a "},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			if got := orStar(c.in); got != c.want {
				t.Errorf("orStar(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
