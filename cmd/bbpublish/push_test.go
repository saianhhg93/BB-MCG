// Tests for the staged-file guard of the publisher.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckStagedRefusesUnsafeFiles(t *testing.T) {
	entry := func(mode, status, path string) string {
		return ":000000 " + mode + " 0 1 " + status + "\x00" + path + "\x00"
	}
	small := func(string) int64 { return 10 }
	cases := []struct {
		name, raw string
		size      func(string) int64
		blocked   bool
	}{
		{"source file", entry("100644", "A", "cmd/a.go"), small, false},
		{"env example", entry("100644", "A", "docker/.env.example"), small, false},
		{"env", entry("100644", "A", "docker/.env"), small, true},
		{"removing env", entry("000000", "D", "docker/.env"), small, false},
		{"key after a good file", entry("100644", "A", "cmd/a.go") + entry("100644", "A", "x/server.key"), small, true},
		{"nested repo", entry("160000", "A", "MCG-Copy"), small, true},
		{"too large", entry("100644", "A", "frontend/x"), func(string) int64 { return maxPushFileBytes + 1 }, true},
		{"nothing staged", "", small, false},
	}
	for _, c := range cases {
		if err := checkStaged(c.raw, c.size); (err != nil) != c.blocked {
			t.Errorf("%s: err=%v, blocked=%v", c.name, err, c.blocked)
		}
	}
}

func TestCommitAndPushReachesRemoteAndStopsOnSecret(t *testing.T) {
	base := t.TempDir()
	remote, work := filepath.Join(base, "remote.git"), filepath.Join(base, "work")
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "--bare", "-b", "main", remote)
	git("init", "-q", "-b", "main", work)
	git("-C", work, "config", "user.name", "t")
	git("-C", work, "config", "user.email", "t@localhost")
	git("-C", work, "remote", "add", "origin", remote)
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(work, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a b.txt")
	if err := commitAndPush(work, "one"); err != nil {
		t.Fatal(err)
	}
	head := git("-C", work, "rev-parse", "HEAD")
	if got := git("-C", remote, "rev-parse", "main"); got != head {
		t.Fatalf("remote %s, local %s", got, head)
	}
	write(".env")
	if err := commitAndPush(work, "two"); err == nil {
		t.Fatal("a secret was pushed")
	}
	if got := git("-C", remote, "rev-parse", "main"); got != head {
		t.Fatal("remote moved after a refused push")
	}
	if staged := git("-C", work, "diff", "--cached", "--name-only"); staged != "" {
		t.Fatalf("still staged: %s", staged)
	}
}
