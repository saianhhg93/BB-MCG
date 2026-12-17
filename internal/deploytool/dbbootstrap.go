// Database readiness wait, ordered migration/seed runner, and gateway RPC verification for installers.
package deploytool

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type CommandRunner func(ctx context.Context, stdin io.Reader, name string, args ...string) (string, error)

type DBBootstrapOptions struct {
	RepoRoot      string
	ContainerName string
	DBUser        string
	DBName        string
	ReadyTimeout  time.Duration
	PollInterval  time.Duration
	Runner        CommandRunner
	Logf          func(format string, args ...any)
}

type DBBootstrapStats struct {
	MigrationsTotal   int
	MigrationsApplied int
	MigrationsSkipped int
	SeedsTotal        int
	SeedsApplied      int
	SeedsSkipped      int
}

const trackingSchemaSQL = `CREATE SCHEMA IF NOT EXISTS supabase_migrations;
CREATE TABLE IF NOT EXISTS supabase_migrations.schema_migrations (
    version text NOT NULL PRIMARY KEY,
    statements text[],
    name text
);
CREATE TABLE IF NOT EXISTS supabase_migrations.seed_files (
    path text NOT NULL PRIMARY KEY,
    hash text NOT NULL
);`

func normalizeDBBootstrapOptions(opts DBBootstrapOptions) DBBootstrapOptions {
	if strings.TrimSpace(opts.ContainerName) == "" {
		opts.ContainerName = "supabase-db"
	}
	if strings.TrimSpace(opts.DBUser) == "" {
		opts.DBUser = "postgres"
	}
	if strings.TrimSpace(opts.DBName) == "" {
		opts.DBName = "postgres"
	}
	if opts.ReadyTimeout <= 0 {
		opts.ReadyTimeout = 3 * time.Minute
	}
	if opts.PollInterval <= 0 {
		opts.PollInterval = 2 * time.Second
	}
	if opts.Runner == nil {
		opts.Runner = execCommandRunner
	}
	return opts
}

func execCommandRunner(ctx context.Context, stdin io.Reader, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = stdin
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	outStr := stdout.String()
	errStr := strings.TrimSpace(stderr.String())
	if err != nil {
		detail := errStr
		if detail == "" {
			detail = strings.TrimSpace(outStr)
		}
		if detail != "" {
			return outStr, fmt.Errorf("%w: %s", err, detail)
		}
		return outStr, err
	}
	return outStr, nil
}

func ListSortedSQLFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(strings.ToLower(name), ".sql") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	paths := make([]string, 0, len(names))
	for _, name := range names {
		paths = append(paths, filepath.Join(dir, name))
	}
	return paths, nil
}

func ParseMigrationIdentity(filename string) (string, string) {
	base := filepath.Base(filename)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	idx := strings.IndexByte(stem, '_')
	if idx <= 0 || idx >= len(stem)-1 {
		return stem, stem
	}
	return stem[:idx], stem[idx+1:]
}

func WaitForPostgresReady(ctx context.Context, opts DBBootstrapOptions) error {
	opts = normalizeDBBootstrapOptions(opts)
	deadline := time.Now().Add(opts.ReadyTimeout)
	var lastErr error

	logProgress(opts.Logf, "Dang cho container %s san sang (pg_isready)...", opts.ContainerName)
	for {
		_, err := opts.Runner(
			ctx,
			nil,
			"docker",
			"exec",
			opts.ContainerName,
			"pg_isready",
			"-U", opts.DBUser,
			"-h", "localhost",
			"-d", opts.DBName,
		)
		if err == nil {
			out, qErr := runPSQLQuery(ctx, opts, "SELECT 1")
			if qErr == nil && strings.TrimSpace(out) == "1" {
				logProgress(opts.Logf, "Container %s da san sang nhan ket noi.", opts.ContainerName)
				return nil
			}
			if qErr != nil {
				lastErr = qErr
			} else {
				lastErr = fmt.Errorf("psql SELECT 1 tra ve %q", strings.TrimSpace(out))
			}
		} else {
			lastErr = err
		}

		if time.Now().After(deadline) {
			return fmt.Errorf("het thoi gian cho %s san sang sau %s: %w", opts.ContainerName, opts.ReadyTimeout, lastErr)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(opts.PollInterval):
		}
	}
}

