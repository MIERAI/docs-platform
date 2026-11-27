package findings

import "testing"

func TestStewardKindName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"cli_command", "command"},
		{"cli_flag", "flag"},
		{"env_var", "environment variable"},
		{"config_key", "config key"},
		{"metric", "metric"},
		{"file_path", "path"},
		{"link", "link target"},
		{"make_target", "make target"},
		{"workflow_input", "workflow input"},
		{"anchor", "anchor"},
		{"unknown_kind", "unknown_kind"},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			got := kindName(c.in)
			if got != c.want {
				t.Errorf("kindName(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
