package main

import (
	"testing"
	"time"
)

func TestUpdateAction(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	cases := []struct {
		name            string
		c               updateCache
		current         string
		notify, refresh bool
	}{
		{"never checked: refresh, nothing to show", updateCache{}, "0.2.0", false, true},
		{"newer known, never shown", updateCache{CheckedAt: now.Add(-time.Hour), Latest: "0.3.0"}, "0.2.0", true, false},
		{"newer known, shown an hour ago", updateCache{CheckedAt: now.Add(-time.Hour), Latest: "0.3.0", NotifiedAt: now.Add(-time.Hour)}, "0.2.0", false, false},
		{"newer known, shown a day ago", updateCache{CheckedAt: now.Add(-time.Hour), Latest: "0.3.0", NotifiedAt: now.Add(-day)}, "0.2.0", true, false},
		{"up to date", updateCache{CheckedAt: now.Add(-time.Hour), Latest: "0.2.0"}, "0.2.0", false, false},
		{"ahead of the latest release", updateCache{CheckedAt: now.Add(-time.Hour), Latest: "0.2.0"}, "0.3.0", false, false},
		{"10 is newer than 9", updateCache{CheckedAt: now.Add(-time.Hour), Latest: "0.10.0"}, "0.9.0", true, false},
		{"stale check refreshes", updateCache{CheckedAt: now.Add(-day), Latest: "0.2.0"}, "0.2.0", false, true},
		{"dev build does nothing", updateCache{Latest: "0.3.0"}, "dev", false, false},
		{"checkout pseudo-version does nothing", updateCache{Latest: "0.3.0"}, "0.2.1-0.20261216223024-ecca7a8b2360", false, false},
		{"dirty build does nothing", updateCache{Latest: "0.3.0"}, "0.2.0+dirty", false, false},
	}
	for _, c := range cases {
		notify, refresh := updateAction(c.c, c.current, now)
		if notify != c.notify || refresh != c.refresh {
			t.Errorf("%s: got notify=%v refresh=%v, want notify=%v refresh=%v", c.name, notify, refresh, c.notify, c.refresh)
		}
	}
}
