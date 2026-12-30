// Brings names, pictures, descriptions and stats that were edited in the dashboard into the Flash and H5 game files: bb-client
// Running it again changes nothing. bb-client -revert puts back the files from before the last change.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"mcgame-server/internal/deploytool"
)

func main() {
	noPause := flag.Bool("no-pause", false, "Khong cho nhan Enter khi ket thuc")
	dir := flag.String("dir", "", "Thu muc cai dat BB MCG (mac dinh tu tim)")
	revert := flag.Bool("revert", false, "Tra lai file game truoc lan cap nhat gan nhat")
	flag.Parse()

	err := run(*dir, *revert)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[LOI] %v\n", err)
	}
	if !*noPause && deploytool.OwnsConsole() {
		fmt.Print("\nNhan Enter de dong cua so...")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
	if err != nil {
		os.Exit(1)
	}
}

func run(dir string, revert bool) error {
	starts := []string{dir}
	if dir == "" {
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
	if revert {
		backup, err := deploytool.RestoreClientData(root)
		if err == nil {
			fmt.Printf("[OK] Da tra lai file game tu %s\n", backup)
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
	res, err := deploytool.PublishClientData(ctx, deploytool.DBBootstrapOptions{RepoRoot: root, DBName: env["POSTGRES_DB"]}, time.Now())
	if err != nil {
		return err
	}
	if len(res.Files) == 0 {
		fmt.Printf("[OK] Game da dung voi dashboard (%d dong da sua), khong co gi can cap nhat.\n", res.Edited)
		return nil
	}
	fmt.Printf("[OK] Da cap nhat: Flash %d dong, H5 %d dong.\n", res.Flash, res.H5)
	for _, file := range res.Files {
		fmt.Printf("     %s\n", file)
	}
	fmt.Println("Nguoi choi can tai lai trang (H5) hoac mo lai game (Flash) de thay thay doi.")
	return nil
}
