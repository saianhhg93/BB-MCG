// Unit tests for setWingHide RPC, persistence, callbacks, stats, and WS notify contract.
package item

import (
	"context"
	"errors"
	"reflect"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type wingHideSettingsStub struct {
	data map[int64]map[string]interface{}
	err  error
}

func (s *wingHideSettingsStub) GetByCharacterID(_ context.Context, charID int64) (map[string]interface{}, error) {
	if s.data == nil {
		return map[string]interface{}{}, nil
	}
	return s.data[charID], nil
}

func (s *wingHideSettingsStub) Upsert(_ context.Context, charID int64, settings map[string]interface{}) error {
	if s.err != nil {
		return s.err
	}
	if s.data == nil {
		s.data = map[int64]map[string]interface{}{}
	}
	copied := make(map[string]interface{}, len(settings))
	for k, v := range settings {
		copied[k] = v
	}
	s.data[charID] = copied
	return nil
}

type wingHideCharRepoStub struct {
	domainchar.Repository
	char      *domainchar.Character
	updateErr error
}

func (r *wingHideCharRepoStub) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}

func (r *wingHideCharRepoStub) Update(context.Context, *domainchar.Character) error {
	return r.updateErr
}

func lastCallPayload(out *fix44Transport, method string) (interface{}, bool) {
	out.mu.Lock()
	defer out.mu.Unlock()
	for i := len(out.calls) - 1; i >= 0; i-- {
		if out.calls[i].method == method {
			if len(out.calls[i].args) > 0 {
				return out.calls[i].args[0], true
			}
			return nil, true
		}
	}
	return nil, false
}

func resetCalls(out *fix44Transport) {
	out.mu.Lock()
	defer out.mu.Unlock()
	out.calls = nil
}

func setupWingHideBench(t *testing.T, withWing bool) (*fix43Bench, *fix44Transport, *wingHideSettingsStub, *wingHideCharRepoStub) {
	t.Helper()
	b := newFix43Bench(t, "rtmp", 0, 1, models.ItemTemplateTemplate{ID: 1, Name: "d", Type: 501, StackMax: 1}, nil)
	b.load(models.TableEquiptTemplate, models.EquiptTemplateTemplate{
		ID:           1675,
		Name:         "Cánh Ánh Sáng",
		Position:     22,
		ResCode:      2070390001001,
		ResCodeMale2: 2070390007003,
	})
	b.char.PMProcessData = map[string]interface{}{
		"interfaceData": map[string]interface{}{"dressHide": 1, "wingHide": 0},
	}
	if withWing {
		b.repo.items[50] = &domainitem.Item{
			ID:          50,
			CharacterID: b.char.ID,
			TemplateID:  1675,
			SlotType:    domainitem.SlotTypeEquipped,
			SlotIndex:   0,
			Properties:  map[string]interface{}{"flag": `{"curRescode":2070390007003}`},
		}
	}
	charRepo := &wingHideCharRepoStub{char: b.char}
	b.handler.charService = appchar.NewService(charRepo, zap.NewNop())
	settingsRepo := &wingHideSettingsStub{}
	b.handler.SetInterfaceSettingsRepository(settingsRepo)
	return b, transportOf(b), settingsRepo, charRepo
}

