// Safe manifest-driven auto-apply runner for idempotent zzz_fix*.sql seeds.
package deploytool

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const DefaultSeedManifestRelPath = "supabase/seeds/auto_apply_seeds.txt"

const appliedFixSeedsTableSQL = `CREATE TABLE IF NOT EXISTS public.applied_fix_seeds (
    filename text PRIMARY KEY,
    sha256 text NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
);`

var (
	forbiddenSeedPatterns = []struct {
		label string
		re    *regexp.Regexp
	}{
		{"public.gateway_config", regexp.MustCompile(`(?i)\bpublic\s*\.\s*gateway_config\b`)},
		{"gateway_config", regexp.MustCompile(`(?i)\bgateway_config\b`)},
		{"player.accounts", regexp.MustCompile(`(?i)\bplayer\s*\.\s*accounts\b`)},
		{"player.characters", regexp.MustCompile(`(?i)\bplayer\s*\.\s*characters\b`)},
		{"DROP TABLE", regexp.MustCompile(`(?i)\bdrop\s+table\b`)},
		{"TRUNCATE", regexp.MustCompile(`(?i)\btruncate\b`)},
		{"DELETE FROM player.", regexp.MustCompile(`(?i)\bdelete\s+from\s+"?player"?\s*\.`)},
	}
	txKeywordRE = regexp.MustCompile(`(?i)\b(begin|commit|concurrently)\b`)
)

type SeedRunMode string

const (
	SeedModeApply    SeedRunMode = "apply"
	SeedModeDryRun   SeedRunMode = "dry-run"
	SeedModeBaseline SeedRunMode = "baseline"
	SeedModeSkip     SeedRunMode = "skip"
)

type SeedManifestEntry struct {
	Action   string
	Filename string
	Reason   string
}

type SeedRunOptions struct {
	RepoRoot        string
	ManifestRelPath string
	ContainerName   string
	DBUser          string
	DBName          string
	Mode            SeedRunMode
	ReadyTimeout    time.Duration
	PollInterval    time.Duration
	Runner          CommandRunner
	Logf            func(format string, args ...any)
}

type SeedRunResult struct {
	Applied          []string
	Skipped          []string
	ChecksumMismatch []string
	ManifestSkipped  []string
}

type validatedSeedFile struct {
	entry   SeedManifestEntry
	content string
	sha256  string
}

func ParseSeedManifest(content string) ([]SeedManifestEntry, error) {
	cleaned := strings.TrimPrefix(content, "\xef\xbb\xbf")
	lines := strings.Split(cleaned, "\n")
	entries := make([]SeedManifestEntry, 0, len(lines))
	seen := make(map[string]bool)

	for i, rawLine := range lines {
		lineNum := i + 1
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		reason := ""
		if idx := strings.IndexByte(line, '#'); idx >= 0 {
			reason = strings.TrimSpace(line[idx+1:])
			line = strings.TrimSpace(line[:idx])
		}

		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("manifest dong %d khong hop le: %q", lineNum, rawLine)
		}

		action := strings.ToLower(fields[0])
		filename := fields[1]
		if action != "apply" && action != "skip" {
			return nil, fmt.Errorf("manifest dong %d co action khong hop le %q (chi ho tro apply/skip)", lineNum, fields[0])
		}
		if err := validateSeedFilename(filename); err != nil {
			return nil, fmt.Errorf("manifest dong %d: %w", lineNum, err)
		}
		if seen[filename] {
			return nil, fmt.Errorf("manifest dong %d bi trung filename: %s", lineNum, filename)
		}
		seen[filename] = true

		entries = append(entries, SeedManifestEntry{
			Action:   action,
			Filename: filename,
			Reason:   reason,
		})
	}
	return entries, nil
}

func validateSeedFilename(name string) error {
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("ten file seed khong an toan: %q", name)
	}
	if filepath.Base(name) != name || !strings.HasSuffix(strings.ToLower(name), ".sql") {
		return fmt.Errorf("ten file seed phai la basename *.sql: %q", name)
	}
	return nil
}

func ReadNormalizedUTF8SQL(path string) (string, string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	normalized := bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(normalized) {
		return "", "", fmt.Errorf("file SQL %s khong phai UTF-8 hop le", filepath.Base(path))
	}
	sum := sha256.Sum256(normalized)
	return string(normalized), hex.EncodeToString(sum[:]), nil
}

