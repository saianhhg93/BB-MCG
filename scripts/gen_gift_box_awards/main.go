// Gift box audit and award generator (FIX_43).
//
// The tool reads the live compose database, decides from the name and description of every openable package what
// it must contain, and writes two deterministic files:
//   - an idempotent seed that replaces the award rows of the boxes it owns;
//   - an audit report with the group of every box, the preserved boxes and everything that stayed ambiguous.
//
// It never writes to the database. The connection string comes from DATABASE_URL or docker/.env and is not printed.
//
// Usage: bin/gen_gift_box_awards.exe [-out supabase/seeds/...sql] [-report docs/reports/...md]
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

func main() {
	out := flag.String("out", "supabase/seeds/zzz_fix43_gift_boxes_auto_match.sql", "seed file to write")
	report := flag.String("report", "docs/reports/FIX_43_GIFT_BOX_AUDIT.md", "audit report to write")
	explain := flag.String("explain", "", "optional TSV with the decision taken for every box")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	world, err := loadWorld(ctx)
	if err != nil {
		log.Fatalf("load game data: %v", err)
	}
	audit := newClassifier(world).run()

	if err := writeFile(*out, renderSeed(world, audit)); err != nil {
		log.Fatalf("write seed: %v", err)
	}
	if err := writeFile(*report, renderReport(world, audit)); err != nil {
		log.Fatalf("write report: %v", err)
	}
	if *explain != "" {
		if err := writeFile(*explain, renderExplain(world, audit)); err != nil {
			log.Fatalf("write explain: %v", err)
		}
	}
	fmt.Print(renderSummary(audit))
}

func writeFile(path, content string) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
