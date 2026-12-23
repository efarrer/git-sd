package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const releaseDownloadBase = "https://github.com/efarrer/git-sd/releases/download"

// minUpdateVersion is the first release with --update. An older one could not
// update itself again, so --update <version> refuses to install it.
const minUpdateVersion = "0.4.0"

const maxDownload = 200 << 20 // far above a real archive (about 1.5 MB)

// updateTarget parses --update's arguments: none means the latest release
// (""), one is a release version, with or without a leading "v".
func updateTarget(args []string) (string, error) {
	switch len(args) {
	case 0:
		return "", nil
	case 1:
		v := strings.TrimPrefix(args[0], "v")
		if !releaseVersion.MatchString(v) {
			return "", fmt.Errorf("'%s' is not a release version (expected X.Y.Z)", args[0])
		}
		if newerVersion(minUpdateVersion, v) {
			return "", fmt.Errorf("git-sd %s predates --update; the oldest version it can install is %s (use the install script for older releases)", v, minUpdateVersion)
		}
		return v, nil
	default:
		return "", fmt.Errorf("--update takes at most one version, got %d arguments", len(args))
	}
}

// runUpdate is `git sd --update [<version>]`: install the latest release, or
// the given one (older is fine: that is a rollback), over the running binary.
// It trusts the user: it does not check how git-sd was installed, only that
// the directory it lives in is writable.
func runUpdate(args []string) {
	target, err := updateTarget(args)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		exitCleanly(1)
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" || runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		fmt.Printf("Error: there is no prebuilt git-sd for %s/%s\n", runtime.GOOS, runtime.GOARCH)
		exitCleanly(1)
	}
	current := currentVersion()
	if target == "" {
		target, err = latestRelease()
		if err != nil {
			fmt.Printf("Error: could not look up the latest release: %v\n", err)
			exitCleanly(1)
		}
		if current == target {
			fmt.Printf("git-sd %s is already the latest release.\n", target)
			return
		}
	} else if current == target {
		fmt.Printf("git-sd %s is already installed.\n", target)
		return
	}
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil {
		fmt.Printf("Error: could not find the running git-sd: %v\n", err)
		exitCleanly(1)
	}
	archive := fmt.Sprintf("git-sd_%s_%s.tar.gz", runtime.GOOS, runtime.GOARCH)
	if err := installRelease(releaseDownloadBase+"/v"+target, archive, exe); err != nil {
		fmt.Printf("Error: could not install git-sd %s: %v\n", target, err)
		exitCleanly(1)
	}
	fmt.Printf("Updated git-sd %s -> %s. Restart a running 'git sd watch' to use it.\n", current, target)
}

func httpGet(url string) ([]byte, error) {
	client := http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxDownload))
}

// installRelease downloads archive and checksums.txt from base, checks the
// archive's SHA-256, and replaces the file at exe with the git-sd inside it.
// The new binary is written next to exe and renamed over it, so a failure at
// any point leaves the old binary untouched.
func installRelease(base, archive, exe string) error {
	data, err := httpGet(base + "/" + archive)
	if err != nil {
		return err
	}
	sums, err := httpGet(base + "/checksums.txt")
	if err != nil {
		return err
	}
	var want string
	for line := range strings.SplitSeq(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[1] == archive {
			want = f[0]
		}
	}
	if want == "" {
		return fmt.Errorf("no checksum for %s in the release", archive)
	}
	got := sha256.Sum256(data)
	if hex.EncodeToString(got[:]) != want {
		return fmt.Errorf("checksum mismatch for %s: not installing", archive)
	}

	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return fmt.Errorf("%s does not contain git-sd", archive)
		}
		if err != nil {
			return err
		}
		if h.Name == "git-sd" {
			break
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(exe), ".git-sd-update-*")
	if err != nil {
		reason := err
		if pe, ok := err.(*fs.PathError); ok {
			reason = pe.Err
		}
		return fmt.Errorf("cannot write to %s (%v); install git-sd somewhere you can write, or update it with the tool that installed it", filepath.Dir(exe), reason)
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	if _, err := io.Copy(tmp, io.LimitReader(tr, maxDownload)); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), exe)
}
