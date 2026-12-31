// Asset, database and maintenance steps of the updater.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"mcgame-server/internal/deploytool"
)

func updateDatabase(ctx context.Context, o options, db deploytool.DBBootstrapOptions) error {
	fmt.Println("\n[5/7] Cap nhat cau truc database (migration)...")
	stats, err := deploytool.ApplyPendingMigrations(ctx, db)
	if errors.Is(err, deploytool.ErrMigrationHistoryMissing) {
		return fmt.Errorf("%w; can danh dau mot lan bang -baseline-migrations <phien ban cuoi da ap>", err)
	}
	if err != nil {
		return err
	}
	fmt.Printf("[OK] Migration moi: %d, da co: %d, tong: %d.\n", stats.MigrationsApplied, stats.MigrationsSkipped, stats.MigrationsTotal)

	fmt.Println("\n[6/7] Cap nhat du lieu game (seed)...")
	if o.skipSeeds {
		fmt.Println("[OK] Bo qua (-skip-seeds).")
		return nil
	}
	return runSeeds(ctx, db, deploytool.SeedModeApply)
}

func runMaintenance(ctx context.Context, o options, db deploytool.DBBootstrapOptions) error {
	if o.baselineMigrations != "" {
		marked, err := deploytool.BaselineMigrations(ctx, db, o.baselineMigrations)
		if err != nil {
			return err
		}
		fmt.Printf("[OK] Da danh dau %d migration, khong thuc thi SQL.\n", marked)
		return nil
	}
	if o.baselineSeeds {
		return runSeeds(ctx, db, deploytool.SeedModeBaseline)
	}
	if o.seedsOnly && !o.dryRunSeeds {
		return runSeeds(ctx, db, deploytool.SeedModeApply)
	}
	return runSeeds(ctx, db, deploytool.SeedModeDryRun)
}

func runSeeds(ctx context.Context, db deploytool.DBBootstrapOptions, mode deploytool.SeedRunMode) error {
	res, err := deploytool.RunAutoFixSeeds(ctx, deploytool.SeedRunOptions{
		RepoRoot: db.RepoRoot,
		DBName:   db.DBName,
		Mode:     mode,
		Logf:     func(f string, a ...any) { fmt.Printf("[SEEDS] "+f+"\n", a...) },
	})
	if err != nil {
		return err
	}
	fmt.Printf("[OK] Seed (%s): moi=%d da_co=%d lech=%d bo_qua=%d\n",
		mode, len(res.Applied), len(res.Skipped), len(res.ChecksumMismatch), len(res.ManifestSkipped))
	return nil
}

func prepareFrontend(ctx context.Context, root string, env map[string]string, o options) error {
	if o.updateAssets || needsAssets(root) {
		tmpZip := filepath.Join(root, "temp", "bb-mcg-assets.zip")
		src, err := deploytool.DownloadAssetsWithFallback(ctx, deploytool.DownloadOptions{
			GoogleDriveURL:   pickVal(o.gdriveURL, env["ASSETS_GDRIVE_URL"]),
			MediaFireURL:     pickVal(o.mediafireURL, env["ASSETS_MEDIAFIRE_URL"]),
			GitHubReleaseURL: pickVal(o.githubURL, env["ASSETS_GITHUB_RELEASE_URL"]),
			GitHubPAT:        strings.TrimSpace(o.pat),
			DestZipPath:      tmpZip,
			Logf:             func(f string, a ...any) { fmt.Printf("[ASSETS] "+f+"\n", a...) },
		})
		if err != nil {
			return err
		}
		if err := deploytool.ExtractZipSafe(tmpZip, filepath.Join(root, "frontend")); err != nil {
			return err
		}
		_ = os.Remove(tmpZip)
		fmt.Printf("[OK] Da cap nhat tai nguyen tu %s.\n", src)
	}
	if _, err := deploytool.RenderConfigXML(root, env); err != nil {
		return fmt.Errorf("khong sinh duoc config.xml: %w", err)
	}
	fmt.Println("[OK] Tai nguyen san sang.")
	return nil
}

func updateH5Assets(ctx context.Context, root string, env map[string]string, o options) error {
	if o.skipH5 {
		fmt.Println("[OK] Bo qua hinh H5 (-skip-h5-assets).")
		return nil
	}
	res, err := deploytool.UpdateH5Assets(ctx, root, env, o.h5Source, func(f string, a ...any) { fmt.Printf("[H5] "+f+"\n", a...) })
	if err != nil {
		return fmt.Errorf("chua du hinh H5, server cu khong bi dong toi: %w\n"+
			"Chay lai de tai tiep, them -h5-source <http://server-khac> de doi nguon, hoac -skip-h5-assets de cap nhat ma khong cho hinh", err)
	}
	fmt.Printf("[OK] Du %d hinh H5, lan nay tai %d file.\n", res.Total, res.Downloaded)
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

func publishClientData(ctx context.Context, db deploytool.DBBootstrapOptions) {
	if added, err := deploytool.InstallClientExtension(db.RepoRoot); err != nil {
		fmt.Printf("[CHU Y] Chua cai duoc nut Bao ve vao game (server van cap nhat tiep): %v\n", err)
	} else if len(added) > 0 {
		fmt.Println("[OK] Da cai nut Bao ve vao tui do (Flash va H5).")
	}
	res, err := deploytool.PublishClientData(ctx, db, time.Now())
	if err != nil {
		fmt.Printf("[CHU Y] Chua dua duoc vat pham da sua vao game (server van cap nhat tiep): %v\n", err)
		return
	}
	if len(res.Files) > 0 {
		fmt.Printf("[OK] Da dua vat pham da sua vao game: Flash %d dong, H5 %d dong.\n", res.Flash, res.H5)
	}
}
