// Domain medal tests covering all 16 engrave sets x 10 levels against real TBL_MEDAL data and legacy normalization idempotence.
package medal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type rawMedalDump struct {
	Records []struct {
		ID       string `json:"id"`
		BasicTid string `json:"basicTid"`
		Clevel   string `json:"clevel"`
		Desc     string `json:"desc"`
		Exp      string `json:"exp"`
		IconCode string `json:"iconCode"`
		JoinTid  string `json:"joinTid"`
		Level    string `json:"level"`
		Name     string `json:"name"`
		Preflag  string `json:"preflag"`
		PropType string `json:"propType"`
		PropVal  string `json:"propVal"`
		Q        string `json:"q"`
		Sid      string `json:"sid"`
		UpExp    string `json:"upExp"`
	} `json:"records"`
}

func loadRealMedalData(t *testing.T) (*gamedata.Manager, []*models.MedalTemplate) {
	t.Helper()
	path := filepath.Join("..", "..", "..", "docs", "database", "game_data", "TBL_MEDAL.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read TBL_MEDAL.json: %v", err)
	}
	var dump rawMedalDump
	if err := json.Unmarshal(data, &dump); err != nil {
		t.Fatalf("unmarshal TBL_MEDAL.json: %v", err)
	}
	parseF := func(s string) float64 {
		if s == "" {
			return 0
		}
		v, _ := strconv.ParseFloat(s, 64)
		return v
	}
	rows := make([]json.RawMessage, 0, len(dump.Records))
	all := make([]*models.MedalTemplate, 0, len(dump.Records))
	for _, r := range dump.Records {
		id, _ := strconv.ParseInt(r.ID, 10, 64)
		tpl := &models.MedalTemplate{
			ID:       id,
			BasicTid: parseF(r.BasicTid),
			Clevel:   parseF(r.Clevel),
			Desc:     r.Desc,
			Exp:      parseF(r.Exp),
			IconCode: parseF(r.IconCode),
			JoinTid:  r.JoinTid,
			Level:    parseF(r.Level),
			Name:     r.Name,
			Preflag:  parseF(r.Preflag),
			PropType: parseF(r.PropType),
			PropVal:  parseF(r.PropVal),
			Q:        parseF(r.Q),
			Sid:      parseF(r.Sid),
			UpExp:    parseF(r.UpExp),
		}
		raw, _ := json.Marshal(tpl)
		rows = append(rows, raw)
		all = append(all, tpl)
	}
	mgr := gamedata.NewManager(nil, zap.NewNop())
	if err := mgr.GetCache().LoadTable(models.TableMedal, rows); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	return mgr, all
}

func TestComputeEngrave_All16SetsBy10LevelsRealData(t *testing.T) {
	mgr, all := loadRealMedalData(t)

	type basicLvKey struct {
		basic int
		sid   int
		lv    int
	}
	byBasicLv := map[basicLvKey]int{}
	engraveSets := map[string]int{}
	engraveRows := make([]*models.MedalTemplate, 0, 160)
	for _, tpl := range all {
		if IsEquipSlot(int(tpl.Sid)) && int(tpl.BasicTid) > 0 && tpl.ID < 542 {
			byBasicLv[basicLvKey{basic: int(tpl.BasicTid), sid: int(tpl.Sid), lv: int(tpl.Level)}] = int(tpl.ID)
		}
		if IsEngraveMedal(tpl) {
			engraveSets[tpl.JoinTid]++
			engraveRows = append(engraveRows, tpl)
		}
	}
	if len(engraveSets) != 16 || len(engraveRows) != 160 {
		t.Fatalf("real engrave data: sets=%d rows=%d, want 16 sets / 160 rows", len(engraveSets), len(engraveRows))
	}

	for _, row := range engraveRows {
		parts := strings.Split(strings.Trim(row.JoinTid, "|"), "|")
		if len(parts) != 5 {
			t.Fatalf("engrave %d bad joinTid %q", row.ID, row.JoinTid)
		}
		baseSlot := PetBaseSlot
		if int(row.Sid) == CharEngraveSlot {
			baseSlot = CharBaseSlot
		}
		targetLv := int(row.Level)
		bag := map[int]BagEntry{}
		for i, p := range parts {
			basicID, _ := strconv.Atoi(p)
			slot := baseSlot + i + 1
			lv := targetLv
			if i > 0 && lv < 10 {
				lv = targetLv + 1
			}
			tid := byBasicLv[basicLvKey{basic: basicID, sid: slot, lv: lv}]
			if tid == 0 {
				t.Fatalf("engrave %d (%s lv %d): missing member basic=%d slot=%d lv=%d", row.ID, row.Name, targetLv, basicID, slot, lv)
			}
			bag[slot] = BagEntry{I: slot, T: tid, N: 1}
		}
		got := ComputeEngrave(bag, baseSlot, mgr)
		if got != int(row.ID) {
			t.Fatalf("engrave %s lv %d (join=%s): got %d, want %d", row.Name, targetLv, row.JoinTid, got, row.ID)
		}
	}
}

