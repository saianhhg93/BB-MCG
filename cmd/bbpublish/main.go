// One-click publisher: builds the server and the deployment tools, then commits and pushes to GitHub.
//
// What reaches GitHub is decided by .gitignore. The push is refused when the server does not build,
// when GitHub is ahead, or when a secret, an oversized file or a nested repository is staged.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"mcgame-server/internal/deploytool"
)

func main() {
	noPause := flag.Bool("no-pause", false, "Khong cho nhan Enter khi ket thuc")
	err := run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "\n[LOI] %v\n", err)
	}
	if !*noPause && deploytool.OwnsConsole() {
		fmt.Print("\nNhan Enter de dong cua so...")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
	if err != nil {
		os.Exit(1)
	}
}

func run() error {
	message := flag.String("Message", "chore(release): update BB MCG server", "Noi dung commit khi day len GitHub")
	includeAssets := flag.Bool("IncludeAssets", false, "Dong goi bb-mcg-assets.zip vao _output/release/")
	mirror := flag.Bool("Mirror", false, "Tao ban sao ma nguon sach trong _output/repo/")
	flag.Bool("Push", true, "Giu cho lenh cu; mac dinh da tu day len GitHub")
	noPush := flag.Bool("NoPush", false, "Chi build cong cu, khong commit va khong day len GitHub")
	dryRun := flag.Bool("DryRun", false, "Xem truoc cac file se day len ma khong thay doi gi")
	noBuildTools := flag.Bool("NoBuildTools", false, "Bo qua build lai cac cong cu trong _output/tools")
	rootFlag := flag.String("Root", "", "Thu muc goc du an (mac dinh tu tim go.mod)")
	flag.Parse()

	root, err := resolveRepoRoot(*rootFlag)
	if err != nil {
		return err
	}
	fmt.Printf("=== DAY BB MCG LEN GITHUB: %s ===\n", root)
	if *dryRun {
		return previewPush(root)
	}

	fmt.Println("\n[1/4] Kiem tra nhanh va GitHub...")
	if !*noPush {
		if err := checkRemote(root); err != nil {
			return err
		}
	}
	fmt.Println("\n[2/4] Build thu server...")
	if err := buildServer(root); err != nil {
		return err
	}
	fmt.Println("\n[3/4] Dong goi cong cu...")
	if err := packageOutput(root, !*noBuildTools, *mirror, *includeAssets); err != nil {
		return err
	}
	if *noPush {
		fmt.Println("\n[HOAN TAT] Chi build, khong day len GitHub (-NoPush).")
		return nil
	}
	fmt.Println("\n[4/4] Commit va day len GitHub...")
	return commitAndPush(root, *message)
}

func packageOutput(root string, buildTools, mirror, assets bool) error {
	outputDir := filepath.Join(root, "_output")
	toolsOutDir := filepath.Join(outputDir, "tools")
	if err := os.MkdirAll(toolsOutDir, 0o755); err != nil {
		return err
	}
	if buildTools {
		if err := buildAndStageTools(root, toolsOutDir); err != nil {
			return err
		}
	}
	if buildTools {
		launcher := filepath.Join(root, "bin", "MCGameLauncher.exe")
		if err := deploytool.CopyFile(launcher, filepath.Join(root, "client", "MCGameLauncher.exe"), 0o755); err != nil {
			return err
		}
	}
	for _, name := range []string{"caidat.bat", "install_server.sh", "set_endpoint.ps1"} {
		if err := deploytool.CopyFile(filepath.Join(root, "scripts", name), filepath.Join(toolsOutDir, name), 0o755); err != nil {
			return err
		}
	}
	fmt.Printf("[OK] Cong cu nam trong %s\n", toolsOutDir)
	if mirror {
		files, _, err := deploytool.ScanRepoFiles(root, deploytool.MaxRepoFileBytes)
		if err != nil {
			return err
		}
		if err := deploytool.SyncRepoMirror(root, filepath.Join(outputDir, "repo"), files); err != nil {
			return err
		}
	}
	if assets {
		zipPath := filepath.Join(outputDir, "release", "bb-mcg-assets.zip")
		count, size, hashHex, err := deploytool.BuildAssetsZip(root, zipPath, zipPath+".sha256")
		if err != nil {
			return err
		}
		fmt.Printf("[OK] Da tao %s (%d files, %.2f MB, sha256=%s)\n", zipPath, count, float64(size)/(1024*1024), hashHex)
	}
	return nil
}

func resolveRepoRoot(flagRoot string) (string, error) {
	if strings.TrimSpace(flagRoot) != "" {
		return filepath.Abs(flagRoot)
	}
	starts := []string{}
	if cwd, err := os.Getwd(); err == nil {
		starts = append(starts, cwd)
	}
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	if root, ok := deploytool.FindInstallRoot(starts...); ok {
		return root, nil
	}
	return "", fmt.Errorf("khong tim thay thu muc ma nguon BB MCG; hay them -Root <duong dan>")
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
		{name: "bb-assets.exe", pkg: "./cmd/bbassets", goos: "windows"},
		{name: "bb-admin.exe", pkg: "./cmd/bbadmin", goos: "windows"},
		{name: "bb-client.exe", pkg: "./cmd/bbclient", goos: "windows"},
		{name: "MCGameLauncher.exe", pkg: "./cmd/launcher", goos: "windows"},
		{name: "bb-install-linux", pkg: "./cmd/bbinstall", goos: "linux"},
		{name: "bb-update-linux", pkg: "./cmd/bbupdate", goos: "linux"},
		{name: "bb-publish-linux", pkg: "./cmd/bbpublish", goos: "linux"},
		{name: "bb-assets-linux", pkg: "./cmd/bbassets", goos: "linux"},
		{name: "bb-admin-linux", pkg: "./cmd/bbadmin", goos: "linux"},
		{name: "bb-client-linux", pkg: "./cmd/bbclient", goos: "linux"},
	}

	for _, t := range targets {
		binPath := filepath.Join(root, "bin", t.name)
		cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-o", binPath, t.pkg)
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
