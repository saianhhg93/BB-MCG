// Creates a dashboard admin, or sets a new password for one: bb-admin -email you@example.com
// The password is read from the keyboard, so it does not stay in the shell history.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mcgame-server/internal/deploytool"
)

func main() {
	err := run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[LOI] %v\n", err)
	}
	if deploytool.OwnsConsole() {
		fmt.Print("\nNhan Enter de dong cua so...")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
	if err != nil {
		os.Exit(1)
	}
}

func run() error {
	dir := flag.String("dir", "", "Thu muc cai dat BB MCG (mac dinh tu tim)")
	email := flag.String("email", "", "Email dang nhap dashboard")
	hardenOnly := flag.Bool("harden-only", false, "Chi thay cac khoa bi mat mac dinh trong docker/.env")
	flag.Parse()

	starts := []string{*dir}
	if *dir == "" {
		cwd, _ := os.Getwd()
		starts = []string{cwd}
		if exe, err := os.Executable(); err == nil {
			starts = append(starts, filepath.Dir(exe))
		}
	}
	root, ok := deploytool.FindInstallRoot(starts...)
	if !ok {
		return errors.New("khong tim thay thu muc cai dat; hay them -dir <duong dan>")
	}
	if *hardenOnly {
		changed, err := deploytool.HardenEnv(root)
		if err == nil {
			fmt.Printf("[OK] Da thay %d gia tri mac dinh trong docker/.env.\n", len(changed))
		}
		return err
	}
	env, err := deploytool.ReadEnvMap(filepath.Join(root, "docker", ".env"))
	if err != nil {
		return err
	}
	ctx := context.Background()
	if err := deploytool.CheckStackOwner(ctx, nil, root, "supabase-db"); err != nil {
		return err
	}

	reader := bufio.NewReader(os.Stdin)
	account := deploytool.AdminAccount{Email: *email}
	if account.Email == "" {
		account.Email = prompt(reader, "Email quan tri: ")
	}
	account.Password = prompt(reader, fmt.Sprintf("Mat khau (it nhat %d ky tu): ", deploytool.MinAdminPasswordLength))

	port := env["API_GW_HTTP_PORT"]
	if port == "" {
		port = env["KONG_HTTP_PORT"]
	}
	if port == "" {
		port = "8000"
	}
	db := deploytool.DBBootstrapOptions{RepoRoot: root, DBName: env["POSTGRES_DB"]}
	created, err := deploytool.EnsureDashboardAdmin(ctx, db, "http://127.0.0.1:"+port, env["SERVICE_ROLE_KEY"], account)
	if err != nil {
		return err
	}
	if created {
		fmt.Println("[OK] Da tao tai khoan quan tri.")
	} else {
		fmt.Println("[OK] Da dat lai mat khau va cap quyen quan tri.")
	}
	return nil
}

func prompt(r *bufio.Reader, label string) string {
	fmt.Print(label)
	line, _ := r.ReadString('\n')
	return strings.TrimRight(line, "\r\n")
}
