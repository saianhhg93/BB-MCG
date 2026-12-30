// One-click updater for an installed BB MCG server. The database and docker/.env are kept.
//
// Order: pull the code, build the new images while the old server still runs, back up the database,
// apply pending migrations, apply fix seeds, recreate the server, then check that it stays up.
// A failure stops the run at that step, and running the tool again continues from there.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"mcgame-server/internal/deploytool"
)

const defaultWindowsDir = `D:\BBMCG`

type options struct {
	dir                string
	updateAssets       bool
	gdriveURL          string
	mediafireURL       string
	githubURL          string
	pat                string
	skipDocker         bool
	skipSeeds          bool
	skipBackup         bool
	dryRunSeeds        bool
	seedsOnly          bool
	baselineSeeds      bool
	baselineMigrations string
	noPause            bool
	h5Source           string
	skipH5             bool
}

func main() {
	opts := parseFlags()
	err := run(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\n[LOI] %v\n", err)
	}
	if !opts.noPause && deploytool.OwnsConsole() {
		fmt.Print("\nNhan Enter de dong cua so...")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
	if err != nil {
		os.Exit(1)
	}
}

func parseFlags() options {
	var o options
	flag.StringVar(&o.dir, "dir", "", "Thu muc cai dat BB MCG (mac dinh tu tim)")
	flag.BoolVar(&o.updateAssets, "UpdateAssets", false, "Tai va giai nen lai bb-mcg-assets.zip")
	flag.StringVar(&o.gdriveURL, "gdrive", "", "Ghi de link Google Drive assets")
	flag.StringVar(&o.mediafireURL, "mediafire", "", "Ghi de link MediaFire assets")
	flag.StringVar(&o.githubURL, "github-release", "", "Ghi de link GitHub Releases assets")
	flag.StringVar(&o.pat, "pat", "", "GitHub PAT neu Release la Private")
	flag.BoolVar(&o.skipDocker, "skip-docker", false, "Cap nhat code va database nhung khong build, khong khoi dong lai server")
	flag.BoolVar(&o.skipSeeds, "skip-seeds", false, "Bo qua buoc tu dong ap seed zzz_fix*.sql")
	flag.BoolVar(&o.skipBackup, "skip-backup", false, "Khong sao luu database truoc khi cap nhat")
	flag.BoolVar(&o.dryRunSeeds, "dry-run-seeds", false, "Chi liet ke seed zzz_fix*.sql se chay/bo qua, khong ghi DB")
	flag.BoolVar(&o.seedsOnly, "seeds-only", false, "Chi ap cac seed zzz_fix*.sql con thieu, khong tai code, khong build")
	flag.BoolVar(&o.baselineSeeds, "baseline-seeds", false, "Danh dau toan bo seed apply vao public.applied_fix_seeds ma khong thuc thi")
	flag.StringVar(&o.baselineMigrations, "baseline-migrations", "", "Danh dau da ap moi migration toi phien ban nay ma khong thuc thi")
	flag.StringVar(&o.h5Source, "h5-source", "", "Nguon tai hinh H5 con thieu (mac dinh H5_ASSETS_SOURCE trong docker/.env)")
	flag.BoolVar(&o.skipH5, "skip-h5-assets", false, "Cap nhat server du con thieu hinh H5")
	flag.BoolVar(&o.noPause, "no-pause", false, "Khong cho nhan Enter khi ket thuc")
	flag.Parse()
	return o
}

func run(o options) error {
	ctx := context.Background()
	root, err := resolveRoot(o.dir)
	if err != nil {
		return err
	}
	fmt.Printf("=== CAP NHAT BB MCG: %s ===\n", root)

	for _, tool := range []string{"git", "docker"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("may nay chua cai %s", tool)
		}
	}
	if err := exec.Command("docker", "info").Run(); err != nil {
		return errors.New("Docker chua chay; hay mo Docker Desktop, cho den khi bao Running roi chay lai")
	}
	if err := deploytool.CheckStackOwner(ctx, nil, root, "supabase-db"); err != nil {
		return err
	}

	env := readEnv(root)
	db := deploytool.DBBootstrapOptions{
		RepoRoot: root,
		DBName:   env["POSTGRES_DB"],
		Logf:     func(f string, a ...any) { fmt.Printf("[DB] "+f+"\n", a...) },
	}
	if o.dryRunSeeds || o.seedsOnly || o.baselineSeeds || o.baselineMigrations != "" {
		return runMaintenance(ctx, o, db)
	}
	if _, err := os.Stat(filepath.Join(root, "docker", ".env")); err != nil {
		return errors.New("khong thay docker/.env; hay chay bb-install.exe de cai dat truoc")
	}

	fmt.Println("\n[1/7] Tai ban moi tu GitHub...")
	sync := deploytool.GitSync{Root: root, Logf: func(f string, a ...any) { fmt.Printf(f+"\n", a...) }}
	before, after, err := sync.Pull(ctx)
	if err != nil {
		return err
	}
	if before == after {
		fmt.Printf("[OK] Ma nguon da la ban moi nhat (%s).\n", after)
	} else {
		fmt.Printf("[OK] %s -> %s\n", before, after)
	}

	fmt.Println("\n[2/7] Kiem tra tai nguyen game...")
	if err := prepareFrontend(ctx, root, env, o); err != nil {
		return err
	}
	if err := updateH5Assets(ctx, root, env, o); err != nil {
		return err
	}

	if o.skipDocker {
		fmt.Println("\n[3/7] Bo qua build (-skip-docker).")
	} else {
		hardened, err := deploytool.HardenEnv(root)
		if err != nil {
			return fmt.Errorf("khong cap nhat duoc khoa bi mat trong docker/.env: %w", err)
		}
		if len(hardened) > 0 {
			fmt.Printf("\n[BAO MAT] Da thay gia tri mac dinh trong docker/.env: %s\n", strings.Join(hardened, ", "))
		}
		fmt.Println("\n[3/7] Build ban moi (server cu van dang chay)...")
		if err := compose(root, "build", "mcgame-server", "dashboard"); err != nil {
			return fmt.Errorf("build that bai, server cu khong bi dong toi: %w", err)
		}
	}
	if err := compose(root, "up", "-d", "--wait", "db"); err != nil {
		return fmt.Errorf("khong khoi dong duoc database: %w", err)
	}

	backup := ""
	if o.skipBackup {
		fmt.Println("\n[4/7] Bo qua sao luu (-skip-backup).")
	} else {
		fmt.Println("\n[4/7] Sao luu database...")
		if backup, err = deploytool.BackupDatabase(ctx, db, time.Now()); err != nil {
			return fmt.Errorf("sao luu that bai, chua thay doi database: %w", err)
		}
		fmt.Printf("[OK] %s\n", backup)
	}

	if err := updateDatabase(ctx, o, db); err != nil {
		return withBackup(err, backup)
	}
	publishClientData(ctx, db)
	if o.skipDocker {
		fmt.Println("\n[7/7] Khong khoi dong lai server (-skip-docker).")
		return nil
	}

	fmt.Println("\n[7/7] Khoi dong lai server...")
	if err := compose(root, "up", "-d", "--force-recreate", "mcgame-server", "rtmp-edge"); err != nil {
		return withBackup(fmt.Errorf("khoi dong lai that bai: %w", err), backup)
	}
	if err := compose(root, "up", "-d"); err != nil {
		return withBackup(fmt.Errorf("khoi dong cac dich vu con lai that bai: %w", err), backup)
	}
	fmt.Println("Dang kiem tra server...")
	if err := deploytool.WaitServerStable(ctx, nil, 15*time.Second, 90*time.Second, 2*time.Second); err != nil {
		return withBackup(err, backup)
	}
	fmt.Printf("\n[HOAN TAT] Server dang chay ban %s.\n", after)
	if admins, err := deploytool.CountDashboardAdmins(ctx, db); err == nil && admins == "0" {
		fmt.Println("[CHU Y] Dashboard chua co tai khoan quan tri nao: chay bb-admin.exe de tao.")
	}
	return nil
}

