// FIX_77 D4 tests: items 214 (+100) and 5374 (+10) grant daily vitality points
// and are not consumed when adding points fails.
package item

import (
	"context"
	"errors"
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

type fix77VitalityGranter struct {
	total int
	err   error
}

func (g *fix77VitalityGranter) AddActivityPoints(_ context.Context, _ int64, points int) (int, error) {
	if g.err != nil {
		return g.total, g.err
	}
	g.total += points
	return g.total, nil
}

func TestFIX77D4_VitalityItems214And5374(t *testing.T) {
	g := &fix77VitalityGranter{}
	svc := &Service{}
	svc.SetDailyActPointGranter(g)
	h := &potionEffectHandler{itemService: svc}
	c := &character.Character{ID: 1}

	tpl214 := &models.ItemTemplateTemplate{ID: 214, Name: "Nguồn Hoạt Lực", Type: 501, UseType: 1}
	tpl5374 := &models.ItemTemplateTemplate{ID: 5374, Name: "Thuốc Hoạt Dược", Type: 501, UseType: 1}
	if !h.CanHandle(tpl214) || !h.CanHandle(tpl5374) {
		t.Fatal("potionEffectHandler must handle 214 and 5374")
	}

	if res, err := h.Apply(context.Background(), &UseContext{}, c, nil, tpl214); err != nil || !res.ConsumeItem || g.total != 100 {
		t.Fatalf("item 214: err=%v res=%+v total=%d", err, res, g.total)
	}
	if res, err := h.Apply(context.Background(), &UseContext{}, c, nil, tpl5374); err != nil || !res.ConsumeItem || g.total != 110 {
		t.Fatalf("item 5374: err=%v res=%+v total=%d", err, res, g.total)
	}

	g.err = errors.New("db down")
	if res, err := h.Apply(context.Background(), &UseContext{}, c, nil, tpl214); err == nil || res != nil || g.total != 110 {
		t.Fatalf("item 214 failure must not consume or add points: err=%v res=%+v total=%d", err, res, g.total)
	}
}
