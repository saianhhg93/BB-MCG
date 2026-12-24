// Unit tests for FIX_54 star speedup (5 min/item, 2s clamp, validation), finish tolerance, settle, and wire format.
package star

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func setupFix54StarEnv(t *testing.T, now time.Time) (*Service, *memrepo.Items, *fakeFeatureRepo) {
	t.Helper()
	mgr := loadStarManager(t, []map[string]interface{}{
		{"id": 1, "type": 1, "level": 1, "req_level": 1, "req_money": 0, "req_seconds": 3600, "req_star_level": 0},
		{"id": 2, "type": 1, "level": 2, "req_level": 1, "req_money": 0, "req_seconds": 3600, "req_star_level": 0},
		{"id": 37, "type": 4, "level": 1, "req_level": 1, "req_money": 0, "req_seconds": 3600, "req_star_level": 0},
	})
	char := &domainchar.Character{ID: 42, Level: 80, Money: 100000, MoneyBind: 100000, Gold: 500}
	featRepo := newFakeFeatureRepo()
	charRepo := newFakeCharRepo(char)
	svc := NewService(featRepo, charRepo, mgr, zap.NewNop())
	svc.now = func() time.Time { return now }
	itemRepo := memrepo.NewItems()
	svc.SetItemService(appitem.NewService(itemRepo, zap.NewNop()))
	return svc, itemRepo, featRepo
}

func TestStarSpeedUp_FIX54Rules(t *testing.T) {
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)

	t.Run("68m remaining with 98 items useAll consumes 14 and clamps to now+2s", func(t *testing.T) {
		svc, itemRepo, featRepo := setupFix54StarEnv(t, now)
		itemRepo.Put(&domainitem.Item{ID: 100, CharacterID: 42, TemplateID: 3316, SlotType: domainitem.SlotTypeBag, StackCount: 98})
		_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
			CharacterID: 42,
			FeatureKey:  domainfeature.FeatureStars,
			State:       map[string]interface{}{"1": map[string]interface{}{"tid": 0, "level": 0, "addition": 1.0, "finishDate": now.Add(68 * time.Minute).UnixMilli()}},
		})
		state, consumed, err := svc.SpeedUp(context.Background(), 42, 1, true, 0, 100)
		if err != nil {
			t.Fatalf("SpeedUp: %v", err)
		}
		if consumed != 14 {
			t.Fatalf("consumed = %d, want 14", consumed)
		}
		if state[1].FinishDate != now.UnixMilli()+2000 {
			t.Fatalf("FinishDate = %d, want %d", state[1].FinishDate, now.UnixMilli()+2000)
		}
		if got := itemRepo.Get(100).StackCount; got != 84 {
			t.Fatalf("remaining stack = %d, want 84", got)
		}
	})

	t.Run("use 3 items reduces by 15 minutes", func(t *testing.T) {
		svc, itemRepo, featRepo := setupFix54StarEnv(t, now)
		itemRepo.Put(&domainitem.Item{ID: 100, CharacterID: 42, TemplateID: 3316, SlotType: domainitem.SlotTypeBag, StackCount: 10})
		finish := now.Add(68 * time.Minute).UnixMilli()
		_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
			CharacterID: 42,
			FeatureKey:  domainfeature.FeatureStars,
			State:       map[string]interface{}{"1": map[string]interface{}{"tid": 0, "level": 0, "addition": 1.0, "finishDate": finish}},
		})
		state, consumed, err := svc.SpeedUp(context.Background(), 42, 1, false, 3, 100)
		if err != nil || consumed != 3 {
			t.Fatalf("SpeedUp = (%d, %v), want (3, nil)", consumed, err)
		}
		if state[1].FinishDate != finish-15*60*1000 {
			t.Fatalf("FinishDate = %d, want %d", state[1].FinishDate, finish-15*60*1000)
		}
	})

	t.Run("expired slot consumes 0 items and sets now+2s", func(t *testing.T) {
		svc, itemRepo, featRepo := setupFix54StarEnv(t, now)
		itemRepo.Put(&domainitem.Item{ID: 100, CharacterID: 42, TemplateID: 3316, SlotType: domainitem.SlotTypeBag, StackCount: 10})
		_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
			CharacterID: 42,
			FeatureKey:  domainfeature.FeatureStars,
			State:       map[string]interface{}{"1": map[string]interface{}{"tid": 0, "level": 0, "addition": 1.0, "finishDate": now.UnixMilli() - 500}},
		})
		state, consumed, err := svc.SpeedUp(context.Background(), 42, 1, true, 0, 100)
		if err != nil || consumed != 0 {
			t.Fatalf("SpeedUp expired = (%d, %v), want (0, nil)", consumed, err)
		}
		if state[1].FinishDate != now.UnixMilli()+2000 {
			t.Fatalf("FinishDate = %d, want %d", state[1].FinishDate, now.UnixMilli()+2000)
		}
		if got := itemRepo.Get(100).StackCount; got != 10 {
			t.Fatalf("stack mutated to %d, want 10", got)
		}
	})

	t.Run("wrong item template or owner rejected without consuming", func(t *testing.T) {
		svc, itemRepo, featRepo := setupFix54StarEnv(t, now)
		itemRepo.Put(&domainitem.Item{ID: 200, CharacterID: 42, TemplateID: 3317, SlotType: domainitem.SlotTypeBag, StackCount: 5})
		itemRepo.Put(&domainitem.Item{ID: 201, CharacterID: 99, TemplateID: 3316, SlotType: domainitem.SlotTypeBag, StackCount: 5})
		_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
			CharacterID: 42,
			FeatureKey:  domainfeature.FeatureStars,
			State:       map[string]interface{}{"1": map[string]interface{}{"tid": 0, "level": 0, "addition": 1.0, "finishDate": now.Add(30 * time.Minute).UnixMilli()}},
		})
		if _, _, err := svc.SpeedUp(context.Background(), 42, 1, false, 1, 200); err == nil {
			t.Fatal("wrong template must fail")
		}
		if _, _, err := svc.SpeedUp(context.Background(), 42, 1, false, 1, 201); err == nil {
			t.Fatal("wrong owner must fail")
		}
		if itemRepo.Get(200).StackCount != 5 || itemRepo.Get(201).StackCount != 5 {
			t.Fatal("items must not be consumed on rejection")
		}
	})
}

