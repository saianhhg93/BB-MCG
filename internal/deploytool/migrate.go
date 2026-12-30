// Pending-migration runner for servers that already hold data.
//
// A migration first runs as one strict transaction. If that fails, the objects may already be there:
// older bb-update versions created public.applied_fix_seeds themselves, and some schema changes were
// once run by hand. The file is then rehearsed in a transaction that is rolled back, one savepoint per
// statement. It is only committed when every failed statement is a create of something that exists or
// a drop of something that is gone; any other error leaves the database untouched and stops the update.
package deploytool

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var ErrMigrationHistoryMissing = errors.New("database da co bang game nhung khong co lich su migration")

var (
	psqlErrorRE    = regexp.MustCompile(`(?m)^(?:psql:[^\n]*?: )?(?:ERROR|FATAL|PANIC):\s+([0-9A-Z]{5}): ([^\n]*)`)
	dropStatement  = regexp.MustCompile(`(?is)^\s*(drop\s|alter\s+table\s.*\sdrop\s)`)
	statementLabel = "STATEMENT:"
)

var alreadyExistsCodes = map[string]bool{
	"42P07": true,
	"42P06": true,
	"42701": true,
	"42710": true,
	"42723": true,
}

var alreadyGoneCodes = map[string]bool{
	"42704": true,
	"42883": true,
	"42P01": true,
	"42703": true,
}

func ApplyPendingMigrations(ctx context.Context, opts DBBootstrapOptions) (DBBootstrapStats, error) {
	var stats DBBootstrapStats
	opts = normalizeDBBootstrapOptions(opts)
	files, applied, err := loadMigrationState(ctx, opts)
	if err != nil {
		return stats, err
	}
	stats.MigrationsTotal = len(files)

	hasTables, err := hasGameTables(ctx, opts)
	if err != nil {
		return stats, err
	}
	if !hasTables {
		logProgress(opts.Logf, "Database con trong, khoi tao day du migration va seed.")
		return BootstrapDatabase(ctx, opts)
	}
	if len(applied) == 0 {
		return stats, ErrMigrationHistoryMissing
	}

	for _, path := range files {
		version, _ := ParseMigrationIdentity(filepath.Base(path))
		if applied[version] {
			stats.MigrationsSkipped++
			continue
		}
		if err := applyMigration(ctx, opts, path); err != nil {
			return stats, err
		}
		stats.MigrationsApplied++
	}
	return stats, VerifyGatewayConfigFunction(ctx, opts)
}

func BaselineMigrations(ctx context.Context, opts DBBootstrapOptions, upTo string) (int, error) {
	opts = normalizeDBBootstrapOptions(opts)
	files, applied, err := loadMigrationState(ctx, opts)
	if err != nil {
		return 0, err
	}
	known := false
	for _, path := range files {
		version, _ := ParseMigrationIdentity(filepath.Base(path))
		known = known || version == upTo
	}
	if !known {
		return 0, fmt.Errorf("khong co migration phien ban %q", upTo)
	}
	marked := 0
	for _, path := range files {
		version, _ := ParseMigrationIdentity(filepath.Base(path))
		if version > upTo || applied[version] {
			continue
		}
		if err := recordMigration(ctx, opts, path); err != nil {
			return marked, err
		}
		marked++
	}
	return marked, nil
}

func loadMigrationState(ctx context.Context, opts DBBootstrapOptions) ([]string, map[string]bool, error) {
	if strings.TrimSpace(opts.RepoRoot) == "" {
		return nil, nil, errors.New("repo root is required for migrations")
	}
	dir := filepath.Join(opts.RepoRoot, "supabase", "migrations")
	files, err := ListSortedSQLFiles(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("khong doc duoc thu muc %s: %w", dir, err)
	}
	if len(files) == 0 {
		return nil, nil, fmt.Errorf("khong tim thay tep migration nao trong %s", dir)
	}
	if err := WaitForPostgresReady(ctx, opts); err != nil {
		return nil, nil, err
	}
	if err := runPSQLInput(ctx, opts, false, strings.NewReader(trackingSchemaSQL)); err != nil {
		return nil, nil, fmt.Errorf("khong tao duoc bang theo doi migration: %w", err)
	}
	applied, err := queryStringSet(ctx, opts, "SELECT version FROM supabase_migrations.schema_migrations")
	if err != nil {
		return nil, nil, fmt.Errorf("khong doc duoc lich su migration: %w", err)
	}
	return files, applied, nil
}

