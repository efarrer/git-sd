package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// release serves an archive holding a git-sd with the given content and a
// checksums.txt; sumOverride replaces the real checksum when non-empty.
func release(t *testing.T, content, sumOverride string) string {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{Name: "git-sd", Mode: 0o755, Size: int64(len(content))})
	tw.Write([]byte(content))
	tw.Close()
	gz.Close()
	sum := sha256.Sum256(buf.Bytes())
	hexsum := hex.EncodeToString(sum[:])
	if sumOverride != "" {
		hexsum = sumOverride
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/git-sd_linux_amd64.tar.gz", func(w http.ResponseWriter, _ *http.Request) { w.Write(buf.Bytes()) })
	mux.HandleFunc("/checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  git-sd_linux_amd64.tar.gz\n", hexsum)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestInstallReleaseReplacesTheBinary(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "git-sd")
	os.WriteFile(exe, []byte("old"), 0o755)
	if err := installRelease(release(t, "new", ""), "git-sd_linux_amd64.tar.gz", exe); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(exe)
	info, _ := os.Stat(exe)
	if string(got) != "new" || info.Mode().Perm() != 0o755 {
		t.Errorf("exe = %q mode %v, want \"new\" 0755", got, info.Mode().Perm())
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(exe), ".git-sd-update-*")); len(left) != 0 {
		t.Errorf("temp files left behind: %v", left)
	}
}

func TestInstallReleaseRefusesABadChecksumAndKeepsTheOldBinary(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "git-sd")
	os.WriteFile(exe, []byte("old"), 0o755)
	err := installRelease(release(t, "new", strings.Repeat("0", 64)), "git-sd_linux_amd64.tar.gz", exe)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("err = %v, want a checksum mismatch", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "old" {
		t.Errorf("exe = %q, want the old binary untouched", got)
	}
}

func TestUpdateTarget(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
		ok   bool
	}{
		{nil, "", true},
		{[]string{"0.4.0"}, "0.4.0", true},
		{[]string{"v0.4.0"}, "0.4.0", true},
		{[]string{"latest"}, "", false},
		{[]string{"0.3.0"}, "", false},
		{[]string{"v0.1.0"}, "", false},
		{[]string{"0.4.0"}, "0.4.0", true},
		{[]string{"0.4"}, "", false},
		{[]string{"../0.4.0"}, "", false},
		{[]string{"0.4.0", "0.4.1"}, "", false},
	} {
		got, err := updateTarget(tc.args)
		if got != tc.want || (err == nil) != tc.ok {
			t.Errorf("updateTarget(%q) = %q, %v; want %q, ok=%v", tc.args, got, err, tc.want, tc.ok)
		}
	}
}