func StripSQLComments(sql string) string {
	var out strings.Builder
	out.Grow(len(sql))
	n := len(sql)
	inSingle := false

	for i := 0; i < n; i++ {
		ch := sql[i]
		if inSingle {
			out.WriteByte(ch)
			if ch == '\'' {
				if i+1 < n && sql[i+1] == '\'' {
					out.WriteByte(sql[i+1])
					i++
				} else {
					inSingle = false
				}
			}
			continue
		}
		if ch == '\'' {
			inSingle = true
			out.WriteByte(ch)
			continue
		}
		if ch == '-' && i+1 < n && sql[i+1] == '-' {
			for i < n && sql[i] != '\n' {
				i++
			}
			if i < n {
				out.WriteByte('\n')
			}
			continue
		}
		if ch == '/' && i+1 < n && sql[i+1] == '*' {
			i += 2
			for i+1 < n && !(sql[i] == '*' && sql[i+1] == '/') {
				if sql[i] == '\n' {
					out.WriteByte('\n')
				}
				i++
			}
			i++
			out.WriteByte(' ')
			continue
		}
		out.WriteByte(ch)
	}
	return out.String()
}

func ValidateSafeSeedSQL(sql string) error {
	stripped := StripSQLComments(sql)
	for _, pat := range forbiddenSeedPatterns {
		if pat.re.MatchString(stripped) {
			return fmt.Errorf("tu choi seed chua tu khoa bi cam: %s", pat.label)
		}
	}
	return nil
}

func NeedsSingleTransaction(sql string) bool {
	return !txKeywordRE.MatchString(StripSQLComments(sql))
}

func RunAutoFixSeeds(ctx context.Context, opts SeedRunOptions) (SeedRunResult, error) {
	var res SeedRunResult
	if opts.Mode == "" {
		opts.Mode = SeedModeApply
	}
	if opts.Mode == SeedModeSkip {
		logProgress(opts.Logf, "Da bo qua buoc ap seed zzz_fix*.sql (-skip-seeds).")
		return res, nil
	}
	if strings.TrimSpace(opts.RepoRoot) == "" {
		return res, errors.New("repo root is required for auto-apply seeds")
	}
	if strings.TrimSpace(opts.ManifestRelPath) == "" {
		opts.ManifestRelPath = DefaultSeedManifestRelPath
	}

	dbOpts := normalizeDBBootstrapOptions(DBBootstrapOptions{
		RepoRoot:      opts.RepoRoot,
		ContainerName: opts.ContainerName,
		DBUser:        opts.DBUser,
		DBName:        opts.DBName,
		ReadyTimeout:  opts.ReadyTimeout,
		PollInterval:  opts.PollInterval,
		Runner:        opts.Runner,
		Logf:          opts.Logf,
	})

	manifestPath := filepath.Join(opts.RepoRoot, filepath.FromSlash(opts.ManifestRelPath))
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		return res, fmt.Errorf("khong doc duoc manifest %s: %w", manifestPath, err)
	}
	entries, err := ParseSeedManifest(string(manifestBytes))
	if err != nil {
		return res, err
	}

	seedsDir := filepath.Join(opts.RepoRoot, "supabase", "seeds")
	validated := make([]validatedSeedFile, 0, len(entries))
	for _, e := range entries {
		if e.Action == "skip" {
			res.ManifestSkipped = append(res.ManifestSkipped, e.Filename)
			continue
		}
		fullPath := filepath.Join(seedsDir, e.Filename)
		sqlText, hashHex, readErr := ReadNormalizedUTF8SQL(fullPath)
		if readErr != nil {
			return res, fmt.Errorf("khong doc duoc seed %s: %w", e.Filename, readErr)
		}
		if secErr := ValidateSafeSeedSQL(sqlText); secErr != nil {
			return res, fmt.Errorf("seed %s khong an toan: %w", e.Filename, secErr)
		}
		validated = append(validated, validatedSeedFile{
			entry:   e,
			content: sqlText,
			sha256:  hashHex,
		})
	}

	if err := WaitForPostgresReady(ctx, dbOpts); err != nil {
		return res, err
	}
	if err := runPSQLInput(ctx, dbOpts, false, strings.NewReader(appliedFixSeedsTableSQL)); err != nil {
		return res, fmt.Errorf("khong tao duoc bang public.applied_fix_seeds: %w", err)
	}

	existing, err := queryAppliedFixSeeds(ctx, dbOpts)
	if err != nil {
		return res, fmt.Errorf("khong doc duoc public.applied_fix_seeds: %w", err)
	}

	for _, item := range validated {
		name := item.entry.Filename
		if recordedHash, found := existing[name]; found {
			if recordedHash == item.sha256 {
				logProgress(opts.Logf, "[SKIP] Seed %s da ap (sha256 khop).", name)
				res.Skipped = append(res.Skipped, name)
				continue
			}
			logProgress(opts.Logf, "[WARN] Seed %s da ap truoc do nhung lech sha256 (db=%s, disk=%s) -> bo qua, hay kiem tra thu cong.", name, shortHash(recordedHash), shortHash(item.sha256))
			res.ChecksumMismatch = append(res.ChecksumMismatch, name)
			continue
		}

		switch opts.Mode {
		case SeedModeDryRun:
			logProgress(opts.Logf, "[DRY-RUN] Se ap seed: %s (sha256=%s)", name, shortHash(item.sha256))
			res.Applied = append(res.Applied, name)
			continue
		case SeedModeBaseline:
			if recErr := recordAppliedFixSeed(ctx, dbOpts, name, item.sha256); recErr != nil {
				return res, fmt.Errorf("khong ghi baseline cho %s: %w", name, recErr)
			}
			logProgress(opts.Logf, "[BASELINE] Da danh dau seed %s (khong thuc thi SQL).", name)
			res.Applied = append(res.Applied, name)
			continue
		}

		logProgress(opts.Logf, "[APPLY] Dang ap seed %s...", name)
		if execErr := applySeedViaDockerCP(ctx, dbOpts, item.content); execErr != nil {
			return res, fmt.Errorf("ap seed %s that bai (da dung lai): %w", name, execErr)
		}
		if recErr := recordAppliedFixSeed(ctx, dbOpts, name, item.sha256); recErr != nil {
			return res, fmt.Errorf("seed %s da chay nhung khong ghi duoc vao applied_fix_seeds: %w", name, recErr)
		}
		res.Applied = append(res.Applied, name)
		logProgress(opts.Logf, "[OK] Da ap va ghi nhan seed %s.", name)
	}
	return res, nil
}

