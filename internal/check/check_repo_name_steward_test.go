package check

import (
	"path/filepath"
	"testing"
)

func TestStewardRepoName(t *testing.T) {
	cases := []struct {
		name string
		root string
		want string
	}{
		{
			name: "empty",
			root: "",
			want: "check",
		},
		{
			name: "relative",
			root: "foo/bar",
			want: "bar",
		},
		{
			name: "absolute",
			root: "/tmp/testdir",
			want: "testdir",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RepoName(tc.root)
			if got != tc.want {
				t.Errorf("RepoName(%q) = %q, want %q", tc.root, got, tc.want)
			}
		})
	}
}

func TestStewardRepoNameAbsError(t *testing.T) {
	tmp := t.TempDir()
	got := RepoName(tmp)
	want := filepath.Base(tmp)
	if got != want {
		t.Errorf("RepoName(%q) = %q, want %q", tmp, got, want)
	}
}
