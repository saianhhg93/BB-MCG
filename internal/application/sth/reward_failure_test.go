// Treasure board stops and dice when the database fails or the bag is full.
package sth

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/rewardfake"
)

type boardData struct{}

func (boardData) GetMeventMap(id int) *models.MeventMapTemplate {
	return &models.MeventMapTemplate{MeventID: float64(id)}
}

func (boardData) GetMeventType(id int) *models.MeventTypeTemplate {
	return &models.MeventTypeTemplate{Type: float64(id)}
}

func TestBoardFailures(t *testing.T) {
	ctx := context.Background()
	chars := rewardfake.NewChars(21, func(c *domainchar.Character) { c.Gold = 1000 })
	feats := rewardfake.NewFeatures()
	items, bag, mails := rewardfake.Delivery()
	svc := NewService(&sthRankRepo{}, feats, chars, boardData{}, items, nil)
	seen := map[int]bool{}
	for grid := 1; grid < STHLastGrid; grid++ {
		kind := svc.resolveGridEventType(grid)
		if seen[kind] || (kind != 4 && kind != 10 && kind != 12) {
			continue
		}
		seen[kind] = true
		st := svc.loadDayState(ctx, 21)
		st["atGridNum"], st["pendingStop"] = grid, true
		svc.saveState(ctx, 21, st)
		start, state := chars.Now(), feats.Raw(domainfeature.FeatureSTH)
		steps := map[string]*bool{"save": &feats.FailSave, "load": &feats.FailLoad, "char": &chars.FailSave}
		if kind == 4 {
			steps = map[string]*bool{"save": &feats.FailSave, "load": &feats.FailLoad, "bag": &bag.Broken}
		}
		for name, set := range steps {
			*set = true
			res := svc.ResolveStop(ctx, 21)
			*set = false
			if c := chars.Now(); res.EventType != 0 || c.MoneyBind != start.MoneyBind || c.Experience != start.Experience || feats.Raw(domainfeature.FeatureSTH) != state {
				t.Fatalf("event %d with %s down: %+v", kind, name, res)
			}
		}
		bag.Full = true
		res := svc.ResolveStop(ctx, 21)
		bag.Full = false
		if res.EventType != kind || (kind == 4 && mails.Count(5298) != 1) || (kind == 10 && chars.Now().MoneyBind != start.MoneyBind+15000) {
			t.Fatalf("event %d: %+v mail=%v", kind, res, mails.Sent)
		}
		if again := svc.ResolveStop(ctx, 21); again.EventType != 0 {
			t.Fatalf("event %d paid twice", kind)
		}
	}
	if len(seen) != 3 {
		t.Fatalf("board lacks reward grids: %v", seen)
	}
	feats.FailSave = true
	if _, _, code := svc.BuyDice(ctx, 21, 1, 2); code == 0 || chars.Now().Gold != 1000 {
		t.Fatalf("dice not refunded: gold=%d", chars.Now().Gold)
	}
	if _, code := svc.ReleaseTrapByGold(ctx, 21); code == 0 || chars.Now().Gold != 1000 {
		t.Fatalf("trap release not refunded: gold=%d", chars.Now().Gold)
	}
}
