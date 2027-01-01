// Unit tests for FIX_16 pet UI-combat stat parity and skill multiplier resolution.
package combat

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type fix16BattlePetProvider struct {
	pet *domainpet.Pet
}

func (p *fix16BattlePetProvider) GetActivePet(ctx context.Context, charID int64) (*domainpet.Pet, error) {
	return p.pet, nil
}

func (p *fix16BattlePetProvider) EnrichPet(context.Context, *domainpet.Pet) {
}

func TestFix16_GetBattlePet_UsesEnrichedBattlePetProvider(t *testing.T) {
	enriched := &domainpet.Pet{
		ID:           99,
		CharacterID:  1,
		TemplateID:   2292,
		Name:         "Lôi Lân Ảnh",
		Level:        80,
		Life:         10000,
		AptStrength:     2200,
		AptAgility:      1800,
		AptStamina:      2000,
		AptIntelligence: 1500,
		AptEnergy:       1500,
		GrowRate:        1.3,
		Property: map[string]interface{}{
			"attStrength":     300,
			"attAgility":      200,
			"attStamina":      250,
			"attIntelligence": 100,
			"attEnergy":       100,
		},
		IsFollowing:  true,
	}
	equipBonuses := domainpet.NewEquipmentStatBonuses()
	equipBonuses.AddFlat(1, 5000)
	equipBonuses.AddFlat(2, 1200)
	equipBonuses.AddFlat(3, 1500)
	equipBonuses.AddFlat(7, 300)
	enriched.SetEquipmentBonuses(equipBonuses)

	skillBonuses := domainpet.NewSkillStatBonuses()
	skillBonuses.Direct[4] = 800
	skillBonuses.Direct[8] = 15
	enriched.SetSkillBonuses(skillBonuses)
	enriched.RecalculateStats()
	enriched.CurrentHP = enriched.MaxHP
	enriched.CurrentMP = enriched.MaxMP

	svc := NewService(nil, nil, nil, nil, nil, nil, zap.NewNop())
	svc.SetBattlePetProvider(&fix16BattlePetProvider{pet: enriched})

	gotPet, err := svc.getBattlePet(context.Background(), 1)
	if err != nil {
		t.Fatalf("getBattlePet error = %v", err)
	}
	if gotPet == nil {
		t.Fatalf("expected non-nil battle pet")
	}

	participant := svc.buildPetParticipantFromPet(context.Background(), gotPet, 1, 15)
	uiStats := enriched.GetCombatStats()

	if participant.MaxHP != enriched.MaxHP || participant.MaxMP != enriched.MaxMP {
		t.Fatalf("HP/MP mismatch: combat=(%d,%d) ui=(%d,%d)",
			participant.MaxHP, participant.MaxMP, enriched.MaxHP, enriched.MaxMP)
	}
	if participant.Attack != uiStats["attack"] ||
		participant.MagicAttack != uiStats["magicAttack"] ||
		participant.Defense != uiStats["defense"] ||
		participant.MagicDefense != uiStats["magicDefense"] ||
		participant.Speed != uiStats["speed"] ||
		participant.Critical != uiStats["critical"] ||
		participant.Dodge != uiStats["dodge"] ||
		participant.Hit != uiStats["hit"] {
		t.Fatalf("combat stats mismatch: participant=%+v ui=%v", participant, uiStats)
	}
}

func TestFix16_GamedataSkillAdapter_ResolvesMultiplierFallback(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	cache := manager.GetCache()
	rows := []json.RawMessage{
		json.RawMessage(`{"id":7038,"name":"Lôi Đình Thần Phạt","type":1,"kind":1,"target_type":4,"target_num":1,"exp_skill":1,"dex_skill":-1,"description":"Tấn công 1 mục tiêu, gây 140% sát thương, có 10% xác suất gây thêm sát thương."}`),
		json.RawMessage(`{"id":7017,"name":"Thú Vương Đột Kích","type":1,"kind":1,"target_type":4,"target_num":1,"exp_skill":1,"dex_skill":-1,"description":"Tấn công 1 mục tiêu, gây 120% sát thương, có 20% tỉ lệ tăng 100% sát thương thật."}`),
		json.RawMessage(`{"id":7026,"name":"Hổ Khiếu Sơn Lâm","type":1,"kind":1,"target_type":4,"target_num":10,"exp_skill":0,"dex_skill":-1,"description":"Tấn công tất cả mục tiêu, gây 80% sát thương vật lý."}`),
		json.RawMessage(`{"id":6712,"name":"Bách Biến Trùng Kích","type":1,"kind":1,"target_type":4,"target_num":1,"exp_skill":1,"dex_skill":-1,"description":"Khi tấn công vào 1 mục tiêu, gây ra x1.4 sát thương."}`),
		json.RawMessage(`{"id":7999,"name":"Đánh Thường Pet","type":1,"kind":1,"target_type":4,"target_num":1,"exp_skill":1,"dex_skill":-1,"description":"Đánh một mục tiêu."}`),
	}
	if err := cache.LoadTable(models.TableSkill, rows); err != nil {
		t.Fatalf("LoadTable(TBL_SKILL) error = %v", err)
	}

	adapter := NewGamedataSkillAdapter(manager)
	cases := []struct {
		id   int
		want float64
	}{
		{id: 7038, want: 1.4},
		{id: 7017, want: 1.2},
		{id: 7026, want: 0.8},
		{id: 6712, want: 1.4},
		{id: 7999, want: 1.0},
	}

	for _, tc := range cases {
		info := adapter.GetSkillInfo(tc.id)
		if info == nil || info.Template == nil {
			t.Fatalf("GetSkillInfo(%d) returned nil", tc.id)
		}
		if math.Abs(info.Template.Multiplier-tc.want) > 0.001 {
			t.Fatalf("skill %d multiplier = %.3f, want %.3f", tc.id, info.Template.Multiplier, tc.want)
		}
	}
}
