// Unit tests for database readiness polling, ordered migration/seed execution, and gateway RPC verification.
package deploytool

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type recordedInvocation struct {
	args  []string
	stdin string
}

func setupFakeSQLRepo(t *testing.T, migrations map[string]string, seeds map[string]string) string {
	t.Helper()
	root := t.TempDir()
	migDir := filepath.Join(root, "supabase", "migrations")
	seedDir := filepath.Join(root, "supabase", "seeds")
	if err := os.MkdirAll(migDir, 0o755); err != nil {
		t.Fatalf("mkdir migrations: %v", err)
	}
	if err := os.MkdirAll(seedDir, 0o755); err != nil {
		t.Fatalf("mkdir seeds: %v", err)
	}
	for name, body := range migrations {
		if err := os.WriteFile(filepath.Join(migDir, name), []byte(body), 0o644); err != nil {
			t.Fatalf("write migration %s: %v", name, err)
		}
	}
	for name, body := range seeds {
		if err := os.WriteFile(filepath.Join(seedDir, name), []byte(body), 0o644); err != nil {
			t.Fatalf("write seed %s: %v", name, err)
		}
	}
	return root
}

func TestListSortedSQLFilesAndParseMigrationIdentity(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"zz_activity_enable_defaults.sql",
		"z_vietnamese_deep_sync.sql",
		"accounts.sql",
		"README.md",
	}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("-- test"), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "nested.sql"), 0o755); err != nil {
		t.Fatalf("mkdir nested.sql: %v", err)
	}

	got, err := ListSortedSQLFiles(dir)
	if err != nil {
		t.Fatalf("ListSortedSQLFiles failed: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 sql files, got %d: %v", len(got), got)
	}
	if filepath.Base(got[0]) != "accounts.sql" ||
		filepath.Base(got[1]) != "z_vietnamese_deep_sync.sql" ||
		filepath.Base(got[2]) != "zz_activity_enable_defaults.sql" {
		t.Fatalf("unexpected sort order: %v", got)
	}

	v, n := ParseMigrationIdentity("20260514045440_runtime_config_tables.sql")
	if v != "20260514045440" || n != "runtime_config_tables" {
		t.Fatalf("unexpected parsed identity: version=%q name=%q", v, n)
	}
	v2, n2 := ParseMigrationIdentity("standalone.sql")
	if v2 != "standalone" || n2 != "standalone" {
		t.Fatalf("unexpected fallback identity: version=%q name=%q", v2, n2)
	}
}

