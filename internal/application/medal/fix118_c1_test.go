// FIX_118 Track C1 tests for medal equip rules, auto-engrave, and legacy state normalization.
package medal

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type stubCharReader struct {
	level int
}

func (r stubCharReader) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return &domainchar.Character{ID: 1, Level: r.level}, nil
}

type rawMedalExport struct {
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

func loadRealMedalManager(t *testing.T) *gamedata.Manager {
	t.Helper()
	path := filepath.Join("..", "..", "..", "docs", "database", "game_data", "TBL_MEDAL.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read TBL_MEDAL.json: %v", err)
	}
	var dump rawMedalExport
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
	for _, r := range dump.Records {
		id, _ := strconv.ParseInt(r.ID, 10, 64)
		tpl := models.MedalTemplate{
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
		raw, err := json.Marshal(tpl)
		if err != nil {
			t.Fatalf("marshal medal %d: %v", id, err)
		}
		rows = append(rows, raw)
	}
	mgr := gamedata.NewManager(nil, zap.NewNop())
	if err := mgr.GetCache().LoadTable(models.TableMedal, rows); err != nil {
		t.Fatalf("LoadTable(TBL_MEDAL): %v", err)
	}
	return mgr
}

func TestFix118C1_Red_BaKhiEngraveActivatesAndClears(t *testing.T) {
	mgr := loadRealMedalManager(t)
	svc := NewService(newFakeRepo(), mgr, zap.NewNop())
	ctx := context.Background()

	seed := defaultState()
	seed.Bag[1] = BagEntry{I: 1, T: 158, N: 1}
	seed.Bag[2] = BagEntry{I: 2, T: 6, N: 1}
	seed.Bag[3] = BagEntry{I: 3, T: 127, N: 1}
	seed.Bag[4] = BagEntry{I: 4, T: 39, N: 1}
	seed.Bag[5] = BagEntry{I: 5, T: 61, N: 1}
	if err := svc.saveState(ctx, 1, seed); err != nil {
		t.Fatalf("saveState: %v", err)
	}

	var lastRes *MoveResult
	var err error
	for idx, dst := range []int{1001, 1002, 1003, 1004, 1005} {
		lastRes, err = svc.MoveMedal(ctx, 1, idx+1, dst)
		if err != nil {
			t.Fatalf("equip slot %d -> %d: %v", idx+1, dst, err)
		}
	}
	if lastRes.PetJoinTid != 178 {
		t.Fatalf("after equipping Bá Khí (3,5,5,5,5): PetJoinTid=%d, want 178", lastRes.PetJoinTid)
	}
	info, err := svc.GetInfo(ctx, 1)
	if err != nil {
		t.Fatalf("GetInfo: %v", err)
	}
	pb, _ := info["petBuff"].(map[string]interface{})
	if pb["t"] != 178 {
		t.Fatalf("GetInfo petBuff.t=%v, want 178", pb["t"])
	}

	unRes, err := svc.MoveMedal(ctx, 1, 1001, 1)
	if err != nil {
		t.Fatalf("unequip 1001 -> 1: %v", err)
	}
	if unRes.PetJoinTid != 0 {
		t.Fatalf("after unequipping 1001: PetJoinTid=%d, want 0", unRes.PetJoinTid)
	}
	info, _ = svc.GetInfo(ctx, 1)
	pb, _ = info["petBuff"].(map[string]interface{})
	if pb["t"] != 0 {
		t.Fatalf("GetInfo petBuff.t after unequip=%v, want 0", pb["t"])
	}
}

func TestFix118C1_Red_EngraveLevelZeroAndMismatchDoNotActivate(t *testing.T) {
	mgr := loadRealMedalManager(t)
	svc := NewService(newFakeRepo(), mgr, zap.NewNop())
	ctx := context.Background()

	seedZero := defaultState()
	seedZero.Bag[1] = BagEntry{I: 1, T: 155, N: 1}
	seedZero.Bag[2] = BagEntry{I: 2, T: 6, N: 1}
	seedZero.Bag[3] = BagEntry{I: 3, T: 127, N: 1}
	seedZero.Bag[4] = BagEntry{I: 4, T: 39, N: 1}
	seedZero.Bag[5] = BagEntry{I: 5, T: 61, N: 1}
	seedZero.PetBuffT = 176
	_ = svc.saveState(ctx, 1, seedZero)

	var res *MoveResult
	var err error
	for idx, dst := range []int{1001, 1002, 1003, 1004, 1005} {
		res, err = svc.MoveMedal(ctx, 1, idx+1, dst)
		if err != nil {
			t.Fatalf("equip level-0 set %d -> %d: %v", idx+1, dst, err)
		}
	}
	if res.PetJoinTid != 0 {
		t.Fatalf("level-0 member must not activate engrave: got PetJoinTid=%d, want 0", res.PetJoinTid)
	}

	seedMismatch := defaultState()
	seedMismatch.Bag[1] = BagEntry{I: 1, T: 158, N: 1}
	seedMismatch.Bag[2] = BagEntry{I: 2, T: 17, N: 1}
	seedMismatch.Bag[3] = BagEntry{I: 3, T: 127, N: 1}
	seedMismatch.Bag[4] = BagEntry{I: 4, T: 39, N: 1}
	seedMismatch.Bag[5] = BagEntry{I: 5, T: 61, N: 1}
	seedMismatch.PetBuffT = 178
	_ = svc.saveState(ctx, 2, seedMismatch)

	for idx, dst := range []int{1001, 1002, 1003, 1004, 1005} {
		res, err = svc.MoveMedal(ctx, 2, idx+1, dst)
		if err != nil {
			t.Fatalf("equip mismatched set %d -> %d: %v", idx+1, dst, err)
		}
	}
	if res.PetJoinTid != 0 {
		t.Fatalf("mismatched 5-slot set must not activate engrave: got PetJoinTid=%d, want 0", res.PetJoinTid)
	}
}

func TestFix118C1_Red_DragStackToEngraveRefused(t *testing.T) {
	mgr := loadRealMedalManager(t)
	svc := NewService(newFakeRepo(), mgr, zap.NewNop())
	ctx := context.Background()

	seed := defaultState()
	seed.Bag[1] = BagEntry{I: 1, T: 317, N: 5}
	_ = svc.saveState(ctx, 1, seed)

	if _, err := svc.MoveMedal(ctx, 1, 1, 2006); err == nil {
		t.Fatalf("dragging stack of 5 into 2006 must be refused, got nil error")
	}
	st, _ := svc.loadState(ctx, 1)
	if st.Bag[1].N != 5 || st.Bag[1].T != 317 {
		t.Fatalf("stack in bag[1] after refused engrave drag = %+v, want {1,317,5}", st.Bag[1])
	}
	if st.CharBuffT != 0 {
		t.Fatalf("charBuff.t = %d, want 0", st.CharBuffT)
	}
}

func TestFix118C1_Red_EquipSingleFromStackAndRejectInvalidSid(t *testing.T) {
	mgr := loadRealMedalManager(t)
	svc := NewService(newFakeRepo(), mgr, zap.NewNop())
	ctx := context.Background()

	seed := defaultState()
	seed.Bag[1] = BagEntry{I: 1, T: 155, N: 5}
	seed.Bag[2] = BagEntry{I: 2, T: 1, N: 2}
	seed.Bag[3] = BagEntry{I: 3, T: 317, N: 1}
	_ = svc.saveState(ctx, 1, seed)

	if _, err := svc.MoveMedal(ctx, 1, 1, 1001); err != nil {
		t.Fatalf("equip 155 from stack of 5 -> 1001: %v", err)
	}
	st, _ := svc.loadState(ctx, 1)
	if st.Bag[1001].N != 1 || st.Bag[1].N != 4 {
		t.Fatalf("after equip from stack of 5: slot1001=%+v bag1=%+v, want N=1 and N=4", st.Bag[1001], st.Bag[1])
	}

	if _, err := svc.MoveMedal(ctx, 1, 2, 1001); err == nil {
		t.Fatalf("wrong sid (1002 into 1001) must be refused")
	}
	if _, err := svc.MoveMedal(ctx, 1, 3, 1001); err == nil {
		t.Fatalf("char medal (2001) into pet slot (1001) must be refused")
	}
	if _, err := svc.MoveMedal(ctx, 1, 1001, 2001); err == nil {
		t.Fatalf("pet equip (1001) into char equip (2001) must be refused")
	}
}

func TestFix118C1_Red_UnequipPetMedalPushType2AndPetJoinTid(t *testing.T) {
	mgr := loadRealMedalManager(t)
	svc := NewService(newFakeRepo(), mgr, zap.NewNop())
	ctx := context.Background()

	seed := defaultState()
	seed.Bag[1001] = BagEntry{I: 1001, T: 158, N: 1}
	seed.Bag[1002] = BagEntry{I: 1002, T: 6, N: 1}
	seed.Bag[1003] = BagEntry{I: 1003, T: 127, N: 1}
	seed.Bag[1004] = BagEntry{I: 1004, T: 39, N: 1}
	seed.Bag[1005] = BagEntry{I: 1005, T: 61, N: 1}
	seed.PetBuffT = 178
	_ = svc.saveState(ctx, 1, seed)

	res, err := svc.MoveMedal(ctx, 1, 1001, 10)
	if err != nil {
		t.Fatalf("unequip pet 1001 -> 10: %v", err)
	}
	if res.Type != moveTypePet {
		t.Fatalf("unequip pet medal Type=%d, want %d (pet)", res.Type, moveTypePet)
	}
	if res.PetJoinTid != 0 {
		t.Fatalf("unequip pet medal PetJoinTid=%d, want 0", res.PetJoinTid)
	}
}

func TestFix118C1_LevelGateEquipAndUpgradeAndEquipUpgradeEngrave(t *testing.T) {
	mgr := loadRealMedalManager(t)
	svc := NewService(newFakeRepo(), mgr, zap.NewNop())
	svc.SetCharacterReader(stubCharReader{level: 80})
	ctx := context.Background()

	seed := defaultState()
	seed.Exp = 10000
	seed.Bag[1] = BagEntry{I: 1, T: 155, N: 1}
	seed.Bag[2] = BagEntry{I: 2, T: 156, N: 1}
	_ = svc.saveState(ctx, 1, seed)

	if _, err := svc.MoveMedal(ctx, 1, 2, 1001); !errors.Is(err, ErrLevelTooLow) {
		t.Fatalf("equip lv1 (clevel 85) at char lv 80: want ErrLevelTooLow, got %v", err)
	}
	if _, err := svc.UpMedal(ctx, 1, 1); !errors.Is(err, ErrUpLevelTooLow) {
		t.Fatalf("upgrade 155->156 (next clevel 85) at char lv 80: want ErrUpLevelTooLow, got %v", err)
	}

	svc.SetCharacterReader(stubCharReader{level: 130})
	seed2 := defaultState()
	seed2.Exp = 100000
	seed2.Bag[1001] = BagEntry{I: 1001, T: 155, N: 1}
	seed2.Bag[1002] = BagEntry{I: 1002, T: 6, N: 1}
	seed2.Bag[1003] = BagEntry{I: 1003, T: 127, N: 1}
	seed2.Bag[1004] = BagEntry{I: 1004, T: 39, N: 1}
	seed2.Bag[1005] = BagEntry{I: 1005, T: 61, N: 1}
	_ = svc.saveState(ctx, 2, seed2)

	upRes, err := svc.UpMedal(ctx, 2, 1001)
	if err != nil {
		t.Fatalf("UpMedal on equip 1001: %v", err)
	}
	if upRes.EquipMove == nil || upRes.EquipMove.Type != moveTypePet || upRes.EquipMove.PetJoinTid != 176 {
		t.Fatalf("upgrade equip 1001 lv0->lv1 must activate Bá Khí lv1 (176), got EquipMove=%+v", upRes.EquipMove)
	}
}

func TestFix118C1_RandomMoveSequenceConservesTotalCountIncludingFullBag(t *testing.T) {
	mgr := loadRealMedalManager(t)
	svc := NewService(newFakeRepo(), mgr, zap.NewNop())
	svc.SetCharacterReader(stubCharReader{level: 150})
	ctx := context.Background()

	seed := defaultState()
	seed.Bag[1] = BagEntry{I: 1, T: 155, N: 3}
	seed.Bag[2] = BagEntry{I: 2, T: 156, N: 2}
	seed.Bag[3] = BagEntry{I: 3, T: 1, N: 4}
	seed.Bag[4] = BagEntry{I: 4, T: 122, N: 1}
	seed.Bag[5] = BagEntry{I: 5, T: 317, N: 2}
	_ = svc.saveState(ctx, 1, seed)

	countAll := func(charID int64) int {
		st, _ := svc.loadState(ctx, charID)
		total := 0
		for _, e := range st.Bag {
			total += e.N
		}
		return total
	}
	initial := countAll(1)

	rng := rand.New(rand.NewSource(20270102))
	slots := []int{1, 2, 3, 4, 5, 6, 7, 1001, 1002, 1003, 1006, 2001, 2006}
	for step := 0; step < 300; step++ {
		from := slots[rng.Intn(len(slots))]
		to := slots[rng.Intn(len(slots))]
		_, _ = svc.MoveMedal(ctx, 1, from, to)
		if got := countAll(1); got != initial {
			t.Fatalf("step %d (%d->%d): total medals=%d, want %d", step, from, to, got, initial)
		}
	}

	full := defaultState()
	for s := 1; s <= bagMaxID; s++ {
		full.Bag[s] = BagEntry{I: s, T: 12, N: 1}
	}
	full.Bag[1] = BagEntry{I: 1, T: 156, N: 2}
	full.Bag[1001] = BagEntry{I: 1001, T: 155, N: 1}
	_ = svc.saveState(ctx, 2, full)
	fullInitial := countAll(2)

	if _, err := svc.MoveMedal(ctx, 2, 1, 1001); !errors.Is(err, ErrBagFull) {
		t.Fatalf("equip swap with full bag and stack>1: want ErrBagFull, got %v", err)
	}
	if _, err := svc.MoveMedal(ctx, 2, 1001, 2); !errors.Is(err, ErrBagFull) {
		t.Fatalf("unequip to incompatible slot with full bag: want ErrBagFull, got %v", err)
	}
	if got := countAll(2); got != fullInitial {
		t.Fatalf("full bag refusals changed total count: got %d, want %d", got, fullInitial)
	}
}