func hasGameTables(ctx context.Context, opts DBBootstrapOptions) (bool, error) {
	out, err := runPSQLQuery(ctx, opts, "SELECT CASE WHEN to_regclass('data.data_tbl_achievement') IS NOT NULL THEN 'yes' ELSE 'no' END")
	if err != nil {
		return false, fmt.Errorf("khong kiem tra duoc trang thai schema hien co: %w", err)
	}
	return strings.TrimSpace(out) == "yes", nil
}

func applyMigration(ctx context.Context, opts DBBootstrapOptions, path string) error {
	base := filepath.Base(path)
	logProgress(opts.Logf, "Dang chay migration %s...", base)
	if strictErr := runPSQLFile(ctx, opts, true, path); strictErr != nil {
		if err := adoptMigration(ctx, opts, path); err != nil {
			return fmt.Errorf("migration %s that bai: %w (chi tiet: %v)", base, strictErr, err)
		}
		logProgress(opts.Logf, "Migration %s: mot phan da co san trong database, da bo sung phan con thieu.", base)
	}
	return recordMigration(ctx, opts, path)
}

func recordMigration(ctx context.Context, opts DBBootstrapOptions, path string) error {
	base := filepath.Base(path)
	version, name := ParseMigrationIdentity(base)
	sql := fmt.Sprintf(
		"INSERT INTO supabase_migrations.schema_migrations (version, name) VALUES ('%s', '%s') ON CONFLICT (version) DO NOTHING;",
		escapeSQLLiteral(version),
		escapeSQLLiteral(name),
	)
	if err := runPSQLInput(ctx, opts, false, strings.NewReader(sql)); err != nil {
		return fmt.Errorf("khong ghi duoc lich su migration %s: %w", base, err)
	}
	return nil
}

func adoptMigration(ctx context.Context, opts DBBootstrapOptions, path string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for _, end := range []string{"ROLLBACK", "COMMIT"} {
		out, err := runTolerant(ctx, opts, string(body), end)
		if err != nil {
			return err
		}
		tolerated, err := checkTolerableErrors(out)
		if err != nil {
			return err
		}
		if tolerated == 0 {
			return errors.New("chay lai khong thay loi trung lap nao, khong the tu xu ly")
		}
	}
	return nil
}

func runTolerant(ctx context.Context, opts DBBootstrapOptions, body, end string) (string, error) {
	script := "\\set VERBOSITY verbose\n\\set ON_ERROR_ROLLBACK on\nBEGIN;\n" + body + "\n;\n" + end + ";\n"
	return opts.Runner(ctx, strings.NewReader(script), "docker", "exec", "-i", opts.ContainerName,
		"sh", "-c", `exec psql -X -q -b -U "$1" -d "$2" 2>&1`, "psql", opts.DBUser, opts.DBName)
}

func checkTolerableErrors(out string) (int, error) {
	marks := psqlErrorRE.FindAllStringSubmatchIndex(out, -1)
	for i, m := range marks {
		end := len(out)
		if i+1 < len(marks) {
			end = marks[i+1][0]
		}
		code, message := out[m[2]:m[3]], strings.TrimSpace(out[m[4]:m[5]])
		statement := ""
		if at := strings.Index(out[m[1]:end], statementLabel); at >= 0 {
			statement = out[m[1]+at+len(statementLabel) : end]
		}
		if alreadyExistsCodes[code] {
			continue
		}
		if alreadyGoneCodes[code] && dropStatement.MatchString(StripSQLComments(statement)) {
			continue
		}
		return 0, fmt.Errorf("%s %s", code, message)
	}
	return len(marks), nil
}
