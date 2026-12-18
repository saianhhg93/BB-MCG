// Unit tests for FIX_22 phase 4 special item handlers (types 515, 517, and 525).
package item

import (
	"context"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func TestPhase4ItemHandlers_515_517_525(t *testing.T) {
	ctx := context.Background()
	ch := &character.Character{ID: 5, BagSlotNum: 30}
	it := &domainitem.Item{ID: 10, TemplateID: 2395}

	res515, err := (&phase4FishingHandler{}).Apply(ctx, nil, ch, it, &models.ItemTemplateTemplate{Type: 515})
	if err != nil || !res515.ConsumeItem || ch.MoneyBind <= 0 || ch.Experience <= 0 {
		t.Fatalf("type 515 failed: res=%+v moneyBind=%d exp=%d err=%v", res515, ch.MoneyBind, ch.Experience, err)
	}

	res517, err := (&phase4BagExpanderHandler{}).Apply(ctx, nil, ch, it, &models.ItemTemplateTemplate{Type: 517})
	if err != nil || !res517.ConsumeItem || ch.BagSlotNum != 36 {
		t.Fatalf("type 517 failed: res=%+v slots=%d err=%v", res517, ch.BagSlotNum, err)
	}

	res525, err := (&phase4ChaosCrystalHandler{}).Apply(ctx, nil, ch, it, &models.ItemTemplateTemplate{Type: 525})
	if err != nil || !res525.ConsumeItem || ch.MysteryCrystal != 100 {
		t.Fatalf("type 525 failed: res=%+v crystal=%d err=%v", res525, ch.MysteryCrystal, err)
	}
}
