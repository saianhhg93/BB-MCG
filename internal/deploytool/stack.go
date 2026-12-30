// Docker side of the updater: stack ownership check, database backup and health check.
package deploytool

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	serverContainer = "mcgame-server"
	backupPrefix    = "bb_update_"
	backupSuffix    = ".dump"
	backupsKept     = 5
)

func CheckStackOwner(ctx context.Context, runner CommandRunner, root, container string) error {
	if runner == nil {
		runner = execCommandRunner
	}
	out, err := runner(ctx, nil, "docker", "inspect", "-f", `{{index .Config.Labels "com.docker.compose.project.working_dir"}}`, container)
	owner := strings.TrimSpace(out)
	if err != nil || owner == "" {
		return nil
	}
	want := filepath.Join(root, "docker")
	if strings.EqualFold(filepath.Clean(owner), filepath.Clean(want)) {
		return nil
	}
	return fmt.Errorf("server dang chay thuoc thu muc %s, khong phai %s; hay chay bb-update trong dung thu muc do", owner, want)
}

func BackupDatabase(ctx context.Context, opts DBBootstrapOptions, now time.Time) (string, error) {
	opts = normalizeDBBootstrapOptions(opts)
	if err := WaitForPostgresReady(ctx, opts); err != nil {
		return "", err
	}
	dir := filepath.Join(opts.RepoRoot, "docker", "backups")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, backupPrefix+now.Format("20060102_150405")+backupSuffix)
	tmp := path + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp)
	var stderr strings.Builder
	cmd := exec.CommandContext(ctx, "docker", "exec", opts.ContainerName, "pg_dump", "-U", opts.DBUser, "-d", opts.DBName, "-Fc")
	cmd.Stdout = out
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	closeErr := out.Close()
	if runErr != nil {
		return "", fmt.Errorf("pg_dump that bai: %w: %s", runErr, strings.TrimSpace(stderr.String()))
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	return path, pruneBackups(dir, backupsKept)
}

func pruneBackups(dir string, keep int) error {
	names, err := filepath.Glob(filepath.Join(dir, backupPrefix+"*"+backupSuffix))
	if err != nil {
		return err
	}
	sort.Strings(names)
	for len(names) > keep {
		if err := os.Remove(names[0]); err != nil {
			return err
		}
		names = names[1:]
	}
	return nil
}

func WaitServerStable(ctx context.Context, runner CommandRunner, need, limit, poll time.Duration) error {
	if runner == nil {
		runner = execCommandRunner
	}
	deadline := time.Now().Add(limit)
	last := ""
	since := time.Now()
	for time.Now().Before(deadline) {
		out, err := runner(ctx, nil, "docker", "inspect", "-f", "{{.State.Status}} {{.RestartCount}} {{.State.StartedAt}}", serverContainer)
		state := strings.TrimSpace(out)
		if err != nil || !strings.HasPrefix(state, "running ") {
			state = ""
		}
		if state == "" || state != last {
			since = time.Now()
		}
		last = state
		if state != "" && time.Since(since) >= need {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(poll):
		}
	}
	logs, _ := runner(ctx, nil, "docker", "logs", "--tail", "40", serverContainer)
	return fmt.Errorf("%s khong chay on dinh sau %s\n%s", serverContainer, limit, logs)
}
