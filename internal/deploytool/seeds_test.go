// Unit tests for manifest parsing, SQL safety guards, BOM/UTF-8 hashing, and seed runner lifecycle.
package deploytool

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAutoApplyManifest_CoversAllZZZFixSeeds(t *testing.T) {
	repoRoot := filepath.Join("..", "..")
	manifestPath := filepath.Join(repoRoot, filepath.FromSlash(DefaultSeedManifestRelPath))
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	entries, err := ParseSeedManifest(string(raw))
	if err != nil {
		t.Fatalf("parse manifest: %v", err)
	}

	listed := make(map[string]SeedManifestEntry, len(entries))
	for _, e := range entries {
		listed[e.Filename] = e
		if e.Action == "apply" {
			sqlPath := filepath.Join(repoRoot, "supabase", "seeds", e.Filename)
			sqlText, _, rErr := ReadNormalizedUTF8SQL(sqlPath)
			if rErr != nil {
				t.Fatalf("apply seed %s unreadable: %v", e.Filename, rErr)
			}
			if sErr := ValidateSafeSeedSQL(sqlText); sErr != nil {
				t.Fatalf("apply seed %s failed safety guard: %v", e.Filename, sErr)
			}
		}
	}

	matches, err := filepath.Glob(filepath.Join(repoRoot, "supabase", "seeds", "zzz_fix*.sql"))
	if err != nil {
		t.Fatalf("glob zzz_fix seeds: %v", err)
	}
	if len(matches) == 0 {
		t.Fatal("expected at least one zzz_fix*.sql seed file on disk")
	}
	for _, m := range matches {
		base := filepath.Base(m)
		if _, ok := listed[base]; !ok {
			t.Fatalf("seed %s is not classified (apply/skip) in %s", base, DefaultSeedManifestRelPath)
		}
	}
}

