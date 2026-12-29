// Package giftseed reads gift box rows straight out of the committed seed files, so the regression tests of the
// item service and of the RPC handlers run against the content that is really shipped. Only tests import it.
package giftseed

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"mcgame-server/internal/gamedata/models"
)

const (
	RuneBags      = "zzz_fix57_deco_mystery_instances_fairy.sql"
	AutoMatch     = "zzz_fix43_gift_boxes_auto_match.sql"
	NewbieBoxes   = "zzz_fix44_newbie_and_equip_gift_boxes.sql"
	SkillKeys     = "zzz_fix45_skill_keys_and_spirit_shard.sql"
	SpecificBox   = "zzz_fix46_gift_boxes_specific_fixes.sql"
	FairyWings    = "zzz_fix33_fairy_wing_boxes_and_stat_features.sql"
	WrongPetGifts = "zzz_fix88_wrong_pet_gifts.sql"

	defaultRowIDBase = 900000
)

var (
	rowPattern     = regexp.MustCompile(`\((\d+),\s*(\d+),\s*(\d+),\s*(\d+),\s*(\d+),\s*(\d+),\s*(\d+),(?:\s*\d+,)?\s*'(\{[^']*\})'`)
	runeRowPattern = regexp.MustCompile(`\((\d+),(\d+),(\d+),(\d+),(\d+),(\d+),'(\{[^']*\})'\)`)
	defaultBoxes   = regexp.MustCompile(`(?s)unnest\(array\[(.*?)\]\)`)
	defaultPool    = regexp.MustCompile(`(?s)cross join \(values(.*?)\) as pool`)
	poolRowPattern = regexp.MustCompile(`\((\d+),(\d+),(\d+),(\d+),'(\{[^']*\})'\)`)
)

func Read(t testing.TB, name string) string {
	t.Helper()
	_, self, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the repository")
	}
	path := filepath.Join(filepath.Dir(self), "..", "..", "..", "supabase", "seeds", name)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read seed: %v", err)
	}
	return string(raw)
}

func Rows(t testing.TB, name string, boxIDs ...int) []models.ItemAwardTemplate {
	t.Helper()
	text := Read(t, name)
	wanted := make(map[int]bool, len(boxIDs))
	for _, id := range boxIDs {
		wanted[id] = true
	}
	var rows []models.ItemAwardTemplate
	for _, m := range rowPattern.FindAllStringSubmatch(text, -1) {
		if len(wanted) > 0 && !wanted[number(m[2])] {
			continue
		}
		rows = append(rows, models.ItemAwardTemplate{
			ID: int64(number(m[1])), ItemID: float64(number(m[2])), AwardID: float64(number(m[3])), Type: float64(number(m[4])),
			Count: float64(number(m[5])), Rate: float64(number(m[6])), Quality: float64(number(m[7])), Payload: payload(t, m[8]),
		})
	}
	if name == RuneBags {
		for _, m := range runeRowPattern.FindAllStringSubmatch(text, -1) {
			if len(wanted) == 0 || wanted[number(m[2])] {
				rows = append(rows, models.ItemAwardTemplate{
					ID: int64(number(m[1])), ItemID: float64(number(m[2])), AwardID: float64(number(m[3])), Type: float64(number(m[4])),
					Count: float64(number(m[5])), Rate: float64(number(m[6])), Payload: payload(t, m[7]),
				})
			}
		}
	}
	return append(rows, defaultRows(t, text, wanted)...)
}

func DefaultBoxIDs(t testing.TB) []int {
	t.Helper()
	var ids []int
	if m := defaultBoxes.FindStringSubmatch(Read(t, AutoMatch)); m != nil {
		for _, field := range strings.Split(m[1], ",") {
			ids = append(ids, number(strings.TrimSpace(field)))
		}
	}
	return ids
}

func defaultRows(t testing.TB, text string, wanted map[int]bool) []models.ItemAwardTemplate {
	boxes, pool := defaultBoxes.FindStringSubmatch(text), defaultPool.FindStringSubmatch(text)
	if boxes == nil || pool == nil {
		return nil
	}
	var rows []models.ItemAwardTemplate
	for _, field := range strings.Split(boxes[1], ",") {
		boxID := number(strings.TrimSpace(field))
		if len(wanted) > 0 && !wanted[boxID] {
			continue
		}
		for _, m := range poolRowPattern.FindAllStringSubmatch(pool[1], -1) {
			rows = append(rows, models.ItemAwardTemplate{
				ID: int64(defaultRowIDBase + boxID*100 + number(m[1])), ItemID: float64(boxID), AwardID: float64(number(m[2])), Type: 29,
				Count: float64(number(m[3])), Rate: 100, Quality: float64(number(m[4])), Payload: payload(t, m[5]),
			})
		}
	}
	return rows
}

func payload(t testing.TB, raw string) map[string]interface{} {
	fields := make(map[string]interface{})
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		t.Fatalf("payload %s: %v", raw, err)
	}
	return fields
}

func number(text string) int {
	n, _ := strconv.Atoi(text)
	return n
}
