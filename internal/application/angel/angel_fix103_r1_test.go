// FIX_103 R1 tests guarding valid offer preservation, default rate and TTL boundaries, and quest-type pool filtering.
package angel

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func TestFIX103R1_Item2_ValidOfferKeptEvenWhenNextRollPicksDifferentQuest(t *testing.T) {
	gd := loadTestAngelGameData(t)
	quests := &fakeActiveQuests{byChar: map[int64][]*domainquest.QuestProgress{}}
	daily := newFakeDailyLimiter(true)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)

	callIdx := 0
	rolls := []int{0, 0, 95, 0}
	svc := NewService(Deps{
		Data:   gd,
		Quests: quests,
		Daily:  daily,
		NowFn:  func() time.Time { return now },
		Roll: func(n int) int {
			if callIdx >= len(rolls) {
				return 0
			}
			v := rolls[callIdx]
			callIdx++
			if v >= n {
				return n - 1
			}
			return v
		},
		Logger: zap.NewNop(),
	})
	svc.SetEncounterRate(100)

	svc.OnWildBattleVictory(context.Background(), []int64{1}, []int{25})
	first, ok := svc.TakePendingOffer(context.Background(), 1)
	if !ok {
		t.Fatal("expected first pending offer")
	}

	now = now.Add(time.Minute)
	svc.OnWildBattleVictory(context.Background(), []int64{1}, []int{25})

	kept, ok := svc.PeekOffer(1)
	if !ok || kept.QuestID != first.QuestID {
		t.Fatalf("valid offer must stay %d even when next roll would pick another quest, got %+v (%v)", first.QuestID, kept, ok)
	}
	reShown, ok := svc.TakePendingOffer(context.Background(), 1)
	if !ok || reShown.QuestID != first.QuestID {
		t.Fatalf("re-shown pending offer must stay %d, got %+v (%v)", first.QuestID, reShown, ok)
	}
}

func TestFIX103R1_Item7_DefaultRateBoundaryAndTenMinuteTTLBoundary(t *testing.T) {
	gd := loadTestAngelGameData(t)
	quests := &fakeActiveQuests{byChar: map[int64][]*domainquest.QuestProgress{}}
	daily := newFakeDailyLimiter(true)
	t0 := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)
	now := t0
	rollVal := 2
	svc := NewService(Deps{
		Data:   gd,
		Quests: quests,
		Daily:  daily,
		NowFn:  func() time.Time { return now },
		Roll: func(int) int {
			return rollVal
		},
		Logger: zap.NewNop(),
	})

	svc.OnWildBattleVictory(context.Background(), []int64{1}, []int{30})
	if _, ok := svc.PeekOffer(1); ok {
		t.Fatal("default 2% rate must NOT trigger when roll returns 2")
	}

	call := 0
	svc.rollFn = func(int) int {
		call++
		if call == 1 {
			return 1
		}
		return 0
	}
	svc.OnWildBattleVictory(context.Background(), []int64{1}, []int{30})
	offer, ok := svc.PeekOffer(1)
	if !ok {
		t.Fatal("default 2% rate MUST trigger when roll returns 1")
	}

	now = t0.Add(9*time.Minute + 59*time.Second)
	if _, ok := svc.PeekOffer(1); !ok {
		t.Fatal("offer must still be valid at 9m59s")
	}

	now = t0.Add(10 * time.Minute)
	if _, ok := svc.PeekOffer(1); ok {
		t.Fatal("offer must expire at exactly 10m00s")
	}

	call = 0
	svc.OnWildBattleVictory(context.Background(), []int64{1}, []int{30})
	offer2, ok := svc.PeekOffer(1)
	if !ok {
		t.Fatalf("expected second offer (prev=%d)", offer.QuestID)
	}
	now = now.Add(10 * time.Minute)
	if _, err := svc.ClaimOfferForAccept(context.Background(), 1, offer2.QuestID); !errors.Is(err, ErrNoOffer) {
		t.Fatalf("ClaimOfferForAccept at exact 10m00s must return ErrNoOffer, got %v", err)
	}
}

func TestFIX103R1_Item8_NonType12WithSubType12_1ExcludedFromPool(t *testing.T) {
	gdOnlyDecoy := gamedata.NewManager(nil, zap.NewNop())
	var decoyRaw []json.RawMessage
	for _, q := range []models.QuestTemplate{
		{ID: 7777, Name: "Decoy Daily", Type: 6, SubType: "12-1", MinLevel: 20, MaxLevel: 160},
		{ID: 7778, Name: "Decoy Newbie", Type: 1, SubType: "12-1", MinLevel: 20, MaxLevel: 160},
	} {
		b, _ := json.Marshal(q)
		decoyRaw = append(decoyRaw, b)
	}
	if err := gdOnlyDecoy.GetCache().LoadTable(models.TableQuest, decoyRaw); err != nil {
		t.Fatal(err)
	}
	if qid, ok := NewPool(gdOnlyDecoy).PickQuest(30, func(int) int { return 0 }); ok {
		t.Fatalf("non-type-12 quests with sub_type 12-1 must never enter pool, got %d", qid)
	}

	gdMixed := gamedata.NewManager(nil, zap.NewNop())
	realBytes, _ := json.Marshal(models.QuestTemplate{ID: 9012, Name: "Real Angel", Type: 12, SubType: "12-1", MinLevel: 20, MaxLevel: 160})
	if err := gdMixed.GetCache().LoadTable(models.TableQuest, append(decoyRaw, realBytes)); err != nil {
		t.Fatal(err)
	}
	qid, ok := NewPool(gdMixed).PickQuest(30, func(int) int { return 0 })
	if !ok || qid != 9012 {
		t.Fatalf("mixed pool must pick only type-12 quest 9012, got qid=%d ok=%v", qid, ok)
	}
}