func VerifyGatewayConfigFunction(ctx context.Context, opts DBBootstrapOptions) error {
	opts = normalizeDBBootstrapOptions(opts)
	out, err := runPSQLQuery(
		ctx,
		opts,
		"SELECT CASE WHEN to_regprocedure('public.list_gateway_config()') IS NOT NULL THEN 'ok' ELSE 'missing' END",
	)
	if err != nil {
		return fmt.Errorf("kiem tra ham public.list_gateway_config() that bai: %w", err)
	}
	if strings.TrimSpace(out) != "ok" {
		return fmt.Errorf("ham public.list_gateway_config() chua ton tai trong database (ket qua=%q)", strings.TrimSpace(out))
	}
	return nil
}

func BootstrapDatabase(ctx context.Context, opts DBBootstrapOptions) (DBBootstrapStats, error) {
	var stats DBBootstrapStats
	opts = normalizeDBBootstrapOptions(opts)
	if strings.TrimSpace(opts.RepoRoot) == "" {
		return stats, errors.New("repo root is required for database bootstrap")
	}

	if err := WaitForPostgresReady(ctx, opts); err != nil {
		return stats, err
	}

	if err := runPSQLInput(ctx, opts, false, strings.NewReader(trackingSchemaSQL)); err != nil {
		return stats, fmt.Errorf("khong tao duoc bang theo doi migration/seed: %w", err)
	}

	appliedMigrations, err := queryStringSet(ctx, opts, "SELECT version FROM supabase_migrations.schema_migrations")
	if err != nil {
		return stats, fmt.Errorf("khong doc duoc lich su migration: %w", err)
	}

	migrationsDir := filepath.Join(opts.RepoRoot, "supabase", "migrations")
	migrationFiles, err := ListSortedSQLFiles(migrationsDir)
	if err != nil {
		return stats, fmt.Errorf("khong doc duoc thu muc %s: %w", migrationsDir, err)
	}
	if len(migrationFiles) == 0 {
		return stats, fmt.Errorf("khong tim thay tep migration nao trong %s", migrationsDir)
	}
	stats.MigrationsTotal = len(migrationFiles)

	skipMigrations := false
	if len(appliedMigrations) == 0 {
		existsOut, err := runPSQLQuery(ctx, opts, "SELECT CASE WHEN to_regclass('data.data_tbl_achievement') IS NOT NULL THEN 'yes' ELSE 'no' END")
		if err != nil {
			return stats, fmt.Errorf("khong kiem tra duoc trang thai schema hien co: %w", err)
		}
		if strings.TrimSpace(existsOut) == "yes" {
			if vErr := VerifyGatewayConfigFunction(ctx, opts); vErr != nil {
				return stats, fmt.Errorf("database da co bang nhung thieu lich su migration va %w; hay reset database truoc", vErr)
			}
			logProgress(opts.Logf, "Database da duoc migrate truoc do (chua ghi lich su), bo qua %d migration.", len(migrationFiles))
			stats.MigrationsSkipped = len(migrationFiles)
			skipMigrations = true
		}
	}

	if !skipMigrations {
		for _, migPath := range migrationFiles {
			base := filepath.Base(migPath)
			version, name := ParseMigrationIdentity(base)
			if appliedMigrations[version] {
				stats.MigrationsSkipped++
				continue
			}
			logProgress(opts.Logf, "Dang chay migration %s...", base)
			if err := runPSQLFile(ctx, opts, true, migPath); err != nil {
				return stats, fmt.Errorf("migration %s that bai: %w", base, err)
			}
			recordSQL := fmt.Sprintf(
				"INSERT INTO supabase_migrations.schema_migrations (version, name) VALUES ('%s', '%s') ON CONFLICT (version) DO NOTHING;",
				escapeSQLLiteral(version),
				escapeSQLLiteral(name),
			)
			if err := runPSQLInput(ctx, opts, false, strings.NewReader(recordSQL)); err != nil {
				return stats, fmt.Errorf("khong ghi duoc lich su migration %s: %w", base, err)
			}
			stats.MigrationsApplied++
		}
	}

	seedsDir := filepath.Join(opts.RepoRoot, "supabase", "seeds")
	seedFiles, err := ListSortedSQLFiles(seedsDir)
	if err != nil && !os.IsNotExist(err) {
		return stats, fmt.Errorf("khong doc duoc thu muc %s: %w", seedsDir, err)
	}
	stats.SeedsTotal = len(seedFiles)

	if len(seedFiles) > 0 {
		appliedSeeds, err := queryStringSet(ctx, opts, "SELECT path FROM supabase_migrations.seed_files")
		if err != nil {
			return stats, fmt.Errorf("khong doc duoc lich su seed: %w", err)
		}

		skipSeeds := false
		if len(appliedSeeds) == 0 {
			seededOut, err := runPSQLQuery(ctx, opts, "SELECT CASE WHEN EXISTS (SELECT 1 FROM data.data_tbl_achievement LIMIT 1) THEN 'yes' ELSE 'no' END")
			if err != nil {
				return stats, fmt.Errorf("khong kiem tra duoc du lieu seed hien co: %w", err)
			}
			if strings.TrimSpace(seededOut) == "yes" {
				logProgress(opts.Logf, "Database da co du lieu seed, bo qua %d seed.", len(seedFiles))
				stats.SeedsSkipped = len(seedFiles)
				skipSeeds = true
			}
		}

		if !skipSeeds {
			for _, seedPath := range seedFiles {
				base := filepath.Base(seedPath)
				relKey := "supabase/seeds/" + base
				if appliedSeeds[relKey] || appliedSeeds[base] {
					stats.SeedsSkipped++
					continue
				}
				logProgress(opts.Logf, "Dang nap seed %s...", base)
				if err := runPSQLFile(ctx, opts, false, seedPath); err != nil {
					return stats, fmt.Errorf("seed %s that bai: %w", base, err)
				}
				hashHex, _, hErr := fileSHA256AndSize(seedPath)
				if hErr != nil {
					return stats, fmt.Errorf("khong tinh duoc sha256 cho seed %s: %w", base, hErr)
				}
				recordSQL := fmt.Sprintf(
					"INSERT INTO supabase_migrations.seed_files (path, hash) VALUES ('%s', '%s') ON CONFLICT (path) DO UPDATE SET hash = EXCLUDED.hash;",
					escapeSQLLiteral(relKey),
					escapeSQLLiteral(hashHex),
				)
				if err := runPSQLInput(ctx, opts, false, strings.NewReader(recordSQL)); err != nil {
					return stats, fmt.Errorf("khong ghi duoc lich su seed %s: %w", base, err)
				}
				stats.SeedsApplied++
			}
		}
	}

	if err := VerifyGatewayConfigFunction(ctx, opts); err != nil {
		return stats, err
	}
	logProgress(opts.Logf, "Da xac minh ham public.list_gateway_config() ton tai.")
	return stats, nil
}

