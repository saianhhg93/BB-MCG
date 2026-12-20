// Delta updater for BB MCG on Windows preserving database volumes and docker/.env.
package main

import (
	"context"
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
	targetDir := flag.String("dir", ".", "Thu muc cai dat BB MCG")
	updateAssets := flag.Bool("UpdateAssets", false, "Tai va giai nen lai bb-mcg-assets.zip")
	gdriveURL := flag.String("gdrive", "", "Ghi de link Google Drive assets")
	mfURL := flag.String("mediafire", "", "Ghi de link MediaFire assets")
	ghURL := flag.String("github-release", "", "Ghi de link GitHub Releases assets")
	pat := flag.String("pat", "", "GitHub PAT neu Release la Private")
	skipDocker := flag.Bool("skip-docker", false, "Bo qua buoc rebuild Docker Compose")
	dryRunSeeds := flag.Bool("dry-run-seeds", false, "Chi liet ke seed zzz_fix*.sql se chay/bo qua, khong ghi DB")
	skipSeeds := flag.Bool("skip-seeds", false, "Bo qua buoc tu dong ap seed zzz_fix*.sql")
	baselineSeeds := flag.Bool("baseline-seeds", false, "Danh dau toan bo seed apply vao public.applied_fix_seeds ma khong thuc thi")
	flag.Parse()

	absDir, err := filepath.Abs(*targetDir)
	if err != nil {
		return err
	}

	if *dryRunSeeds || *baselineSeeds {
		mode := deploytool.SeedModeDryRun
		if *baselineSeeds {
			mode = deploytool.SeedModeBaseline
		}
		res, seedErr := deploytool.RunAutoFixSeeds(context.Background(), deploytool.SeedRunOptions{
			RepoRoot: absDir,
			Mode:     mode,
			Logf:     func(f string, a ...any) { fmt.Printf("[SEEDS] "+f+"\n", a...) },
		})
		if seedErr != nil {
			return seedErr
		}
		fmt.Printf("[OK] Seed mode=%s: processed=%d skipped=%d mismatch=%d manifest_skipped=%d\n",
			mode, len(res.Applied), len(res.Skipped), len(res.ChecksumMismatch), len(res.ManifestSkipped))
		return nil
	}

	if _, err := os.Stat(filepath.Join(absDir, ".git")); os.IsNotExist(err) {
		return fmt.Errorf("thu muc %s chua phai Git repo; hay chay bb-install.exe de cai dat moi", absDir)
	}

	if err := exec.Command("git", "-C", absDir, "ls-files", "--error-unmatch", "frontend/s/sv/profile/config.xml").Run(); err == nil {
		_ = exec.Command("git", "-C", absDir, "checkout", "--", "frontend/s/sv/profile/config.xml").Run()
	}

	fmt.Println("[1/5] Dang keo code & migration moi nhat tu GitHub...")
	if err := runCmd(absDir, "git", "pull", "--ff-only"); err != nil {
		return fmt.Errorf("git pull that bai: %w", err)
	}

	envPath := filepath.Join(absDir, "docker", ".env")
	envMap, _ := deploytool.ReadEnvMap(envPath)
	if envMap == nil {
		envMap = map[string]string{}
	}

	if rendered, rErr := deploytool.RenderConfigXML(absDir, envMap); rErr != nil {
		return fmt.Errorf("khong sinh duoc config.xml: %w", rErr)
	} else if rendered {
		fmt.Println("[OK] Da sinh frontend/s/sv/profile/config.xml tu config.xml.template.")
	}

	if *updateAssets || needsAssets(absDir) {
		fmt.Println("[2/5] Dang tai va cap nhat bb-mcg-assets.zip (Google Drive -> MediaFire -> GitHub Releases)...")
		tmpZip := filepath.Join(absDir, "temp", "bb-mcg-assets.zip")
		src, err := deploytool.DownloadAssetsWithFallback(context.Background(), deploytool.DownloadOptions{
			GoogleDriveURL:   pickVal(*gdriveURL, envMap["ASSETS_GDRIVE_URL"]),
			MediaFireURL:     pickVal(*mfURL, envMap["ASSETS_MEDIAFIRE_URL"]),
			GitHubReleaseURL: pickVal(*ghURL, envMap["ASSETS_GITHUB_RELEASE_URL"]),
			GitHubPAT:        strings.TrimSpace(*pat),
			DestZipPath:      tmpZip,
			Logf:             func(f string, a ...any) { fmt.Printf("[ASSETS] "+f+"\n", a...) },
		})
		if err != nil {
			return err
		}
		if err := deploytool.ExtractZipSafe(tmpZip, filepath.Join(absDir, "frontend")); err != nil {
			return err
		}
		_ = os.Remove(tmpZip)
		if rendered, rErr := deploytool.RenderConfigXML(absDir, envMap); rErr != nil {
			return fmt.Errorf("khong sinh lai duoc config.xml: %w", rErr)
		} else if rendered {
			fmt.Println("[OK] Da sinh lai frontend/s/sv/profile/config.xml sau khi giai nen assets.")
		}
		fmt.Printf("[OK] Da cap nhat assets tu %s.\n", src)
	} else {
		fmt.Println("[2/5] Assets da co san va khong co co -UpdateAssets, bo qua tai lai.")
	}

	seedApplied := 0
	if *skipSeeds {
		fmt.Println("[3/5] Da bo qua tu dong ap seed (-skip-seeds).")
	} else {
		fmt.Println("[3/5] Dang kiem tra va ap cac seed zzz_fix*.sql an toan...")
		composeFile := filepath.Join(absDir, "docker", "docker-compose.yml")
		if !*skipDocker {
			_ = runCmd(absDir, "docker", "compose", "-f", composeFile, "up", "-d", "db")
		}
		seedRes, seedErr := deploytool.RunAutoFixSeeds(context.Background(), deploytool.SeedRunOptions{
			RepoRoot: absDir,
			Mode:     deploytool.SeedModeApply,
			Logf:     func(f string, a ...any) { fmt.Printf("[SEEDS] "+f+"\n", a...) },
		})
		if seedErr != nil {
			return seedErr
		}
		seedApplied = len(seedRes.Applied)
		fmt.Printf("[OK] Seeds: applied=%d skipped=%d mismatch=%d manifest_skipped=%d\n",
			seedApplied, len(seedRes.Skipped), len(seedRes.ChecksumMismatch), len(seedRes.ManifestSkipped))
	}

	if *skipDocker {
		if seedApplied > 0 {
			fmt.Println("[NOTE] Co seed moi duoc ap; hay restart mcgame-server de nap lai cache du lieu game.")
		}
		fmt.Println("[4/5] Da bo qua Docker rebuild (--skip-docker).")
		return nil
	}

	fmt.Println("[4/5] Dang rebuild mcgame-server, dashboard, rtmp-edge (giu nguyen volume DB)...")
	composeFile := filepath.Join(absDir, "docker", "docker-compose.yml")
	if err := runCmd(absDir, "docker", "compose", "-f", composeFile, "up", "-d", "--build", "mcgame-server", "dashboard", "rtmp-edge"); err != nil {
		return fmt.Errorf("docker compose up that bai: %w", err)
	}

	fmt.Println("[5/5] Cap nhat BB MCG hoan tat! Volume DB va docker/.env duoc giu nguyen.")
	return nil
}

func needsAssets(root string) bool {
	entries, err := os.ReadDir(filepath.Join(root, "frontend", "s", "res"))
	return err != nil || len(entries) == 0
}

func pickVal(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return strings.TrimSpace(b)
}

func runCmd(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
