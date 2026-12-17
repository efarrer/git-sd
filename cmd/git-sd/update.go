package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/efarrer/git-sd/internal/git"
	"github.com/efarrer/git-sd/internal/ui"
)

const (
	latestReleaseAPI = "https://api.github.com/repos/efarrer/git-sd/releases/latest"
	latestReleaseURL = "https://github.com/efarrer/git-sd/releases/latest"
	updateInterval   = 24 * time.Hour
)

// releaseVersion matches a clean release (1.2.3). A dev build, a checkout build
// (a pseudo-version or +dirty) and a pre-release never match, so they are
// never compared with the latest release.
var releaseVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// updateCache is what the daily check remembers, per user (not per repository).
type updateCache struct {
	CheckedAt  time.Time `json:"checked_at"`  // when a check was last started
	Latest     string    `json:"latest"`      // newest release seen, without a leading "v"
	NotifiedAt time.Time `json:"notified_at"` // when the notice was last shown
}

func updateCachePath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "git-sd", "update.json"), nil
}

func readUpdateCache() updateCache {
	var c updateCache
	if p, err := updateCachePath(); err == nil {
		if data, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(data, &c)
		}
	}
	return c
}

func writeUpdateCache(c updateCache) {
	p, err := updateCachePath()
	if err != nil {
		return
	}
	data, err := json.Marshal(c)
	if err != nil || os.MkdirAll(filepath.Dir(p), 0o755) != nil {
		return
	}
	tmp := p + ".tmp"
	if os.WriteFile(tmp, data, 0o644) == nil {
		_ = os.Rename(tmp, p)
	}
}

// newerVersion reports whether a is a later release than b (both "X.Y.Z").
func newerVersion(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	if len(pa) != 3 || len(pb) != 3 {
		return false
	}
	for i := range pa {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			return x > y
		}
	}
	return false
}

// updateAction decides what a command should do about updates: show the notice
// (a newer release is known and it was last shown a day or more ago) and/or
// start a refresh (the last check was a day or more ago).
func updateAction(c updateCache, current string, now time.Time) (notify, refresh bool) {
	if !releaseVersion.MatchString(current) {
		return false, false
	}
	refresh = now.Sub(c.CheckedAt) >= updateInterval
	notify = releaseVersion.MatchString(c.Latest) && newerVersion(c.Latest, current) && now.Sub(c.NotifiedAt) >= updateInterval
	return notify, refresh
}

// showUpdateNotice prints the "new version available" line on stderr, at most
// once a day and only on a terminal, and (if refresh is set) starts a detached
// process to refresh the cache when it is a day old. It never waits for the
// network and never fails the command.
func showUpdateNotice(refresh bool) {
	if os.Getenv("CI") != "" || !ui.StderrIsTerminal() || git.ConfigGetWithDefault("sd.update-check", "true") == "false" {
		return
	}
	now := time.Now()
	c := readUpdateCache()
	notify, stale := updateAction(c, currentVersion(), now)
	if notify {
		line := fmt.Sprintf("A new version of git-sd is available: %s \u2192 %s", currentVersion(), c.Latest)
		if ui.ColorEnabled(git.ConfigGetWithDefault("sd.status.color", ""), os.Getenv, true) {
			line = ui.Colorize(ui.ColorYellow, line)
		}
		fmt.Fprintf(os.Stderr, "\n%s\nRun 'git sd --update' to install it (release notes: %s)\n", line, latestReleaseURL)
		c.NotifiedAt = now
		writeUpdateCache(c)
	}
	if stale && refresh {
		// Mark the check as started now so only one process is spawned a day,
		// whatever the check's outcome.
		c.CheckedAt = now
		writeUpdateCache(c)
		if exe, err := os.Executable(); err == nil {
			_ = exec.Command(exe, "__update-check").Start() // not waited for; stdio is the null device
		}
	}
}

// latestRelease asks GitHub for the newest release and returns its version
// without the leading "v".
func latestRelease() (string, error) {
	client := http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", latestReleaseAPI, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "git-sd")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var rel struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return "", err
	}
	latest := strings.TrimPrefix(rel.TagName, "v")
	if !releaseVersion.MatchString(latest) {
		return "", fmt.Errorf("the latest release tag %q is not a version", rel.TagName)
	}
	return latest, nil
}

// runUpdateCheck is the hidden `git sd __update-check`: ask GitHub for the
// latest release and store it. Any failure is silent; tomorrow's check retries.
func runUpdateCheck() {
	latest, err := latestRelease()
	if err != nil {
		return
	}
	c := readUpdateCache()
	c.Latest = latest
	writeUpdateCache(c)
}