func applySeedViaDockerCP(ctx context.Context, dbOpts DBBootstrapOptions, sqlContent string) error {
	localTmp, err := os.CreateTemp("", "bb_seed_*.sql")
	if err != nil {
		return err
	}
	localPath := localTmp.Name()
	defer os.Remove(localPath)

	if _, wErr := localTmp.WriteString(sqlContent); wErr != nil {
		localTmp.Close()
		return wErr
	}
	if cErr := localTmp.Close(); cErr != nil {
		return cErr
	}

	remotePath := fmt.Sprintf("/tmp/bb_seed_%d.sql", time.Now().UnixNano())
	target := dbOpts.ContainerName + ":" + remotePath
	if _, cpErr := dbOpts.Runner(ctx, nil, "docker", "cp", localPath, target); cpErr != nil {
		return fmt.Errorf("docker cp that bai: %w", cpErr)
	}
	defer func() {
		_, _ = dbOpts.Runner(ctx, nil, "docker", "exec", dbOpts.ContainerName, "rm", "-f", remotePath)
	}()

	args := []string{
		"exec",
		dbOpts.ContainerName,
		"psql",
		"-U", dbOpts.DBUser,
		"-d", dbOpts.DBName,
		"-v", "ON_ERROR_STOP=1",
	}
	if NeedsSingleTransaction(sqlContent) {
		args = append(args, "-1")
	}
	args = append(args, "-f", remotePath)
	if _, runErr := dbOpts.Runner(ctx, nil, "docker", args...); runErr != nil {
		return runErr
	}
	return nil
}

func queryAppliedFixSeeds(ctx context.Context, dbOpts DBBootstrapOptions) (map[string]string, error) {
	out, err := runPSQLQuery(ctx, dbOpts, "SELECT filename || '|' || sha256 FROM public.applied_fix_seeds")
	if err != nil {
		return nil, err
	}
	res := make(map[string]string)
	for _, rawLine := range strings.Split(out, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 2)
		if len(parts) == 2 {
			res[parts[0]] = parts[1]
		}
	}
	return res, nil
}

func recordAppliedFixSeed(ctx context.Context, dbOpts DBBootstrapOptions, filename, sha string) error {
	sql := fmt.Sprintf(
		"INSERT INTO public.applied_fix_seeds (filename, sha256) VALUES ('%s', '%s') ON CONFLICT (filename) DO NOTHING;",
		escapeSQLLiteral(filename),
		escapeSQLLiteral(sha),
	)
	return runPSQLInput(ctx, dbOpts, false, strings.NewReader(sql))
}

func shortHash(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}