func TestParseSeedManifest(t *testing.T) {
	content := "\xef\xbb\xbf# comment line\n\napply a_fix.sql\nskip b_fix.sql # has ddl\n"
	entries, err := ParseSeedManifest(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if entries[0].Action != "apply" || entries[0].Filename != "a_fix.sql" {
		t.Fatalf("unexpected entry 0: %+v", entries[0])
	}
	if entries[1].Action != "skip" || entries[1].Filename != "b_fix.sql" || entries[1].Reason != "has ddl" {
		t.Fatalf("unexpected entry 1: %+v", entries[1])
	}

	badCases := []string{
		"apply ../escape.sql",
		"apply sub/dir.sql",
		"apply sub\\dir.sql",
		"apply notes.txt",
		"apply a.sql\napply a.sql",
		"unknown a.sql",
	}
	for _, bad := range badCases {
		if _, err := ParseSeedManifest(bad); err == nil {
			t.Fatalf("expected error for manifest %q", bad)
		}
	}
}

func TestValidateSafeSeedSQL(t *testing.T) {
	forbidden := []string{
		"UPDATE public.gateway_config SET url = 'x';",
		"UPDATE gateway_config SET name = 'x';",
		"DELETE FROM player.accounts;",
		"UPDATE player.characters SET gold = 0;",
		"DROP TABLE data.data_tbl_item_template;",
		"TRUNCATE data.data_tbl_item_award;",
		`DELETE FROM "player"."character_items" WHERE id = 1;`,
	}
	for _, sql := range forbidden {
		if err := ValidateSafeSeedSQL(sql); err == nil {
			t.Fatalf("expected safety guard error for %q", sql)
		}
	}

	safe := `-- comment mentioning gateway_config and DROP TABLE
/* block comment mentioning player.accounts and TRUNCATE */
UPDATE data.data_tbl_activity SET flag = 70 WHERE id = 28;
DELETE FROM data.data_tbl_item_award WHERE item_id = 3859;
`
	if err := ValidateSafeSeedSQL(safe); err != nil {
		t.Fatalf("expected safe SQL to pass, got %v", err)
	}
}

func TestReadNormalizedUTF8SQL(t *testing.T) {
	dir := t.TempDir()
	body := "SELECT 1; -- Xin chào\n"
	pNoBOM := filepath.Join(dir, "nobom.sql")
	pBOM := filepath.Join(dir, "bom.sql")
	if err := os.WriteFile(pNoBOM, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pBOM, append([]byte{0xEF, 0xBB, 0xBF}, []byte(body)...), 0o644); err != nil {
		t.Fatal(err)
	}
	s1, h1, err := ReadNormalizedUTF8SQL(pNoBOM)
	if err != nil {
		t.Fatal(err)
	}
	s2, h2, err := ReadNormalizedUTF8SQL(pBOM)
	if err != nil {
		t.Fatal(err)
	}
	if s1 != s2 || h1 != h2 {
		t.Fatalf("BOM normalization mismatch: %q/%s vs %q/%s", s1, h1, s2, h2)
	}
	pBad := filepath.Join(dir, "bad.sql")
	if err := os.WriteFile(pBad, []byte{0xff, 0xfe, 0x00}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadNormalizedUTF8SQL(pBad); err == nil {
		t.Fatal("expected error for invalid UTF-8")
	}
}

func TestNeedsSingleTransaction(t *testing.T) {
	if !NeedsSingleTransaction("UPDATE data.data_tbl_activity SET flag = 70 WHERE id = 28;") {
		t.Fatal("expected single tx for plain UPDATE")
	}
	if NeedsSingleTransaction("BEGIN; UPDATE data.data_tbl_activity SET flag = 70; COMMIT;") {
		t.Fatal("did not expect single tx when BEGIN/COMMIT present")
	}
	if NeedsSingleTransaction("CREATE INDEX CONCURRENTLY idx_x ON data.t(id);") {
		t.Fatal("did not expect single tx when CONCURRENTLY present")
	}
}

func TestRunAutoFixSeeds_Lifecycle(t *testing.T) {
	dir := t.TempDir()
	seedsDir := filepath.Join(dir, "supabase", "seeds")
	if err := os.MkdirAll(seedsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sqlA := "UPDATE data.data_tbl_activity SET flag = 70 WHERE id = 28;\n"
	sqlB := "UPDATE data.data_tbl_activity SET enable = false WHERE id = 3;\n"
	sqlC := "UPDATE data.data_tbl_activity SET enable = false WHERE id = 4;\n"
	sumB := sha256.Sum256([]byte(sqlB))
	hashB := hex.EncodeToString(sumB[:])

	_ = os.WriteFile(filepath.Join(seedsDir, "a.sql"), []byte(sqlA), 0o644)
	_ = os.WriteFile(filepath.Join(seedsDir, "b.sql"), []byte(sqlB), 0o644)
	_ = os.WriteFile(filepath.Join(seedsDir, "c.sql"), []byte(sqlC), 0o644)
	_ = os.WriteFile(filepath.Join(seedsDir, "auto_apply_seeds.txt"), []byte(
		"apply a.sql\napply b.sql\napply c.sql\nskip d.sql # ignored\n",
	), 0o644)

	var recorded []string
	var psqlFiles []string
	var removedTmp bool
	failOnA := false
	existingRows := "b.sql|" + hashB + "\nc.sql|000000000000\n"

	mockRunner := func(_ context.Context, stdin io.Reader, name string, args ...string) (string, error) {
		joined := strings.Join(args, " ")
		switch {
		case strings.Contains(joined, "pg_isready"):
			return "", nil
		case strings.Contains(joined, "SELECT 1"):
			return "1\n", nil
		case strings.Contains(joined, "SELECT filename || '|' || sha256"):
			return existingRows, nil
		case strings.Contains(joined, "rm -f /tmp/bb_seed_"):
			removedTmp = true
			return "", nil
		case name == "docker" && len(args) > 0 && args[0] == "cp":
			return "", nil
		case strings.Contains(joined, "-f /tmp/bb_seed_"):
			psqlFiles = append(psqlFiles, joined)
			if failOnA {
				return "", errors.New("syntax error")
			}
			return "", nil
		case stdin != nil:
			b, _ := io.ReadAll(stdin)
			txt := string(b)
			if strings.Contains(txt, "INSERT INTO public.applied_fix_seeds") {
				recorded = append(recorded, txt)
			}
			return "", nil
		}
		return "", nil
	}

	skipRes, err := RunAutoFixSeeds(context.Background(), SeedRunOptions{
		RepoRoot: dir, Mode: SeedModeSkip, Runner: mockRunner, PollInterval: time.Millisecond,
	})
	if err != nil || len(skipRes.Applied) != 0 || len(psqlFiles) != 0 {
		t.Fatalf("skip mode unexpected: res=%+v err=%v", skipRes, err)
	}

	dryRes, err := RunAutoFixSeeds(context.Background(), SeedRunOptions{
		RepoRoot: dir, Mode: SeedModeDryRun, Runner: mockRunner, PollInterval: time.Millisecond,
	})
	if err != nil || len(dryRes.Applied) != 1 || dryRes.Applied[0] != "a.sql" || len(dryRes.Skipped) != 1 || len(dryRes.ChecksumMismatch) != 1 || len(psqlFiles) != 0 || len(recorded) != 0 {
		t.Fatalf("dry-run unexpected: res=%+v err=%v recorded=%d", dryRes, err, len(recorded))
	}

	failOnA = true
	if _, err := RunAutoFixSeeds(context.Background(), SeedRunOptions{
		RepoRoot: dir, Mode: SeedModeApply, Runner: mockRunner, PollInterval: time.Millisecond,
	}); err == nil {
		t.Fatal("expected error when psql fails")
	}
	if len(recorded) != 0 || !removedTmp {
		t.Fatalf("expected no record and temp cleanup on failure: recorded=%d removedTmp=%v", len(recorded), removedTmp)
	}

	failOnA = false
	psqlFiles = nil
	res, err := RunAutoFixSeeds(context.Background(), SeedRunOptions{
		RepoRoot: dir, Mode: SeedModeApply, Runner: mockRunner, PollInterval: time.Millisecond,
	})
	if err != nil {
		t.Fatalf("apply unexpected error: %v", err)
	}
	if len(res.Applied) != 1 || res.Applied[0] != "a.sql" || len(res.Skipped) != 1 || len(res.ChecksumMismatch) != 1 || len(res.ManifestSkipped) != 1 {
		t.Fatalf("unexpected apply result: %+v", res)
	}
	if len(psqlFiles) != 1 || !strings.Contains(psqlFiles[0], "-1") {
		t.Fatalf("expected single -1 psql execution, got %v", psqlFiles)
	}
	if len(recorded) != 1 || !strings.Contains(recorded[0], "a.sql") {
		t.Fatalf("expected a.sql recorded, got %v", recorded)
	}

	recorded = nil
	baseRes, err := RunAutoFixSeeds(context.Background(), SeedRunOptions{
		RepoRoot: dir, Mode: SeedModeBaseline, Runner: mockRunner, PollInterval: time.Millisecond,
	})
	if err != nil || len(baseRes.Applied) != 1 || len(recorded) != 1 {
		t.Fatalf("baseline unexpected: res=%+v err=%v recorded=%d", baseRes, err, len(recorded))
	}
}
