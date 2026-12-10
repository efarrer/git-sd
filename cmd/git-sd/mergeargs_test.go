package main

import (
	"slices"
	"testing"
)

func TestParseMergeArgs(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		wantNames []string
		wantAll   bool
		wantUpto  int
		wantErr   string
	}{
		{"one set", []string{"a"}, []string{"a"}, false, -1, ""},
		{"several sets, in order", []string{"b", "a", "c"}, []string{"b", "a", "c"}, false, -1, ""},
		{"a repeated name counts once", []string{"a", "b", "a"}, []string{"a", "b"}, false, -1, ""},
		{"--all", []string{"--all"}, nil, true, -1, ""},
		{"one set with --upto", []string{"a", "--upto", "1"}, []string{"a"}, false, 1, ""},
		{"--upto before the name", []string{"--upto", "0", "a"}, []string{"a"}, false, 0, ""},
		{"nothing given", nil, nil, false, -1, "must specify a stack set to merge, or use --all"},
		{"--upto without a value", []string{"a", "--upto"}, nil, false, -1, "--upto requires an index (e.g. 'git sd merge <set> --upto 1')"},
		{"--upto not a number", []string{"a", "--upto", "x"}, nil, false, -1, "invalid --upto index 'x' (must be a non-negative integer)"},
		{"--upto negative", []string{"a", "--upto", "-1"}, nil, false, -1, "invalid --upto index '-1' (must be a non-negative integer)"},
		{"--all with --upto", []string{"--all", "--upto", "0"}, nil, false, -1, "--upto cannot be combined with --all (it limits a single set's prefix)"},
		{"--all with a name", []string{"--all", "a"}, nil, false, -1, "--all cannot be combined with set names"},
		{"--upto with two sets", []string{"a", "b", "--upto", "0"}, nil, false, -1, "--upto limits a single set; give exactly one set name"},
	}
	for _, c := range cases {
		got, err := parseMergeArgs(c.args)
		if c.wantErr != "" {
			if err == nil || err.Error() != c.wantErr {
				t.Errorf("%s: err = %v, want %q", c.name, err, c.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: unexpected error %v", c.name, err)
			continue
		}
		if !slices.Equal(got.names, c.wantNames) || got.all != c.wantAll || got.upto != c.wantUpto {
			t.Errorf("%s: got %+v, want names=%v all=%v upto=%d", c.name, got, c.wantNames, c.wantAll, c.wantUpto)
		}
	}
}
