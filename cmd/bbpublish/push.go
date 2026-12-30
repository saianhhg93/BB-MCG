// Git checks, commit and push of the publisher.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	publishBranch    = "main"
	maxPushFileBytes = int64(95 * 1024 * 1024)
	gitlinkMode      = "160000"
)

func buildServer(root string) error {
	cmd := exec.Command("go", "build", "-o", filepath.Join(root, "bin", "gameserver-linux"), "./cmd/gameserver")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("server khong build duoc, chua day gi len GitHub: %w", err)
	}
	fmt.Println("[OK] Server build duoc.")
	return nil
}

func checkRemote(root string) error {
	branch, err := gitOutput(root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return err
	}
	if branch != publishBranch {
		return fmt.Errorf("dang o nhanh %q, chi day len GitHub tu nhanh %q", branch, publishBranch)
	}
	if err := runGit(root, "fetch", "origin", publishBranch); err != nil {
		return fmt.Errorf("khong ket noi duoc GitHub: %w", err)
	}
	behind, err := gitOutput(root, "rev-list", "--count", "HEAD..origin/"+publishBranch)
	if err != nil {
		return err
	}
	if behind != "0" {
		return fmt.Errorf("GitHub co %s commit ma may nay chua co; hay chay git pull --ff-only truoc", behind)
	}
	fmt.Println("[OK] May nay khong thieu commit nao cua GitHub.")
	return nil
}

func previewPush(root string) error {
	out, err := gitOutput(root, "add", "-A", "--dry-run")
	if err != nil {
		return err
	}
	ahead, err := gitOutput(root, "log", "--oneline", "origin/"+publishBranch+"..HEAD")
	if err != nil {
		return err
	}
	fmt.Printf("\n--- File se commit ---\n%s\n--- Commit chua day ---\n%s\nDRY_RUN_OK\n", out, ahead)
	return nil
}

func commitAndPush(root, msg string) error {
	if err := runGit(root, "add", "-A"); err != nil {
		return err
	}
	staged, err := gitOutput(root, "diff", "--cached", "--raw", "--no-renames", "--no-abbrev", "-z")
	if err != nil {
		return err
	}
	if err := checkStaged(staged, func(path string) int64 {
		info, statErr := os.Stat(filepath.Join(root, filepath.FromSlash(path)))
		if statErr != nil {
			return 0
		}
		return info.Size()
	}); err != nil {
		_ = runGit(root, "reset", "-q")
		return err
	}
	if staged == "" {
		fmt.Println("[OK] Khong co thay doi moi de commit.")
	} else if err := runGit(root, "commit", "-q", "-m", msg); err != nil {
		return err
	}
	if err := runGit(root, "push", "origin", publishBranch); err != nil {
		return fmt.Errorf("day len GitHub that bai: %w", err)
	}
	head, err := gitOutput(root, "rev-parse", "--short", "HEAD")
	if err != nil {
		return err
	}
	fmt.Printf("\n[HOAN TAT] GitHub dang o ban %s. Tren server chi can chay bb-update.\n", head)
	return nil
}

func checkStaged(raw string, size func(path string) int64) error {
	fields := strings.Split(strings.TrimSuffix(raw, "\x00"), "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		meta := strings.Fields(strings.TrimPrefix(fields[i], ":"))
		path := fields[i+1]
		if len(meta) < 5 {
			return fmt.Errorf("khong doc duoc danh sach file: %q", fields[i])
		}
		if meta[4] == "D" {
			continue
		}
		if meta[1] == gitlinkMode {
			return fmt.Errorf("CHAN PUSH: %s la mot repo git khac nam ben trong", path)
		}
		if isSecretFile(path) {
			return fmt.Errorf("CHAN PUSH: %s co the chua mat khau", path)
		}
		if size(path) > maxPushFileBytes {
			return fmt.Errorf("CHAN PUSH: %s qua lon (GitHub gioi han 100 MB)", path)
		}
	}
	return nil
}

func isSecretFile(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	if strings.HasSuffix(base, ".example") {
		return false
	}
	if base == ".env" || strings.HasPrefix(base, ".env.") || strings.HasSuffix(base, ".env") {
		return true
	}
	for _, ext := range []string{".pem", ".key", ".p12", ".pfx", ".dump"} {
		if strings.HasSuffix(base, ext) {
			return true
		}
	}
	return base == "id_rsa" || base == "id_ed25519"
}

func gitOutput(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.Output()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(exitErr.Stderr)))
	}
	return strings.TrimSpace(string(out)), err
}

func runGit(root string, args ...string) error {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
