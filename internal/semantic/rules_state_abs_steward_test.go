package semantic

import "testing"

func TestStewardAbs(t *testing.T) {
	cases := []struct {
		in   int
		want int
	}{
		{0, 0},
		{1, 1},
		{-1, 1},
		{-2147483648, 2147483648},
	}
	for _, c := range cases {
		got := abs(c.in)
		if got != c.want {
			t.Errorf("abs(%d) = %d, want %d", c.in, got, c.want)
		}
	}
}
