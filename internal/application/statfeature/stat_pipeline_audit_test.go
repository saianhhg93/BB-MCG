// FIX_39 end-to-end stat pipeline audit test verifying Before -> After stat changes across character & pet stat sources.
package statfeature_test

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgstats "mcgame-server/internal/domain/stats"

	"go.uber.org/zap"
)

type auditItemRepo struct {
	domainitem.Repository
	items []*domainitem.Item
}

func (r *auditItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	for _, it := range r.items {
		if it.ID == id {
			return it, nil
		}
	}
	return nil, nil
}
func (r *auditItemRepo) FindByCharacterID(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	return r.items, nil
}
func (r *auditItemRepo) FindByCharacterAndSlotType(_ context.Context, _ int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.SlotType == st {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *auditItemRepo) FindEquipped(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.SlotType == domainitem.SlotTypeEquipped {
			out = append(out, it)
		}
	}
	return out, nil
}

type auditFeatureRepo struct {
	domainfeature.Repository
	states map[int64][]*domainfeature.CharacterFeatureState
}

func (r *auditFeatureRepo) GetCharacterProgression(_ context.Context, _ int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *auditFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	return r.states[charID], nil
}
func (r *auditFeatureRepo) GetActiveMount(_ context.Context, _ int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}

func mustRawRecords(t *testing.T, items []map[string]interface{}) []json.RawMessage {
	t.Helper()
	out := make([]json.RawMessage, 0, len(items))
	for _, it := range items {
		b, err := json.Marshal(it)
		if err != nil {
			t.Fatalf("marshal record failed: %v", err)
		}
		out = append(out, b)
	}
	return out
}

func newAuditBaseChar() *domainchar.Character {
	c := &domainchar.Character{
		ID:           7001,
		Name:         "AuditKnight",
		ClassID:      6,
		ClassRank:    5,
		Level:        158,
		Strength:     100,
		Agility:      100,
		Stamina:      100,
		Intelligence: 100,
		Spirit:       100,
		CriticalDmg:  150,
	}
	c.RecalculateStats()
	return c
}