func TestBootstrapDatabaseFreshOrderAndVerify(t *testing.T) {
	root := setupFakeSQLRepo(
		t,
		map[string]string{
			"20260328184527_baseline.sql": "CREATE SCHEMA data;",
			"20260514045440_runtime.sql":  "CREATE FUNCTION public.list_gateway_config();",
		},
		map[string]string{
			"accounts.sql":                   "INSERT INTO public.accounts VALUES (1);",
			"z_vietnamese_deep_sync.sql":     "BEGIN; UPDATE data.t SET name='a'; COMMIT;",
			"zz_activity_enable_defaults.sql": "BEGIN; UPDATE data.t SET name='b'; COMMIT;",
		},
	)

	var calls []recordedInvocation
	pgIsReadyAttempts := 0
	runner := func(_ context.Context, stdin io.Reader, name string, args ...string) (string, error) {
		var body string
		if stdin != nil {
			raw, _ := io.ReadAll(stdin)
			body = string(raw)
		}
		calls = append(calls, recordedInvocation{args: append([]string{name}, args...), stdin: body})

		joined := strings.Join(args, " ")
		if strings.Contains(joined, "pg_isready") {
			pgIsReadyAttempts++
			if pgIsReadyAttempts < 2 {
				return "", errors.New("not ready yet")
			}
			return "accepting connections\n", nil
		}
		if strings.Contains(joined, "SELECT 1") {
			return "1\n", nil
		}
		if strings.Contains(joined, "SELECT version FROM supabase_migrations.schema_migrations") {
			return "", nil
		}
		if strings.Contains(joined, "to_regclass('data.data_tbl_achievement')") {
			return "no\n", nil
		}
		if strings.Contains(joined, "SELECT path FROM supabase_migrations.seed_files") {
			return "", nil
		}
		if strings.Contains(joined, "EXISTS (SELECT 1 FROM data.data_tbl_achievement LIMIT 1)") {
			return "no\n", nil
		}
		if strings.Contains(joined, "to_regprocedure('public.list_gateway_config()')") {
			return "ok\n", nil
		}
		return "", nil
	}

	stats, err := BootstrapDatabase(context.Background(), DBBootstrapOptions{
		RepoRoot:     root,
		ReadyTimeout: 5 * time.Second,
		PollInterval: 1 * time.Millisecond,
		Runner:       runner,
	})
	if err != nil {
		t.Fatalf("BootstrapDatabase failed: %v", err)
	}
	if stats.MigrationsTotal != 2 || stats.MigrationsApplied != 2 || stats.MigrationsSkipped != 0 {
		t.Fatalf("unexpected migration stats: %+v", stats)
	}
	if stats.SeedsTotal != 3 || stats.SeedsApplied != 3 || stats.SeedsSkipped != 0 {
		t.Fatalf("unexpected seed stats: %+v", stats)
	}
	if pgIsReadyAttempts != 2 {
		t.Fatalf("expected 2 pg_isready attempts, got %d", pgIsReadyAttempts)
	}

	var executedSQL []string
	for _, c := range calls {
		joined := strings.Join(c.args, " ")
		switch c.stdin {
		case "CREATE SCHEMA data;":
			if !strings.Contains(joined, "--single-transaction") {
				t.Fatalf("migration must run with --single-transaction: %v", c.args)
			}
			executedSQL = append(executedSQL, "mig:baseline")
		case "CREATE FUNCTION public.list_gateway_config();":
			if !strings.Contains(joined, "--single-transaction") {
				t.Fatalf("migration must run with --single-transaction: %v", c.args)
			}
			executedSQL = append(executedSQL, "mig:runtime")
		case "INSERT INTO public.accounts VALUES (1);":
			if strings.Contains(joined, "--single-transaction") {
				t.Fatalf("seed must NOT run with --single-transaction: %v", c.args)
			}
			executedSQL = append(executedSQL, "seed:accounts")
		case "BEGIN; UPDATE data.t SET name='a'; COMMIT;":
			if strings.Contains(joined, "--single-transaction") {
				t.Fatalf("seed must NOT run with --single-transaction: %v", c.args)
			}
			executedSQL = append(executedSQL, "seed:z_vietnamese_deep_sync")
		case "BEGIN; UPDATE data.t SET name='b'; COMMIT;":
			if strings.Contains(joined, "--single-transaction") {
				t.Fatalf("seed must NOT run with --single-transaction: %v", c.args)
			}
			executedSQL = append(executedSQL, "seed:zz_activity_enable_defaults")
		}
	}

	wantOrder := []string{
		"mig:baseline",
		"mig:runtime",
		"seed:accounts",
		"seed:z_vietnamese_deep_sync",
		"seed:zz_activity_enable_defaults",
	}
	if strings.Join(executedSQL, ",") != strings.Join(wantOrder, ",") {
		t.Fatalf("unexpected execution order: got %v, want %v", executedSQL, wantOrder)
	}
}

func TestBootstrapDatabaseSkipsAlreadyApplied(t *testing.T) {
	root := setupFakeSQLRepo(
		t,
		map[string]string{
			"20260328184527_baseline.sql": "CREATE SCHEMA data;",
			"20260514045440_runtime.sql":  "CREATE FUNCTION public.list_gateway_config();",
		},
		map[string]string{
			"accounts.sql":       "INSERT INTO public.accounts VALUES (1);",
			"runtime_config.sql": "INSERT INTO public.gateway_config VALUES (0);",
		},
	)

	var appliedBodies []string
	runner := func(_ context.Context, stdin io.Reader, _ string, args ...string) (string, error) {
		if stdin != nil {
			raw, _ := io.ReadAll(stdin)
			body := string(raw)
			if body == "CREATE SCHEMA data;" || strings.HasPrefix(body, "CREATE FUNCTION") || strings.HasPrefix(body, "INSERT INTO public.") {
				appliedBodies = append(appliedBodies, body)
			}
		}
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "SELECT 1") {
			return "1\n", nil
		}
		if strings.Contains(joined, "SELECT version FROM supabase_migrations.schema_migrations") {
			return "20260328184527\n", nil
		}
		if strings.Contains(joined, "SELECT path FROM supabase_migrations.seed_files") {
			return "supabase/seeds/accounts.sql\n", nil
		}
		if strings.Contains(joined, "to_regprocedure('public.list_gateway_config()')") {
			return "ok\n", nil
		}
		return "", nil
	}

	stats, err := BootstrapDatabase(context.Background(), DBBootstrapOptions{
		RepoRoot:     root,
		ReadyTimeout: 2 * time.Second,
		PollInterval: 1 * time.Millisecond,
		Runner:       runner,
	})
	if err != nil {
		t.Fatalf("BootstrapDatabase failed: %v", err)
	}
	if stats.MigrationsApplied != 1 || stats.MigrationsSkipped != 1 {
		t.Fatalf("unexpected migration counts: %+v", stats)
	}
	if stats.SeedsApplied != 1 || stats.SeedsSkipped != 1 {
		t.Fatalf("unexpected seed counts: %+v", stats)
	}
	if len(appliedBodies) != 2 ||
		appliedBodies[0] != "CREATE FUNCTION public.list_gateway_config();" ||
		appliedBodies[1] != "INSERT INTO public.gateway_config VALUES (0);" {
		t.Fatalf("expected only new migration and seed to execute, got: %v", appliedBodies)
	}
}

