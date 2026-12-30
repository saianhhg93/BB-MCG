// Tests for the updater: tolerant migrations, history rules, git sync, install lookup and health check.
package deploytool

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCheckTolerableErrors(t *testing.T) {
	dup := "psql:<stdin>:5: ERROR:  42P07: relation \"x\" already exists\nLOCATION:  heap.c:1\npsql:<stdin>:5: STATEMENT:  CREATE TABLE x ();\n"
	gone := "ERROR:  42883: function f() does not exist\nSTATEMENT:  -- old\nDROP FUNCTION f();\n"
	goneConstraint := "ERROR:  42704: constraint \"c\" does not exist\nSTATEMENT:  ALTER TABLE \"d\".\"t\"\n  DROP CONSTRAINT \"c\";\n"
	missing := "ERROR:  42883: function g() does not exist\nSTATEMENT:  select g();\n"
	syntax := "ERROR:  42601: syntax error\nSTATEMENT:  CREAT;\n"
	cases := []struct {
		name, out string
		count     int
		fails     bool
	}{
		{"clean", "", 0, false},
		{"existing table", dup, 1, false},
		{"drops of missing objects", gone + goneConstraint, 2, false},
		{"missing function in a query", missing, 0, true},
		{"real error after tolerated one", dup + syntax, 0, true},
	}
	for _, c := range cases {
		n, err := checkTolerableErrors(c.out)
		if n != c.count || (err != nil) != c.fails {
			t.Errorf("%s: n=%d err=%v", c.name, n, err)
		}
	}
}

func migrationRunner(hasTables bool, applied string, recorded *[]string) CommandRunner {
	return func(_ context.Context, stdin io.Reader, _ string, args ...string) (string, error) {
		joined := strings.Join(args, " ")
		switch {
		case strings.Contains(joined, "SELECT version"):
			return applied, nil
		case strings.Contains(joined, "data_tbl_achievement"):
			if hasTables {
				return "yes", nil
			}
			return "no", nil
		case strings.Contains(joined, "list_gateway_config"):
			return "ok", nil
		case strings.Contains(joined, "SELECT 1"):
			return "1", nil
		}
		if stdin != nil {
			body, _ := io.ReadAll(stdin)
			if strings.Contains(string(body), "INSERT INTO supabase_migrations.schema_migrations") {
				*recorded = append(*recorded, string(body))
			}
		}
		return "", nil
	}
}

func migrationRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "supabase", "migrations")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"1_a.sql", "2_b.sql", "3_c.sql"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("select 1;"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestApplyPendingMigrationsRunsOnlyMissing(t *testing.T) {
	var recorded []string
	stats, err := ApplyPendingMigrations(context.Background(), DBBootstrapOptions{
		RepoRoot: migrationRepo(t), Runner: migrationRunner(true, "1\n2\n", &recorded),
	})
	if err != nil || stats.MigrationsApplied != 1 || stats.MigrationsSkipped != 2 {
		t.Fatalf("stats=%+v err=%v", stats, err)
	}
	if len(recorded) != 1 || !strings.Contains(recorded[0], "'3', 'c'") {
		t.Fatalf("recorded %v", recorded)
	}
}

func TestApplyPendingMigrationsStopsWithoutHistory(t *testing.T) {
	var recorded []string
	_, err := ApplyPendingMigrations(context.Background(), DBBootstrapOptions{
		RepoRoot: migrationRepo(t), Runner: migrationRunner(true, "", &recorded),
	})
	if !errors.Is(err, ErrMigrationHistoryMissing) || len(recorded) != 0 {
		t.Fatalf("err=%v recorded=%v", err, recorded)
	}
}

func TestBaselineMigrationsMarksUpToVersion(t *testing.T) {
	var recorded []string
	opts := DBBootstrapOptions{RepoRoot: migrationRepo(t), Runner: migrationRunner(true, "1\n", &recorded)}
	if n, err := BaselineMigrations(context.Background(), opts, "2"); err != nil || n != 1 || len(recorded) != 1 {
		t.Fatalf("n=%d err=%v recorded=%v", n, err, recorded)
	}
	if _, err := BaselineMigrations(context.Background(), opts, "9"); err == nil {
		t.Fatal("unknown version accepted")
	}
}

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@localhost", "-c", "core.autocrlf=false"}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func putFile(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

func serverClone(t *testing.T) (string, string) {
	t.Helper()
	base := t.TempDir()
	dev, server := filepath.Join(base, "dev"), filepath.Join(base, "server")
	gitRun(t, base, "init", "-q", "-b", "main", dev)
	putFile(t, dev, "f.txt", "1\n2\n3\n4\n5\n6\n7\n8\n")
	putFile(t, dev, "gone.md", "dev only\n")
	gitRun(t, dev, "add", "-A")
	gitRun(t, dev, "commit", "-q", "-m", "one")
	gitRun(t, base, "clone", "-q", dev, server)
	return dev, server
}

func publish(t *testing.T, dev, body string) {
	t.Helper()
	putFile(t, dev, "f.txt", body)
	gitRun(t, dev, "rm", "-q", "gone.md")
	gitRun(t, dev, "add", "-A")
	gitRun(t, dev, "commit", "-q", "-m", "two")
}

func TestPullFastForwards(t *testing.T) {
	dev, server := serverClone(t)
	publish(t, dev, "new\n")
	before, after, err := GitSync{Root: server}.Pull(context.Background())
	if err != nil || before == after || readFile(t, server, "f.txt") != "new\n" {
		t.Fatalf("before=%s after=%s err=%v", before, after, err)
	}
	if _, err := os.Stat(filepath.Join(server, "gone.md")); !os.IsNotExist(err) {
		t.Fatal("removed file is still on the server")
	}
}

func TestPullKeepsServerEditThatDoesNotClash(t *testing.T) {
	dev, server := serverClone(t)
	publish(t, dev, "1\n2\n3\n4\n5\n6\n7\nnew\n")
	putFile(t, server, "f.txt", "server\n2\n3\n4\n5\n6\n7\n8\n")
	if _, _, err := (GitSync{Root: server}).Pull(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, server, "f.txt"); got != "server\n2\n3\n4\n5\n6\n7\nnew\n" {
		t.Fatalf("got %q", got)
	}
}

func TestPullPrefersNewVersionAndStashesClash(t *testing.T) {
	dev, server := serverClone(t)
	publish(t, dev, "new\n")
	putFile(t, server, "f.txt", "server\n")
	if _, _, err := (GitSync{Root: server}).Pull(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, server, "f.txt"); got != "new\n" {
		t.Fatalf("got %q", got)
	}
	if got := gitRun(t, server, "show", "stash@{0}:f.txt"); got != "server" {
		t.Fatalf("stash holds %q", got)
	}
}

func TestPullRefusesDivergedServerAndKeepsEdit(t *testing.T) {
	dev, server := serverClone(t)
	publish(t, dev, "new\n")
	putFile(t, server, "local.txt", "x\n")
	gitRun(t, server, "add", "-A")
	gitRun(t, server, "commit", "-q", "-m", "local")
	putFile(t, server, "f.txt", "server\n")
	if _, _, err := (GitSync{Root: server}).Pull(context.Background()); err == nil {
		t.Fatal("diverged history was accepted")
	}
	if got := readFile(t, server, "f.txt"); got != "server\n" {
		t.Fatalf("edit lost: %q", got)
	}
}

func TestFindInstallRoot(t *testing.T) {
	root := t.TempDir()
	tools := filepath.Join(root, "_output", "tools")
	for _, dir := range []string{tools, filepath.Join(root, ".git"), filepath.Join(root, "docker"), filepath.Join(root, "supabase", "migrations")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := FindInstallRoot(tools); ok {
		t.Fatal("found without a compose file")
	}
	putFile(t, filepath.Join(root, "docker"), "docker-compose.yml", "")
	if got, ok := FindInstallRoot("", t.TempDir(), tools); !ok || got != root {
		t.Fatalf("got %q %v", got, ok)
	}
}

func TestCheckStackOwner(t *testing.T) {
	root := t.TempDir()
	reply := func(out string, err error) CommandRunner {
		return func(context.Context, io.Reader, string, ...string) (string, error) { return out, err }
	}
	ctx := context.Background()
	if err := CheckStackOwner(ctx, reply(filepath.Join(root, "docker")+"\n", nil), root, "db"); err != nil {
		t.Fatal(err)
	}
	if err := CheckStackOwner(ctx, reply("", errors.New("no such object")), root, "db"); err != nil {
		t.Fatal(err)
	}
	if err := CheckStackOwner(ctx, reply(filepath.Join(root, "other", "docker"), nil), root, "db"); err == nil {
		t.Fatal("another folder's stack was accepted")
	}
}

func TestWaitServerStable(t *testing.T) {
	ctx := context.Background()
	steady := func(context.Context, io.Reader, string, ...string) (string, error) { return "running 0 t0", nil }
	if err := WaitServerStable(ctx, steady, 20*time.Millisecond, 2*time.Second, time.Millisecond); err != nil {
		t.Fatal(err)
	}
	n := 0
	looping := func(_ context.Context, _ io.Reader, _ string, args ...string) (string, error) {
		if args[0] == "logs" {
			return "panic: boom", nil
		}
		n++
		return "running " + strings.Repeat("1", n%7+1) + " t", nil
	}
	err := WaitServerStable(ctx, looping, 50*time.Millisecond, 200*time.Millisecond, time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "panic: boom") {
		t.Fatalf("err=%v", err)
	}
}

func TestPruneBackupsKeepsNewestAndOtherFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"bb_update_1.dump", "bb_update_2.dump", "bb_update_3.dump", "mcgame_0.sql"} {
		putFile(t, dir, name, "")
	}
	if err := pruneBackups(dir, 2); err != nil {
		t.Fatal(err)
	}
	left, _ := filepath.Glob(filepath.Join(dir, "*"))
	if len(left) != 3 {
		t.Fatalf("left %v", left)
	}
	if _, err := os.Stat(filepath.Join(dir, "bb_update_1.dump")); !os.IsNotExist(err) {
		t.Fatal("oldest backup was kept")
	}
}
