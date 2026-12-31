// One-click BB MCG server installer for Windows with Google Drive -> MediaFire -> GitHub Releases asset fallback.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"net/url"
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
	repoURL := flag.String("repo", "", "URL GitHub Repo")
	publicHost := flag.String("host", "127.0.0.1", "IP hoac Domain cong khai cua server")
	httpPort := flag.String("http-port", "8888", "Cong HTTP Web/H5")
	rtmpPort := flag.String("rtmp-port", "1935", "Cong RTMP Game")
	dashPort := flag.String("dashboard-port", "3000", "Cong Admin Dashboard")
	gdriveURL := flag.String("gdrive", "", "Link Google Drive bb-mcg-assets.zip (uu tien 1)")
	mfURL := flag.String("mediafire", "", "Link MediaFire bb-mcg-assets.zip (uu tien 2)")
	ghURL := flag.String("github-release", "", "Link GitHub Release bb-mcg-assets.zip (uu tien 3)")
	pat := flag.String("pat", "", "GitHub PAT neu repo/release la Private")
	nonInteractive := flag.Bool("non-interactive", false, "Khong hoi nhap tu ban phim")
	h5Source := flag.String("h5-source", "", "Nguon tai hinh H5 (mac dinh H5_ASSETS_SOURCE trong docker/.env)")
	skipDocker := flag.Bool("skip-docker", false, "Bo qua buoc chay docker compose")
	flag.Parse()

	if err := checkPrereqs(*skipDocker); err != nil {
		return err
	}

	absDir, err := filepath.Abs(*targetDir)
	if err != nil {
		return err
	}
	reader := bufio.NewReader(os.Stdin)

	if _, err := os.Stat(filepath.Join(absDir, ".git")); os.IsNotExist(err) {
		rURL := strings.TrimSpace(*repoURL)
		if rURL == "" && !*nonInteractive {
			rURL = promptLine(reader, "Nhap link GitHub Repo (bo trong neu da co ma nguon)", "")
		}
		if rURL != "" {
			if err := cloneRepo(rURL, strings.TrimSpace(*pat), absDir); err != nil {
				return err
			}
		}
	}

	envPath := filepath.Join(absDir, "docker", ".env")
	examplePath := filepath.Join(absDir, "docker", ".env.example")
	existingEnv, _ := deploytool.ReadEnvMap(envPath)
	if existingEnv == nil {
		existingEnv = map[string]string{}
	}

	hostVal := firstNonEmpty(*publicHost, existingEnv["SERVER_PUBLIC_HOST"], "127.0.0.1")
	httpVal := firstNonEmpty(*httpPort, existingEnv["WEB_HTTP_PORT"], "8888")
	rtmpVal := firstNonEmpty(*rtmpPort, existingEnv["RTMP_PORT"], "1935")
	dashVal := firstNonEmpty(*dashPort, existingEnv["DASHBOARD_PORT"], "3000")
	gdVal := firstNonEmpty(*gdriveURL, existingEnv["ASSETS_GDRIVE_URL"], "")
	mfVal := firstNonEmpty(*mfURL, existingEnv["ASSETS_MEDIAFIRE_URL"], "")
	ghVal := firstNonEmpty(*ghURL, existingEnv["ASSETS_GITHUB_RELEASE_URL"], "")
	repoVal := firstNonEmpty(*repoURL, existingEnv["GITHUB_REPO_URL"], "")

	if !*nonInteractive {
		hostVal = promptLine(reader, "IP/Domain cong khai (SERVER_PUBLIC_HOST)", hostVal)
		httpVal = promptLine(reader, "Cong HTTP Web/H5 (WEB_HTTP_PORT)", httpVal)
		rtmpVal = promptLine(reader, "Cong RTMP Game (RTMP_PORT)", rtmpVal)
		dashVal = promptLine(reader, "Cong Admin Dashboard (DASHBOARD_PORT)", dashVal)
		gdVal = promptLine(reader, "Link Google Drive assets (uu tien 1, co the bo trong)", gdVal)
		mfVal = promptLine(reader, "Link MediaFire assets (uu tien 2, co the bo trong)", mfVal)
		ghVal = promptLine(reader, "Link GitHub Releases assets (uu tien 3, co the bo trong)", ghVal)
	}

	overrides := map[string]string{
		"SERVER_NAME":               "BB MCG",
		"SERVER_PUBLIC_HOST":        hostVal,
		"WEB_HTTP_PORT":             httpVal,
		"RTMP_PORT":                 rtmpVal,
		"DASHBOARD_PORT":            dashVal,
		"ADMIN_DASHBOARD_PORT":      dashVal,
		"SUPABASE_PUBLIC_URL":       "http://" + hostVal + ":8000",
		"API_EXTERNAL_URL":          "http://" + hostVal + ":8000/auth/v1",
		"GITHUB_REPO_URL":           repoVal,
		"ASSETS_GDRIVE_URL":         gdVal,
		"ASSETS_MEDIAFIRE_URL":      mfVal,
		"ASSETS_GITHUB_RELEASE_URL": ghVal,
	}
	created, err := deploytool.EnsureEnvFromExample(examplePath, envPath, overrides)
	if err != nil {
		return fmt.Errorf("khong tao duoc docker/.env: %w", err)
	}
	if created {
		fmt.Printf("[OK] Da tao moi %s\n", envPath)
	} else {
		fmt.Printf("[OK] Da cap nhat %s\n", envPath)
	}

	hardened, err := deploytool.HardenEnv(absDir)
	if err != nil {
		return fmt.Errorf("khong tao duoc khoa bi mat rieng cho server: %w", err)
	}
	if len(hardened) > 0 {
		fmt.Printf("[OK] Da tao %d khoa bi mat rieng cho server nay.\n", len(hardened))
	}

	if needsAssets(absDir) {
		tmpZip := filepath.Join(absDir, "temp", "bb-mcg-assets.zip")
		src, err := deploytool.DownloadAssetsWithFallback(context.Background(), deploytool.DownloadOptions{
			GoogleDriveURL:   gdVal,
			MediaFireURL:     mfVal,
			GitHubReleaseURL: ghVal,
			GitHubPAT:        strings.TrimSpace(*pat),
			DestZipPath:      tmpZip,
			Logf:             func(f string, a ...any) { fmt.Printf("[ASSETS] "+f+"\n", a...) },
		})
		if err != nil {
			return err
		}
		fmt.Printf("[ASSETS] Dang giai nen tai nguyen tu %s vao frontend/...\n", src)
		if err := deploytool.ExtractZipSafe(tmpZip, filepath.Join(absDir, "frontend")); err != nil {
			return err
		}
		_ = os.Remove(tmpZip)
		fmt.Println("[OK] Da giai nen xong bb-mcg-assets.zip va xoa file tam.")
	} else {
		fmt.Println("[OK] Tai nguyen frontend/s/res da ton tai, bo qua buoc tai assets.")
	}

	if rendered, rErr := deploytool.RenderConfigXML(absDir, overrides); rErr != nil {
		return fmt.Errorf("khong sinh duoc config.xml: %w", rErr)
	} else if rendered {
		fmt.Println("[OK] Da sinh frontend/s/sv/profile/config.xml tu config.xml.template.")
	}

	if _, err := deploytool.InstallClientExtension(absDir); err != nil {
		fmt.Printf("[CANH BAO] Chua cai duoc nut Bao ve vao game: %v\n", err)
	}

	installedEnv, _ := deploytool.ReadEnvMap(envPath)
	h5Res, h5Err := deploytool.UpdateH5Assets(context.Background(), absDir, installedEnv, *h5Source,
		func(f string, a ...any) { fmt.Printf("[H5] "+f+"\n", a...) })
	if h5Err != nil {
		fmt.Printf("[CANH BAO] Chua du hinh cho ban H5: %v\nBan Flash khong bi anh huong. Chay bb-assets -download de tai tiep.\n", h5Err)
	} else {
		fmt.Printf("[OK] Du %d hinh H5.\n", h5Res.Total)
	}

	if *skipDocker {
		fmt.Println("[OK] Da bo qua Docker Compose (--skip-docker).")
		return nil
	}

	composeFile := filepath.Join(absDir, "docker", "docker-compose.yml")
	if err := runCmd(absDir, "docker", "compose", "--env-file", envPath, "-f", composeFile, "up", "-d", "db"); err != nil {
		return fmt.Errorf("khoi dong container supabase-db that bai: %w", err)
	}

	envValues, _ := deploytool.ReadEnvMap(envPath)
	dbName := firstNonEmpty(envValues["POSTGRES_DB"], "postgres")
	dbStats, err := deploytool.BootstrapDatabase(context.Background(), deploytool.DBBootstrapOptions{
		RepoRoot:      absDir,
		ContainerName: "supabase-db",
		DBUser:        "postgres",
		DBName:        dbName,
		Logf:          func(f string, a ...any) { fmt.Printf("[DB] "+f+"\n", a...) },
	})
	if err != nil {
		return fmt.Errorf("khoi tao database that bai: %w", err)
	}
	fmt.Printf("[OK] Database san sang (migrations: +%d/%d, seeds: +%d/%d, public.list_gateway_config() OK).\n",
		dbStats.MigrationsApplied, dbStats.MigrationsTotal, dbStats.SeedsApplied, dbStats.SeedsTotal)

	if err := runCmd(absDir, "docker", "compose", "--env-file", envPath, "-f", composeFile, "up", "-d", "--build"); err != nil {
		return fmt.Errorf("docker compose up that bai: %w", err)
	}
	fmt.Printf("\n[HOAN TAT] BB MCG da khoi dong! Web: http://%s:%s | H5: http://%s:%s/h5/ | Admin: http://%s:%s\n",
		hostVal, httpVal, hostVal, httpVal, hostVal, dashVal)
	fmt.Println("Tao tai khoan quan tri dashboard: chay bb-admin.exe")
	return nil
}

func checkPrereqs(skipDocker bool) error {
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("chua cai dat git tren may")
	}
	if !skipDocker {
		if _, err := exec.LookPath("docker"); err != nil {
			return fmt.Errorf("chua cai dat docker CLI tren may")
		}
	}
	return nil
}

func needsAssets(root string) bool {
	resDir := filepath.Join(root, "frontend", "s", "res")
	entries, err := os.ReadDir(resDir)
	return err != nil || len(entries) == 0
}

func cloneRepo(repoURL, pat, targetDir string) error {
	cloneURL := repoURL
	if pat != "" && strings.HasPrefix(repoURL, "https://") {
		if parsed, err := url.Parse(repoURL); err == nil {
			parsed.User = url.UserPassword("x-access-token", pat)
			cloneURL = parsed.String()
		}
	}
	if err := os.MkdirAll(filepath.Dir(targetDir), 0o755); err != nil {
		return err
	}
	return runCmd(filepath.Dir(targetDir), "git", "clone", cloneURL, targetDir)
}

func promptLine(r *bufio.Reader, label, defVal string) string {
	if defVal != "" {
		fmt.Printf("%s [%s]: ", label, defVal)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, _ := r.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return defVal
	}
	return line
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func runCmd(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
