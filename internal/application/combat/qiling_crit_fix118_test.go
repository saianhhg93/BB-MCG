// FIX_118 Review Round 1 R2 test: QiLing crit damage prop 71 must reach combat Participant.
package combat

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFIX118_QiLingCritDamageReachesCombat(t *testing.T) {
	m := gamedata.NewManager(nil, zap.NewNop())
	_ = m.GetCache().LoadTable("TBL_EQUIPT_TEMPLATE", []json.RawMessage{
		json.RawMessage(`{"id":900,"kind":1,"type":100,"position":7,"req_level":160}`),
	})
	mk := func(flag2 string) (*character.Character, *combat.Participant) {
		c := character.NewCharacter(uuid.New(), "x", 160, 0)
		c.RecalculateStats()
		props := map[string]interface{}{}
		if flag2 != "" {
			props["flag2"] = flag2
		}
		svc := appitem.NewService(memrepo.NewItems(&domainitem.Item{
			ID:          1,
			TemplateID:  900,
			ItemType:    domainitem.ItemTypeEquipment,
			SlotType:    domainitem.SlotTypeEquipped,
			SlotIndex:   6,
			Properties:  props,
			CharacterID: 1,
			StackCount:  1,
		}), zap.NewNop())
		svc.SetGameDataManager(m)
		b := svc.AggregateEquipmentStats(context.Background(), 1)
		c.ApplyEquipmentBonuses(b)
		p := &combat.Participant{}
		copyCharStatsToParticipant(p, c)
		e := c.Effective()
		t.Logf("flag2=%q sheet=%v participant.CriticalDmg=%d effCritDmg=%d critPct=%v",
			flag2, c.FinalCriticalDamage, p.CriticalDmg, e.Get(stats.PropCritDmgBonus), p.CriticalPct)
		return c, p
	}
	baseChar, baseP := mk("")
	qlChar, qlP := mk(`{"0":{"t":71,"v":20,"max":20}}`)
	if qlChar.FinalCriticalDamage-baseChar.FinalCriticalDamage != 20 {
		t.Errorf("sheet FinalCriticalDamage delta=%v, want 20", qlChar.FinalCriticalDamage-baseChar.FinalCriticalDamage)
	}
	if qlP.CriticalDmg-baseP.CriticalDmg != 20 {
		t.Errorf("QiLing crit damage 20 did not reach combat Participant: base=%d got=%d", baseP.CriticalDmg, qlP.CriticalDmg)
	}
}