func TestBootstrapDatabaseFailsWhenGatewayConfigMissing(t *testing.T) {
	root := setupFakeSQLRepo(
		t,
		map[string]string{
			"20260328184527_baseline.sql": "CREATE SCHEMA data;",
		},
		nil,
	)

	runner := func(_ context.Context, _ io.Reader, _ string, args ...string) (string, error) {
		joined := strings.Join(args, " ")
		switch {
		case strings.Contains(joined, "SELECT 1"):
			return "1\n", nil
		case strings.Contains(joined, "to_regclass('data.data_tbl_achievement')"):
			return "no\n", nil
		case strings.Contains(joined, "to_regprocedure('public.list_gateway_config()')"):
			return "missing\n", nil
		default:
			return "", nil
		}
	}

	_, err := BootstrapDatabase(context.Background(), DBBootstrapOptions{
		RepoRoot:     root,
		ReadyTimeout: 2 * time.Second,
		PollInterval: 1 * time.Millisecond,
		Runner:       runner,
	})
	if err == nil || !strings.Contains(err.Error(), "public.list_gateway_config()") {
		t.Fatalf("expected missing public.list_gateway_config() error, got: %v", err)
	}
}

func TestBootstrapDatabaseFailsOnMigrationError(t *testing.T) {
	root := setupFakeSQLRepo(
		t,
		map[string]string{
			"20260328184527_first.sql":  "BROKEN SQL;",
			"20260514045440_second.sql": "CREATE FUNCTION public.list_gateway_config();",
		},
		map[string]string{
			"accounts.sql": "INSERT INTO public.accounts VALUES (1);",
		},
	)

	secondRan := false
	seedRan := false
	runner := func(_ context.Context, stdin io.Reader, _ string, args ...string) (string, error) {
		if stdin != nil {
			raw, _ := io.ReadAll(stdin)
			body := string(raw)
			if body == "BROKEN SQL;" {
				return "", errors.New("syntax error at BROKEN")
			}
			if strings.Contains(body, "list_gateway_config") {
				secondRan = true
			}
			if strings.Contains(body, "accounts") {
				seedRan = true
			}
		}
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "SELECT 1") {
			return "1\n", nil
		}
		if strings.Contains(joined, "to_regclass('data.data_tbl_achievement')") {
			return "no\n", nil
		}
		return "", nil
	}

	_, err := BootstrapDatabase(context.Background(), DBBootstrapOptions{
		RepoRoot:     root,
		ReadyTimeout: 2 * time.Second,
		PollInterval: 1 * time.Millisecond,
		Runner:       runner,
	})
	if err == nil || !strings.Contains(err.Error(), "20260328184527_first.sql") {
		t.Fatalf("expected migration failure mentioning first file, got: %v", err)
	}
	if secondRan || seedRan {
		t.Fatalf("expected abort after first failed migration (secondRan=%v, seedRan=%v)", secondRan, seedRan)
	}
}

func TestWaitForPostgresReadyTimeout(t *testing.T) {
	runner := func(_ context.Context, _ io.Reader, _ string, _ ...string) (string, error) {
		return "", errors.New("connection refused")
	}

	err := WaitForPostgresReady(context.Background(), DBBootstrapOptions{
		ContainerName: "supabase-db",
		ReadyTimeout:  35 * time.Millisecond,
		PollInterval:  10 * time.Millisecond,
		Runner:        runner,
	})
	if err == nil || !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("expected timeout wrapping connection refused, got: %v", err)
	}
}