func resolveRoot(dir string) (string, error) {
	if strings.TrimSpace(dir) != "" {
		if root, ok := deploytool.FindInstallRoot(dir); ok {
			return root, nil
		}
		return "", fmt.Errorf("%s khong phai thu muc cai dat BB MCG", dir)
	}
	cwd, _ := os.Getwd()
	starts := []string{cwd}
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	if runtime.GOOS == "windows" {
		starts = append(starts, defaultWindowsDir)
	}
	if root, ok := deploytool.FindInstallRoot(starts...); ok {
		return root, nil
	}
	return "", errors.New("khong tim thay thu muc cai dat; hay dat bb-update vao thu muc cai dat hoac them -dir <duong dan>")
}

func readEnv(root string) map[string]string {
	env, _ := deploytool.ReadEnvMap(filepath.Join(root, "docker", ".env"))
	if env == nil {
		env = map[string]string{}
	}
	return env
}

func compose(root string, args ...string) error {
	full := append([]string{"compose",
		"--env-file", filepath.Join(root, "docker", ".env"),
		"-f", filepath.Join(root, "docker", "docker-compose.yml"),
	}, args...)
	cmd := exec.Command("docker", full...)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func withBackup(err error, backup string) error {
	if backup == "" {
		return err
	}
	return fmt.Errorf("%w\nBan sao luu truoc khi cap nhat: %s", err, backup)
}