func TestFix39_StatPipelineAudit_AllCharacterAndPetSources(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	if err := mgr.GetCache().LoadTable(models.TableEquiptTemplate, mustRawRecords(t, []map[string]interface{}{
		{
			"id": 1676, "name": "Canh Thien Su", "kind": 13, "position": 22,
			"main_prop1": 11, "main_prop_num1": 300,
			"main_prop2": 1, "main_prop_num2": 1100,
			"prop1": 6, "prop_num1": 2300,
			"prop2": 7, "prop_num2": 2300,
			"bind_prop_num": 6,
		},
		{
			"id": 2001, "name": "Trac Viet Kiem", "kind": 1, "position": 3,
			"main_prop1": 4, "main_prop_num1": 1000,
			"active_prop_type": 4, "active_prop_num": 6, "active_equip_id": 0,
		},
		{
			"id": 2002, "name": "Trac Viet Giap", "kind": 1, "position": 2,
			"main_prop1": 6, "main_prop_num1": 800,
			"active_prop_type": 5, "active_prop_num": 6, "active_equip_id": 0,
		},
	})); err != nil {
		t.Fatalf("load equipt failed: %v", err)
	}
	if err := mgr.GetCache().LoadTable(models.TableItemTemplate, mustRawRecords(t, []map[string]interface{}{
		{"id": 3152, "name": "Long Vu Than An", "kind": 14, "type": 1403, "i1": 7, "n1": 16500, "i2": 8, "n2": 1650},
		{"id": 3146, "name": "Long Vu Cuong Trang", "kind": 14, "type": 1401, "i1": 1, "n1": 1650, "i2": 3, "n2": 38},
		{"id": 3154, "name": "Long Vu Mong Mi", "kind": 14, "type": 1404, "i1": 15, "n1": 27, "i2": 13, "n2": 27},
		{"id": 3150, "name": "Long Vu Thu Ho", "kind": 14, "type": 1402, "i1": 5, "n1": 1650, "i2": 6, "n2": 16},
		{"id": 3102, "name": "Long Vu Mien Tu", "kind": 14, "type": 1402, "i1": 10, "n1": 10},
	})); err != nil {
		t.Fatalf("load items failed: %v", err)
	}
	if err := mgr.GetCache().LoadTable(models.TableCreaturehHeart, mustRawRecords(t, []map[string]interface{}{
		{"id": 501, "name": "Ma Tam XPN", "type": 1, "prop_type": 14, "propnum": 50000},
	})); err != nil {
		t.Fatalf("load creatureh_heart failed: %v", err)
	}
	if err := mgr.GetCache().LoadTable(models.TableCreaturehContain, mustRawRecords(t, []map[string]interface{}{
		{"id": 11, "num": 10000},
	})); err != nil {
		t.Fatalf("load creatureh_contain failed: %v", err)
	}

	wingItem := &domainitem.Item{
		ID:          1,
		CharacterID: 7001,
		TemplateID:  1676,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   22,
		StarLevel:   10,
		ColorCode:   4,
		IsBound:     true,
		Properties: map[string]interface{}{
			"mainProp1":        11,
			"mainPropNum1":     1720,
			"mainProp2":        1,
			"mainPropNum2":     6177,
			"prop1":            6,
			"propNum1":         12539,
			"prop2":            7,
			"propNum2":         12725,
			"bindMainPropNum1": 10,
			"bindMainPropNum2": 17,
			"t1":               3152,
			"t3":               3146,
			"t5":               3154,
			"t7":               3102,
			"t2":               3152,
			"t4":               3150,
		},
	}
	weaponItem := &domainitem.Item{
		ID:          2,
		CharacterID: 7001,
		TemplateID:  2001,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   3,
		Properties: map[string]interface{}{
			"mainProp1":     4,
			"mainPropNum1":  1000,
			"activeProp":    4,
			"activePropNum": 6,
		},
	}
	armorItem := &domainitem.Item{
		ID:          3,
		CharacterID: 7001,
		TemplateID:  2002,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   2,
		Properties: map[string]interface{}{
			"mainProp1":     6,
			"mainPropNum1":  800,
			"activeProp":    5,
			"activePropNum": 6,
		},
	}

	itemRepo := &auditItemRepo{items: []*domainitem.Item{wingItem, weaponItem, armorItem}}
	featureRepo := &auditFeatureRepo{
		states: map[int64][]*domainfeature.CharacterFeatureState{
			7001: {
				{
					CharacterID: 7001,
					FeatureKey:  domainfeature.FeatureMonsterHeart,
					State: map[string]interface{}{
						"data": map[string]interface{}{
							"heartBoxLev": map[string]interface{}{"1": 1},
							"hadActHole": map[string]interface{}{
								"1": map[string]interface{}{"1": 501},
							},
						},
					},
				},
				{
					CharacterID: 7001,
					FeatureKey:  domainfeature.FeatureHeiyaoshi,
					State: map[string]interface{}{
						"Buff": map[string]interface{}{"13": 5.0, "14": 4.0},
					},
				},
			},
		},
	}

	sfSvc := appstatfeature.NewService(featureRepo, zap.NewNop())
	sfSvc.SetGameDataManager(mgr)
	sfSvc.SetItemRepository(itemRepo)

	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(mgr)
	itemSvc.SetCharacterBonusProvider(sfSvc)

	baseChar := newAuditBaseChar()
	baseProps := domainchar.BuildViewPropertiesFromBase(baseChar)
	baseDetail := domainchar.DetailStatPropPayload(baseProps)

	afterChar := newAuditBaseChar()
	bonuses := itemSvc.AggregateEquipmentStats(context.Background(), 7001)
	afterProps := domainchar.BuildViewPropertiesWithEquipment(afterChar, bonuses)
	afterDetail := domainchar.DetailStatPropPayload(afterProps)

	afterChar.ApplyEquipmentBonuses(bonuses)
	eff := afterChar.Effective()

	if afterChar.MaxHP <= baseChar.MaxHP+16500 {
		t.Fatalf("MaxHP did not reflect Wing + Char Feather + Bind%%: before=%d after=%d", baseChar.MaxHP, afterChar.MaxHP)
	}
	if afterChar.Attack <= baseChar.Attack+1650 {
		t.Fatalf("Attack did not reflect Weapon + Char Feather: before=%d after=%d", baseChar.Attack, afterChar.Attack)
	}
	if afterChar.Speed <= baseChar.Speed+4400 {
		t.Fatalf("Speed did not reflect Wing Lv10 10-star + Bind%%: before=%d after=%d", baseChar.Speed, afterChar.Speed)
	}
	if afterDetail["finalSleep"].(float64) < 27 {
		t.Fatalf("finalSleep = %v, want >= 27 from feather 3154", afterDetail["finalSleep"])
	}
	if afterDetail["finalPoison"].(float64) < 27 {
		t.Fatalf("finalPoison = %v, want >= 27 from feather 3154", afterDetail["finalPoison"])
	}
	if afterDetail["finalRebornRate"].(float64) < 10 {
		t.Fatalf("finalRebornRate = %v, want >= 10 from feather 3102", afterDetail["finalRebornRate"])
	}
	if afterDetail["finalDefy"].(float64) <= baseDetail["finalDefy"].(float64)+10 {
		t.Fatalf("finalDefy = %v (before=%v), want soul(6) + monsterheart(5) + heiyaoshi(4)", afterDetail["finalDefy"], baseDetail["finalDefy"])
	}
	if afterDetail["finalReduceHurt1"].(float64) < 6 {
		t.Fatalf("finalReduceHurt1 = %v, want >= 6 from armor soul", afterDetail["finalReduceHurt1"])
	}
	if eff.Get(pkgstats.PropDefy) <= 0 || eff.Get(pkgstats.PropPhysDmgCut) <= 0 {
		t.Fatalf("Effective combat stats missing Defy(%d) or PhysDmgCut(%d)", eff.Get(pkgstats.PropDefy), eff.Get(pkgstats.PropPhysDmgCut))
	}

	for _, tc := range []struct {
		q, hp, atk int
	}{
		{10, 10, 2},
		{11, 10, 5},
		{15, 16, 8},
		{16, 30, 15},
		{20, 40, 20},
	} {
		hp, atk, matk := domainchar.MakerSetBonuses(tc.q)
		if hp != tc.hp || atk != tc.atk || matk != tc.atk {
			t.Fatalf("MakerSetBonuses(%d) = (%d,%d,%d), want (%d,%d,%d)", tc.q, hp, atk, matk, tc.hp, tc.atk, tc.atk)
		}
	}

	p := &domainpet.Pet{ID: 9001, CharacterID: 7001, MaxHP: 1000, MaxMP: 100, Property: map[string]interface{}{"finalDefence": 100, "finalMDefence": 100}}
	petBonuses := sfSvc.AggregateCharacterPetBonuses(context.Background(), 7001, p)
	if petBonuses.Flat[1] < 16500 || petBonuses.Flat[2] < 1650 || petBonuses.Flat[6] < 1650 || petBonuses.Flat[7] < 1650 {
		t.Fatalf("Pet Wing Feathers missing: Flat=%+v", petBonuses.Flat)
	}
	if petBonuses.Float[27] < 16 && petBonuses.Float[31] < 16 {
		t.Fatalf("Pet Wing Feather ResiCritical missing: Float=%+v", petBonuses.Float)
	}
}
