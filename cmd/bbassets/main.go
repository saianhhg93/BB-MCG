// H5 picture tool: shows what the picture list holds and what this server lacks, and downloads it.
//
// bb-assets                          compare this server with the list in git, download nothing
// bb-assets -download                fetch what is missing (same step as bb-update)
// bb-assets -scan <url>              read the newer list of another server, download nothing
// bb-assets -scan <url> -download    fetch it, then replace the list in git once every picture is here
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"

	"mcgame-server/internal/deploytool"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "\n[LOI] %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	scan := flag.String("scan", "", "Doc danh sach hinh moi tu server nay (vi du https://ten-mien)")
	source := flag.String("h5-source", "", "Nguon tai hinh, cach nhau bang dau phay (mac dinh H5_ASSETS_SOURCE trong docker/.env)")
	download := flag.Bool("download", false, "Tai cac hinh con thieu")
	rate := flag.Int("rate", 10, "So file toi da moi giay")
	workers := flag.Int("workers", 6, "So file tai cung luc")
	rootFlag := flag.String("Root", "", "Thu muc cai dat (mac dinh tu tim)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	root, err := findRoot(*rootFlag)
	if err != nil {
		return err
	}
	env, _ := deploytool.ReadEnvMap(filepath.Join(root, "docker", ".env"))

	flagSource := *source
	if flagSource == "" {
		flagSource = *scan
	}
	sources, err := deploytool.H5Sources(flagSource, env)
	if err != nil {
		return err
	}

	var list *deploytool.H5Map
	if *scan != "" {
		scanFrom, err := deploytool.H5Sources(*scan, nil)
		if err != nil {
			return err
		}
		if list, err = deploytool.FetchH5Map(ctx, nil, scanFrom[0]); err != nil {
			return fmt.Errorf("khong doc duoc danh sach cua %s: %w", scanFrom[0], err)
		}
	} else if list, err = deploytool.LoadH5Map(root); err != nil {
		return fmt.Errorf("khong doc duoc danh sach hinh trong ma nguon: %w", err)
	}

	missing, err := deploytool.MissingH5Files(root, list)
	if err != nil {
		return err
	}
	report(root, list, missing)
	if !*download {
		if len(missing) > 0 {
			fmt.Println("\nChua tai gi. Them -download de tai.")
		}
		return nil
	}

	res, err := deploytool.SyncH5Assets(ctx, deploytool.H5SyncOptions{
		Root: root, Map: list, Sources: sources, Workers: *workers, RatePerSecond: *rate,
		Logf: func(f string, a ...any) { fmt.Printf("[H5] "+f+"\n", a...) },
	})
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("da dung theo yeu cau sau %d file; chay lai de tai tiep", res.Downloaded)
	}
	if err != nil {
		return err
	}
	if *scan != "" {
		if err := list.Save(root); err != nil {
			return err
		}
	}
	fmt.Printf("\n[OK] Du %d hinh H5, lan nay tai %d file.\n", res.Total, res.Downloaded)
	return nil
}

func findRoot(flagRoot string) (string, error) {
	starts := []string{}
	if strings.TrimSpace(flagRoot) != "" {
		starts = append(starts, flagRoot)
	} else {
		if cwd, err := os.Getwd(); err == nil {
			starts = append(starts, cwd)
		}
		if exe, err := os.Executable(); err == nil {
			starts = append(starts, filepath.Dir(exe))
		}
	}
	if root, ok := deploytool.FindInstallRoot(starts...); ok {
		return root, nil
	}
	return "", errors.New("khong tim thay thu muc cai dat BB MCG; hay them -Root <duong dan>")
}

type group struct {
	name        string
	files, need int
	bytes, left int64
}

func report(root string, list *deploytool.H5Map, missing []deploytool.H5File) {
	groups := map[string]*group{}
	at := func(path string) *group {
		parts := strings.Split(path, "/")
		name := strings.Join(parts[:min(len(parts)-1, 1)], "/")
		if parts[0] == "res" {
			name = strings.Join(parts[:min(len(parts)-1, 3)], "/")
		}
		if groups[name] == nil {
			groups[name] = &group{name: name}
		}
		return groups[name]
	}
	var left int64
	for _, f := range list.Files {
		g := at(f.Path)
		g.files++
		g.bytes += f.Size
	}
	for _, f := range missing {
		g := at(f.Path)
		g.need++
		g.left += f.Size
		left += f.Size
	}
	sorted := make([]*group, 0, len(groups))
	for _, g := range groups {
		sorted = append(sorted, g)
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].bytes > sorted[j].bytes })

	const mb = 1024 * 1024
	fmt.Printf("Thu muc: %s\nPhien ban danh sach: %s\n\n", filepath.Join(root, filepath.FromSlash(deploytool.H5AssetsDir)), list.Version)
	fmt.Printf("%-26s %8s %10s %8s %10s\n", "Nhom", "File", "MB", "Thieu", "MB thieu")
	for _, g := range sorted {
		fmt.Printf("%-26s %8d %10.1f %8d %10.1f\n", g.name, g.files, float64(g.bytes)/mb, g.need, float64(g.left)/mb)
	}
	fmt.Printf("%-26s %8d %10.1f %8d %10.1f\n", "TONG", len(list.Files), float64(list.TotalBytes())/mb, len(missing), float64(left)/mb)
}