func TestStarFinishToleranceAndSettleAndWire(t *testing.T) {
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	svc, _, featRepo := setupFix54StarEnv(t, now)

	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: 42,
		FeatureKey:  domainfeature.FeatureStars,
		State:       map[string]interface{}{"1": map[string]interface{}{"tid": 1, "level": 0, "addition": 1.0, "finishDate": now.Add(3 * time.Second).UnixMilli()}},
	})
	if _, err := svc.Finish(context.Background(), 42, 1); err == nil {
		t.Fatal("Finish 3s early must fail")
	}

	svc.now = func() time.Time { return now.Add(1500 * time.Millisecond) }
	state, err := svc.Finish(context.Background(), 42, 1)
	if err != nil || state[1].Level != 1 || state[1].Tid != 1 || state[1].FinishDate != 0 {
		t.Fatalf("Finish 1.5s early = (%+v, %v)", state[1], err)
	}
	wire := StateToWire(state)
	if wire["1"].(map[string]interface{})["finishDate"] != int64(-1) {
		t.Fatalf("idle wire finishDate = %v, want -1", wire["1"].(map[string]interface{})["finishDate"])
	}
	loginJSON := StarFlagLoginJSON(state, nil)
	var parsed map[string]interface{}
	_ = json.Unmarshal([]byte(loginJSON), &parsed)
	star1 := parsed["stars"].(map[string]interface{})["1"].(map[string]interface{})
	if star1["finishDate"] != float64(-1) || star1["tid"] != "1" {
		t.Fatalf("login JSON star 1 = %#v, want finishDate=-1 tid=\"1\"", star1)
	}

	state2, err := svc.Finish(context.Background(), 42, 1)
	if err != nil || state2[1].Level != 1 {
		t.Fatalf("double Finish should be idempotent lv1, got (%+v, %v)", state2[1], err)
	}

	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: 42,
		FeatureKey:  domainfeature.FeatureStars,
		State:       map[string]interface{}{"4": map[string]interface{}{"tid": 37, "level": 0, "addition": 1.0, "finishDate": now.UnixMilli() - 1000}},
	})
	settled, err := svc.SettleExpired(context.Background(), 42)
	if err != nil || settled[4].Level != 1 || settled[4].Tid != 37 || settled[4].FinishDate != 0 {
		t.Fatalf("SettleExpired slot 4 = (%+v, %v), want lv=1 tid=37 finish=0", settled[4], err)
	}
}
