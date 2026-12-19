// Packaging and publishing CLI creating _output/{repo,release,tools} and optionally pushing updates to GitHub.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"mcgame-server/internal/deploytool"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "[LOI] %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	message := flag.String("Message", "chore(release): update BB MCG server", "Noi dung commit khi day len GitHub")
	includeAssets := flag.Bool("IncludeAssets", false, "Dong goi lai bb-mcg-assets.zip vao _output/release/")
	push := flag.Bool("Push", false, "Tu dong chay git add/commit/push len GitHub")
	dryRun := flag.Bool("DryRun", false, "Xem truoc danh sach file ma khong ghi _output hay push")
	noBuildTools := flag.Bool("NoBuildTools", false, "Bo qua build lai bb-install/bb-update/bb-publish")
	rootFlag := flag.String("Root", "", "Thu muc goc du an (mac dinh tu tim go.mod)")
	flag.Parse()

	root, err := resolveRepoRoot(*rootFlag)
	if err != nil {
		return err
	}

	files, totalBytes, err := deploytool.ScanRepoFiles(root, deploytool.MaxRepoFileBytes)
	if err != nil {
		return err
	}

	for _, f := range files {
		if f == "docker/.env" || f == ".env" {
			return fmt.Errorf("phat hien file nhay cam %s trong danh sach repo", f)
		}
	}

	zipPath := filepath.Join(root, "_output", "release", "bb-mcg-assets.zip")
	shaPath := filepath.Join(root, "_output", "release", "bb-mcg-assets.zip.sha256")
	needZip := *includeAssets
	if _, sErr := os.Stat(zipPath); os.IsNotExist(sErr) {
		needZip = true
	}

	if *dryRun {
		fmt.Println("=== [DRY-RUN] BB MCG Publish Preview ===")
		fmt.Printf("Repo Root      : %s\n", root)
		fmt.Printf("Repo Clean     : %d files (%.2f MB)\n", len(files), float64(totalBytes)/(1024*1024))
		fmt.Printf("Excluded Secret: docker/.env = AN TOAN (khong co mat)\n")
		fmt.Printf("Output Repo    : %s\n", filepath.Join(root, "_output", "repo"))
		fmt.Printf("Output Tools   : %s\n", filepath.Join(root, "_output", "tools"))
		fmt.Printf("Build AssetsZip: %v (%s)\n", needZip, zipPath)
		fmt.Printf("Git Push       : %v (Message: %q)\n", *push, *message)
		fmt.Println("DRY_RUN_OK")
		return nil
	}

	outputDir := filepath.Join(root, "_output")
	toolsOutDir := filepath.Join(outputDir, "tools")
	repoOutDir := filepath.Join(outputDir, "repo")
	releaseOutDir := filepath.Join(outputDir, "release")
	if err := os.MkdirAll(toolsOutDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(releaseOutDir, 0o755); err != nil {
		return err
	}

	if !*noBuildTools {
		if err := buildAndStageTools(root, toolsOutDir); err != nil {
			return err
		}
	}
	for _, sh := range []string{"install_server.sh", "update_server.sh", "set_endpoint.ps1"} {
		srcSh := filepath.Join(root, "scripts", sh)
		if _, sErr := os.Stat(srcSh); sErr == nil {
			if err := deploytool.CopyFile(srcSh, filepath.Join(toolsOutDir, sh), 0o755); err != nil {
				return err
			}
		}
	}

	fmt.Printf("[OK] Dang dong bo %d file sach vao %s...\n", len(files), repoOutDir)
	if err := deploytool.SyncRepoMirror(root, repoOutDir, files); err != nil {
		return err
	}

	guideSrc := filepath.Join(root, "DEPLOY_GUIDE.md")
	if _, sErr := os.Stat(guideSrc); sErr == nil {
		if err := deploytool.CopyFile(guideSrc, filepath.Join(releaseOutDir, "DEPLOY_GUIDE.md"), 0o644); err != nil {
			return err
		}
	}

	if needZip {
		fmt.Println("[OK] Dang nen bb-mcg-assets.zip vao _output/release/ ...")
		count, size, hashHex, err := deploytool.BuildAssetsZip(root, zipPath, shaPath)
		if err != nil {
			return err
		}
		fmt.Printf("[OK] Da tao %s (%d files, %.2f MB, sha256=%s)\n", zipPath, count, float64(size)/(1024*1024), hashHex)
	} else {
		fmt.Printf("[OK] Giu nguyen %s (dung -IncludeAssets de nen lai).\n", zipPath)
	}

	if *push {
		if err := gitCommitAndPush(root, *message); err != nil {
			return err
		}
	}

	return nil
}

func resolveRepoRoot(flagRoot string) (string, error) {
	if strings.TrimSpace(flagRoot) != "" {
		return filepath.Abs(flagRoot)
	}
	cur, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, sErr := os.Stat(filepath.Join(cur, "go.mod")); sErr == nil {
			return cur, nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", fmt.Errorf("khong tim thay go.mod tu thu muc hien tai")
		}
		cur = parent
	}
}

func buildAndStageTools(root, toolsOutDir string) error {
	selfExe, _ := os.Executable()
	selfAbs, _ := filepath.Abs(selfExe)

	targets := []struct {
		name string
		pkg  string
		goos string
	}{
		{name: "bb-install.exe", pkg: "./cmd/bbinstall", goos: "windows"},
		{name: "bb-update.exe", pkg: "./cmd/bbupdate", goos: "windows"},
		{name: "bb-publish.exe", pkg: "./cmd/bbpublish", goos: "windows"},
		{name: "MCGameLauncher.exe", pkg: "./cmd/launcher", goos: "windows"},
		{name: "bb-install-linux", pkg: "./cmd/bbinstall", goos: "linux"},
		{name: "bb-update-linux", pkg: "./cmd/bbupdate", goos: "linux"},
		{name: "bb-publish-linux", pkg: "./cmd/bbpublish", goos: "linux"},
	}

	for _, t := range targets {
		binPath := filepath.Join(root, "bin", t.name)
		cmd := exec.Command("go", "build", "-o", binPath, t.pkg)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOOS="+t.goos, "GOARCH=amd64")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("build %s that bai: %w", t.name, err)
		}

		dstPath := filepath.Join(toolsOutDir, t.name)
		dstAbs, _ := filepath.Abs(dstPath)
		if strings.EqualFold(selfAbs, dstAbs) {
			continue
		}
		if err := deploytool.CopyFile(binPath, dstPath, 0o755); err != nil {
			return fmt.Errorf("copy %s sang _output/tools that bai: %w", t.name, err)
		}
	}
	return nil
}

func gitCommitAndPush(root, msg string) error {
	if err := runGit(root, "add", "-A"); err != nil {
		return err
	}
	stagedOut, err := exec.Command("git", "-C", root, "diff", "--cached", "--name-only").Output()
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(stagedOut), "\n") {
		norm := strings.TrimSpace(strings.ReplaceAll(line, "\r", ""))
		if norm == "docker/.env" || norm == ".env" {
			return fmt.Errorf("CHAN PUSH: phat hien %s nam trong git staged", norm)
		}
	}
	if len(strings.TrimSpace(string(stagedOut))) == 0 {
		fmt.Println("[OK] Khong co thay doi moi de commit.")
	} else {
		if err := runGit(root, "commit", "-m", msg); err != nil {
			return err
		}
	}
	return runGit(root, "push")
}

func runGit(root string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