func runPSQLQuery(ctx context.Context, opts DBBootstrapOptions, sql string) (string, error) {
	return opts.Runner(
		ctx,
		nil,
		"docker",
		"exec",
		opts.ContainerName,
		"psql",
		"-U", opts.DBUser,
		"-d", opts.DBName,
		"-v", "ON_ERROR_STOP=1",
		"-tAc", sql,
	)
}

func runPSQLFile(ctx context.Context, opts DBBootstrapOptions, singleTx bool, filePath string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	return runPSQLInput(ctx, opts, singleTx, f)
}

func runPSQLInput(ctx context.Context, opts DBBootstrapOptions, singleTx bool, stdin io.Reader) error {
	args := []string{
		"exec", "-i",
		opts.ContainerName,
		"psql",
		"-U", opts.DBUser,
		"-d", opts.DBName,
		"-v", "ON_ERROR_STOP=1",
	}
	if singleTx {
		args = append(args, "--single-transaction")
	}
	_, err := opts.Runner(ctx, stdin, "docker", args...)
	return err
}

func queryStringSet(ctx context.Context, opts DBBootstrapOptions, sql string) (map[string]bool, error) {
	out, err := runPSQLQuery(ctx, opts, sql)
	if err != nil {
		return nil, err
	}
	res := make(map[string]bool)
	for _, line := range strings.Split(out, "\n") {
		val := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if val != "" {
			res[val] = true
		}
	}
	return res, nil
}

func escapeSQLLiteral(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
