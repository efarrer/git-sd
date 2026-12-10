package main

import (
	"github.com/efarrer/git-sd/internal/metadata"
	"slices"
	"testing"
)

func TestParseSyncArgs(t *testing.T) {
	known := map[string]bool{"a": true, "b": true, "c": true}
	cases := []struct {
		name    string
		args    []string
		want    []string // nil = every set
		wantErr string
	}{
		{"no arguments is every set", nil, nil, ""},
		{"--all is every set", []string{"--all"}, nil, ""},
		{"one set", []string{"a"}, []string{"a"}, ""},
		{"several sets", []string{"c", "a"}, []string{"a", "c"}, ""},
		{"a repeated name counts once", []string{"a", "a", "b"}, []string{"a", "b"}, ""},
		{"--all with a name", []string{"a", "--all"}, nil, "--all cannot be combined with set names."},
		{"--all first, then a name", []string{"--all", "a"}, nil, "--all cannot be combined with set names."},
		{"an unknown name", []string{"a", "typo"}, nil, "no Stack Set named 'typo'."},
		{"an unknown name alone", []string{"typo"}, nil, "no Stack Set named 'typo'."},
	}
	for _, c := range cases {
		scope, err := parseSyncArgs(c.args, known)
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
		if got := scope.names(); !slices.Equal(got, c.want) {
			t.Errorf("%s: names = %v, want %v", c.name, got, c.want)
		}
		for _, sn := range []string{"a", "b", "c"} {
			if got, want := scope.has(sn), c.want == nil || slices.Contains(c.want, sn); got != want {
				t.Errorf("%s: has(%q) = %v, want %v", c.name, sn, got, want)
			}
		}
	}
}

// A set whose last commit was retired by `rebase` is in neither the commit list
// nor (once dissolved) the set list, but may still have finished branches
// queued for deletion; `git sd sync <set>` must accept it so they get deleted.
func TestKnownStackSetsIncludesSetsWithQueuedBranchDeletions(t *testing.T) {
	m := &metadata.Metadata{
		StackSets: map[string]metadata.StackSetMetadata{"leftover": {}},
		PendingBranchDeletions: []metadata.PendingDeletion{
			{Branch: "gone-commit-1", StackSet: "gone"},
			{Branch: "no-set-commit", StackSet: ""},
		},
	}
	known := knownStackSets(m)
	for _, name := range []string{"leftover", "gone"} {
		if !known[name] {
			t.Errorf("%q should be a known set: %v", name, known)
		}
	}
	if known[""] || known["typo"] || len(known) != 2 {
		t.Errorf("only leftover and gone are known, got %v", known)
	}
}
