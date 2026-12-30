// Git side of the updater: finds the installation and fast-forwards it to the published branch.
//
// Files edited on the server are set aside with git stash only when they block the update, then put
// back. If they clash with the new version, the new version wins and the edits stay in git stash.
package deploytool

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const trackedConfigXML = "frontend/s/sv/profile/config.xml"

type GitSync struct {
	Root   string
	Runner CommandRunner
	Logf   func(format string, args ...any)
}

func FindInstallRoot(starts ...string) (string, bool) {
	for _, start := range starts {
		if strings.TrimSpace(start) == "" {
			continue
		}
		dir, err := filepath.Abs(start)
		if err != nil {
			continue
		}
		for {
			if isInstallRoot(dir) {
				return dir, true
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", false
}

func isInstallRoot(dir string) bool {
	for _, rel := range []string{".git", "docker/docker-compose.yml", "supabase/migrations"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			return false
		}
	}
	return true
}

func (g GitSync) git(ctx context.Context, args ...string) (string, error) {
	runner := g.Runner
	if runner == nil {
		runner = execCommandRunner
	}
	full := append([]string{
		"-C", g.Root,
		"-c", "safe.directory=*",
		"-c", "user.name=bb-update",
		"-c", "user.email=bb-update@localhost",
	}, args...)
	out, err := runner(ctx, nil, "git", full...)
	return strings.TrimSpace(out), err
}

func (g GitSync) Pull(ctx context.Context) (string, string, error) {
	if _, err := g.git(ctx, "ls-files", "--error-unmatch", trackedConfigXML); err == nil {
		_, _ = g.git(ctx, "checkout", "--", trackedConfigXML)
	}
	before, err := g.git(ctx, "rev-parse", "--short", "HEAD")
	if err != nil {
		return "", "", err
	}
	if _, err := g.git(ctx, "fetch", "origin"); err != nil {
		return before, before, fmt.Errorf("khong tai duoc ban moi tu GitHub: %w", err)
	}
	upstream, err := g.git(ctx, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	if err != nil {
		upstream = "origin/main"
	}
	if err := g.fastForward(ctx, upstream); err != nil {
		return before, before, err
	}
	after, err := g.git(ctx, "rev-parse", "--short", "HEAD")
	return before, after, err
}

func (g GitSync) fastForward(ctx context.Context, upstream string) error {
	_, mergeErr := g.git(ctx, "merge", "--ff-only", upstream)
	if mergeErr == nil {
		return nil
	}
	dirty, err := g.git(ctx, "status", "--porcelain", "--untracked-files=no")
	if err != nil || dirty == "" {
		return fmt.Errorf("khong cap nhat duoc ma nguon: %w", mergeErr)
	}
	label := "bb-update " + time.Now().Format("2006-01-02 15:04:05")
	if _, err := g.git(ctx, "stash", "push", "-m", label); err != nil {
		return fmt.Errorf("khong cat tam duoc cac file da sua tren may nay: %w", err)
	}
	if _, err := g.git(ctx, "merge", "--ff-only", upstream); err != nil {
		if _, popErr := g.git(ctx, "stash", "pop"); popErr != nil {
			return fmt.Errorf("khong cap nhat duoc ma nguon: %w; cac file da sua dang nam trong git stash %q", err, label)
		}
		return fmt.Errorf("khong cap nhat duoc ma nguon: %w", err)
	}
	if _, err := g.git(ctx, "stash", "pop"); err != nil {
		if _, err := g.git(ctx, "reset", "--hard", "HEAD"); err != nil {
			return fmt.Errorf("khong dua ma nguon ve ban moi duoc: %w", err)
		}
		logProgress(g.Logf, "[CANH BAO] File da sua tren may nay trung voi ban moi. Da dung ban moi; ban sua cu con trong git stash %q.", label)
		return nil
	}
	logProgress(g.Logf, "[OK] Da giu lai cac file da sua tren may nay.")
	return nil
}