func TestSetWingHideToggleAndPreserveDressHide(t *testing.T) {
	b, out, settingsRepo, _ := setupWingHideBench(t, true)
	resetCalls(out)

	res, err := b.handler.SetWingHide(b.ctx, []interface{}{true})
	if err != nil || res != true {
		t.Fatalf("hide = (%v, %v), want (true, nil)", res, err)
	}
	if !appitem.WingHiddenFromCharacter(b.char) || !appitem.DressHiddenFromCharacter(b.char) {
		t.Fatalf("expected both wingHide and dressHide true, got %#v", b.char.PMProcessData["interfaceData"])
	}
	if settingsRepo.data[b.char.ID]["dressHide"] != 1 || settingsRepo.data[b.char.ID]["wingHide"] != 1 {
		t.Fatalf("persisted mismatch: %#v", settingsRepo.data[b.char.ID])
	}
	if _, ok := lastCallPayload(out, "onWingOff"); !ok {
		t.Fatalf("expected onWingOff callback, got %#v", out.calls)
	}

	resetCalls(out)
	res, err = b.handler.SetWingHide(b.ctx, []interface{}{float64(0)})
	if err != nil || res != false {
		t.Fatalf("show = (%v, %v), want (false, nil)", res, err)
	}
	if appitem.WingHiddenFromCharacter(b.char) || !appitem.DressHiddenFromCharacter(b.char) {
		t.Fatalf("expected wingHide false and dressHide preserved, got %#v", b.char.PMProcessData["interfaceData"])
	}
	on, ok := lastCallPayload(out, "onWingOn")
	if !ok {
		t.Fatalf("expected onWingOn callback, got %#v", out.calls)
	}
	if m, isMap := on.(map[string]interface{}); !isMap || m["resCode"] != int64(2070390007003) {
		t.Fatalf("unexpected onWingOn payload: %#v", on)
	}
}

func TestSetWingHideWithoutWingSkipsOnWingOn(t *testing.T) {
	b, out, _, _ := setupWingHideBench(t, false)
	if res, err := b.handler.SetWingHide(b.ctx, []interface{}{true}); err != nil || res != true {
		t.Fatalf("hide without wing = (%v, %v)", res, err)
	}
	resetCalls(out)
	if res, err := b.handler.SetWingHide(b.ctx, []interface{}{false}); err != nil || res != false {
		t.Fatalf("show without wing = (%v, %v)", res, err)
	}
	if _, ok := lastCallPayload(out, "onWingOn"); ok {
		t.Fatalf("must not emit onWingOn without wing, got %#v", out.calls)
	}
}

func TestSetWingHideFailureReturnsMinusOneAndNoCallback(t *testing.T) {
	b, out, settingsRepo, charRepo := setupWingHideBench(t, true)
	resetCalls(out)
	settingsRepo.err = errors.New("upsert failed")
	res, err := b.handler.SetWingHide(b.ctx, []interface{}{true})
	if err != nil || res != -1 {
		t.Fatalf("upsert fail = (%v, %v), want (-1, nil)", res, err)
	}
	if appitem.WingHiddenFromCharacter(b.char) || len(out.calls) != 0 {
		t.Fatalf("must restore state and emit no callback on upsert fail: hidden=%v calls=%v", appitem.WingHiddenFromCharacter(b.char), out.calls)
	}

	settingsRepo.err = nil
	charRepo.updateErr = errors.New("save failed")
	res, err = b.handler.SetWingHide(b.ctx, []interface{}{true})
	if err != nil || res != -1 {
		t.Fatalf("save fail = (%v, %v), want (-1, nil)", res, err)
	}
	if appitem.WingHiddenFromCharacter(b.char) || len(out.calls) != 0 {
		t.Fatalf("must restore state and emit no callback on save fail: hidden=%v calls=%v", appitem.WingHiddenFromCharacter(b.char), out.calls)
	}
}

func TestSetWingHideStatsUnchangedAndEquipSkipsOnWingOn(t *testing.T) {
	b, out, _, _ := setupWingHideBench(t, true)
	before := b.handler.itemService.AggregateEquipmentStats(b.ctx.Context, b.char.ID)
	if res, err := b.handler.SetWingHide(b.ctx, []interface{}{true}); err != nil || res != true {
		t.Fatalf("hide = (%v, %v)", res, err)
	}
	after := b.handler.itemService.AggregateEquipmentStats(b.ctx.Context, b.char.ID)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("stats changed: before=%+v after=%+v", before, after)
	}
	resetCalls(out)
	b.handler.sendEquipAppearanceCallbacks(b.ctx, b.char, b.repo.items[50])
	if _, ok := lastCallPayload(out, "onWingOn"); ok {
		t.Fatalf("equipping wing while hidden must not emit onWingOn, got %#v", out.calls)
	}
	_ = rtmp.NewRPCDispatcher(nil)
}
