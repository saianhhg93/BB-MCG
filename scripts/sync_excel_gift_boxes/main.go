// CLI entrypoint for cross-checking and syncing Excel gift box configuration.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
)

func resolveDSN(flagDSN string) (string, error) {
	if strings.TrimSpace(flagDSN) != "" {
		return flagDSN, nil
	}
	if envDSN := strings.TrimSpace(os.Getenv("DATABASE_URL")); envDSN != "" {
		return envDSN, nil
	}
	f, err := os.Open("docker/.env")
	if err != nil {
		return "", fmt.Errorf("cannot open docker/.env and DATABASE_URL is empty: %w", err)
	}
	defer f.Close()

	pass := ""
	port := "54322"
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			k = strings.TrimSpace(k)
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			switch k {
			case "POSTGRES_PASSWORD":
				pass = v
			case "POSTGRES_DIRECT_PORT":
				if v != "" {
					port = v
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	if pass == "" {
		return "", fmt.Errorf("POSTGRES_PASSWORD not found in docker/.env")
	}
	return fmt.Sprintf("postgres://postgres:%s@127.0.0.1:%s/postgres?sslmode=disable", url.QueryEscape(pass), port), nil
}

func main() {
	xlsxPath := flag.String("xlsx", "docs/Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx", "path to Excel workbook")
	dsnFlag := flag.String("dsn", "", "PostgreSQL connection string")
	mode := flag.String("mode", "audit", "execution mode: audit | sync")
	outSQL := flag.String("out", "supabase/seeds/zz_excel_gift_boxes_override.sql", "output SQL seed path for sync mode")
	boxIDsOut := flag.String("box-ids-out", "bin/excel_box_ids.txt", "output path for distinct Excel box IDs")
	flag.Parse()

	if *mode != "audit" && *mode != "sync" {
		fmt.Fprintf(os.Stderr, "unsupported mode: %s\n", *mode)
		os.Exit(1)
	}

	dsn, err := resolveDSN(*dsnFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve dsn: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect db: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	if *mode == "sync" {
		if err := runSync(ctx, conn, *xlsxPath, *outSQL, *boxIDsOut); err != nil {
			fmt.Fprintf(os.Stderr, "sync failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	conflicts, err := runAudit(ctx, conn, *xlsxPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "audit failed: %v\n", err)
		os.Exit(1)
	}
	if conflicts > 0 {
		os.Exit(2)
	}
}
