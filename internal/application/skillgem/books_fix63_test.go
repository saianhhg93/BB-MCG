// FIX_63(C) tests: verifies books 1415/7251/7252 resolve accurately, all other type=505 books stay unchanged,
// and saved gem slots with sid<=0 are ignored across Init/Gems/ActiveGemSkillIDs/HasActiveGemSkill/Set.
package skillgem

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appstoneseal "mcgame-server/internal/application/stoneseal"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func loadBooksFixture(t *testing.T) *gamedata.Manager {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "books_db.json"))
	if err != nil {
		t.Fatalf("read testdata/books_db.json: %v", err)
	}
	var fix struct {
		Items  []json.RawMessage `json:"items"`
		Skills []json.RawMessage `json:"skills"`
	}
	if err := json.Unmarshal(raw, &fix); err != nil {
		t.Fatalf("unmarshal books_db.json: %v", err)
	}
	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, fix.Items); err != nil {
		t.Fatalf("load TBL_ITEM_TEMPLATE: %v", err)
	}
	if err := gd.GetCache().LoadTable(models.TableSkill, fix.Skills); err != nil {
		t.Fatalf("load TBL_SKILL: %v", err)
	}
	return gd
}

func TestFIX63C_SkillGemBooksAndBaselineUnchanged(t *testing.T) {
	gd := loadBooksFixture(t)
	rawBase, err := os.ReadFile(filepath.Join("testdata", "books_baseline.json"))
	if err != nil {
		t.Fatalf("read books_baseline.json: %v", err)
	}
	var baseline []BookEntry
	if err := json.Unmarshal(rawBase, &baseline); err != nil {
		t.Fatalf("unmarshal books_baseline.json: %v", err)
	}

	svc := NewService(nil, nil, nil, nil, gd, zap.NewNop())
	books, byTid := svc.buildBooks()
	if len(books) != len(baseline) {
		t.Fatalf("got %d books, want %d", len(books), len(baseline))
	}

	wantChanged := map[int]BookEntry{
		1415: {Tid: 1415, Sid: 3422, Level: 1, Cls: 2, Shop: 0},
		7251: {Tid: 7251, Sid: 3422, Level: 1, Cls: 2, Shop: 0},
		7252: {Tid: 7252, Sid: 3423, Level: 1, Cls: 4, Shop: 0},
	}
	for tid, want := range wantChanged {
		got, ok := byTid[tid]
		if !ok {
			t.Fatalf("missing book %d", tid)
		}
		if got != want {
			t.Fatalf("book %d = %+v, want %+v", tid, got, want)
		}
	}

	wantN4 := map[int]int{
		1727: 3774, 2400: 4931, 2408: 4975, 2409: 4965,
		2410: 4976, 2411: 4986, 2412: 4996,
	}
	for tid, wantSid := range wantN4 {
		if got := byTid[tid].Sid; got != wantSid {
			t.Fatalf("N4 book %d Sid = %d, want %d", tid, got, wantSid)
		}
	}

	for _, base := range baseline {
		if _, changed := wantChanged[base.Tid]; changed {
			continue
		}
		got := byTid[base.Tid]
		if got != base {
			t.Fatalf("book %d regressed: got %+v, want %+v", base.Tid, got, base)
		}
	}
}

func TestFIX63C_ZeroOrNegativeGemSkillIDIgnored(t *testing.T) {
	ctx := context.Background()
	gd := loadBooksFixture(t)
	char := &domainchar.Character{ID: 1, Name: "Hero", ClassID: 1, Level: 100, BagSlotNum: 50}
	chars := memrepo.NewCharacters(char)
	dur := 100
	equip := &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 300, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 3, StackCount: 1, Durability: &dur}
	book := &domainitem.Item{ID: 2, CharacterID: 1, TemplateID: 7251, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	items := memrepo.NewItems(equip, book)
	_ = gd.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{json.RawMessage(`{"id":300,"kind":1,"type":100,"position":3,"name":"Vũ Khí"}`)})
	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetGameDataManager(gd)

	features := memrepo.NewFeatures()
	_ = features.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: 1,
		FeatureKey:  domainfeature.FeatureStoneSeal,
		State: map[string]interface{}{
			"stone": map[string]interface{}{
				"3": map[string]interface{}{
					"lvl": 5,
					"data": map[string]interface{}{
						"s1": 1, "s2": 1, "s3": 1, "s4": 1, "s5": 1,
						"s6": 1, "s7": 1, "s8": 1, "s9": 1, "s10": 1,
					},
				},
			},
		},
	})
	_ = features.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: 1,
		FeatureKey:  domainfeature.FeatureSkillGems,
		State: map[string]interface{}{
			"3": map[string]interface{}{"tid": 7251, "sid": 0, "level": 1},
			"7": map[string]interface{}{"tid": 7252, "sid": -1, "level": 1},
		},
	})

	stoneSealSvc := appstoneseal.NewService(features, chars, itemSvc, zap.NewNop())
	svc := NewService(features, chars, itemSvc, stoneSealSvc, gd, zap.NewNop())

	active, err := svc.ActiveGemSkillIDs(ctx, 1)
	if err != nil || len(active) != 0 {
		t.Fatalf("ActiveGemSkillIDs = %v, err=%v; want empty", active, err)
	}
	if has, _ := svc.HasActiveGemSkill(ctx, 1, 0); has {
		t.Fatalf("HasActiveGemSkill(0) must be false")
	}
	gems, err := svc.Gems(ctx, 1)
	if err != nil || len(gems) != 0 {
		t.Fatalf("Gems = %v, err=%v; want empty", gems, err)
	}
	resp, _, err := svc.Set(ctx, 1, 3, book.ID, false)
	if err != nil || resp["flag"] != true {
		t.Fatalf("Set(7251) on slot 3 with stale sid=0 failed: resp=%v err=%v", resp, err)
	}
}