func TestNormalizeState_LegacyCasesIdempotent(t *testing.T) {
	mgr, _ := loadRealMedalData(t)

	t.Run("equip stack > 1 moves excess to bag", func(t *testing.T) {
		st := DefaultState()
		st.Bag[1001] = BagEntry{I: 1001, T: 155, N: 4}
		if !NormalizeState(st, mgr) {
			t.Fatalf("first pass should report changed")
		}
		if st.Bag[1001].N != 1 || st.Bag[1].T != 155 || st.Bag[1].N != 3 {
			t.Fatalf("after pass 1: equip=%+v bag1=%+v", st.Bag[1001], st.Bag[1])
		}
		if NormalizeState(st, mgr) {
			t.Fatalf("second pass must be idempotent (changed=false)")
		}
		if st.Bag[1001].N != 1 || st.Bag[1].N != 3 {
			t.Fatalf("after pass 2: equip=%+v bag1=%+v", st.Bag[1001], st.Bag[1])
		}
	})

	t.Run("equip wrong sid returns to bag", func(t *testing.T) {
		st := DefaultState()
		st.Bag[1001] = BagEntry{I: 1001, T: 1, N: 2}
		if !NormalizeState(st, mgr) {
			t.Fatalf("first pass should report changed")
		}
		if _, exists := st.Bag[1001]; exists {
			t.Fatalf("wrong-sid slot 1001 should have been moved to bag")
		}
		if st.Bag[1].T != 1 || st.Bag[1].N != 2 {
			t.Fatalf("bag[1] = %+v, want {1,1,2}", st.Bag[1])
		}
		if NormalizeState(st, mgr) {
			t.Fatalf("second pass must be idempotent")
		}
	})

	t.Run("legacy normal medal in petBuff and charBuff returned once", func(t *testing.T) {
		st := DefaultState()
		st.PetBuffT = 155
		st.CharBuffT = 317
		if !NormalizeState(st, mgr) {
			t.Fatalf("first pass should report changed")
		}
		if st.PetBuffT != 0 || st.CharBuffT != 0 {
			t.Fatalf("buffs should reset to computed 0, got pet=%d char=%d", st.PetBuffT, st.CharBuffT)
		}
		if st.Bag[1].T != 155 || st.Bag[1].N != 1 || st.Bag[2].T != 317 || st.Bag[2].N != 1 {
			t.Fatalf("returned medals = bag[1]=%+v bag[2]=%+v", st.Bag[1], st.Bag[2])
		}
		if NormalizeState(st, mgr) {
			t.Fatalf("second pass must not return a second copy")
		}
		if st.Bag[1].N != 1 || st.Bag[2].N != 1 {
			t.Fatalf("counts duplicated on second pass: bag[1]=%+v bag[2]=%+v", st.Bag[1], st.Bag[2])
		}
	})

	t.Run("full bag preserves legacy items without deletion and illegal equip grants no stats", func(t *testing.T) {
		st := DefaultState()
		for slot := 1; slot <= BagMaxID; slot++ {
			st.Bag[slot] = BagEntry{I: slot, T: 12, N: 1}
		}
		st.Bag[1001] = BagEntry{I: 1001, T: 1, N: 3}
		st.PetBuffT = 155

		NormalizeState(st, mgr)
		if st.Bag[1001].T != 1 || st.Bag[1001].N != 3 {
			t.Fatalf("full bag must preserve unmovable wrong-sid equip, got %+v", st.Bag[1001])
		}
		if st.PetBuffT != 155 {
			t.Fatalf("full bag must preserve unreturnable legacy petBuff, got %d", st.PetBuffT)
		}
		NormalizeState(st, mgr)
		if st.Bag[1001].N != 3 || st.PetBuffT != 155 {
			t.Fatalf("second pass on full bag mutated state: equip=%+v petBuff=%d", st.Bag[1001], st.PetBuffT)
		}
		if ids := ActiveEquippedMedalIDs(st.ToPersist(), PetBaseSlot, mgr); len(ids) != 0 {
			t.Fatalf("illegal equip and unreturnable legacy buff must not contribute to stats, got %v", ids)
		}
	})
}
