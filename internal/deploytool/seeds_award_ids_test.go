// FIX_105: zzz_fix43 numbers its item award rows by box position from 300000 up, so the owner of an id differs between
// servers that ran different versions of it. A later seed that inserts a fixed id below the reserved 356000 range
// stops the update with a duplicate key.
package deploytool

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestSeedsAfterFix43_DoNotFixAwardIDsInGeneratedRange(t *testing.T) {
	const firstGenerated, firstReserved = 300000, 356000
	repoRoot := filepath.Join("..", "..")
	raw, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(DefaultSeedManifestRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := ParseSeedManifest(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	insertRE := regexp.MustCompile(`(?is)insert\s+into\s+data\.data_tbl_item_award\b[^;]*;`)
	freshIDRE := regexp.MustCompile(`(?i)max\(id\)`)
	rowRE := regexp.MustCompile(`(?m)^\s*(?:values\s*)?\(\s*(\d+)\s*,`)

	after, checked := false, 0
	for _, entry := range entries {
		if entry.Filename == "zzz_fix43_gift_boxes_auto_match.sql" {
			after = true
			continue
		}
		if !after || entry.Action != "apply" {
			continue
		}
		sql, _, err := ReadNormalizedUTF8SQL(filepath.Join(repoRoot, "supabase", "seeds", entry.Filename))
		if err != nil {
			t.Fatal(err)
		}
		for _, stmt := range insertRE.FindAllString(StripSQLComments(sql), -1) {
			checked++
			if freshIDRE.MatchString(stmt) {
				continue
			}
			for _, m := range rowRE.FindAllStringSubmatch(strings.ReplaceAll(stmt, "VALUES (", "VALUES\n("), -1) {
				id, _ := strconv.Atoi(m[1])
				if id >= firstGenerated && id < firstReserved {
					t.Errorf("%s inserts fixed award id %d, which zzz_fix43 may have given to another box", entry.Filename, id)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no item award insert found after zzz_fix43")
	}
}
