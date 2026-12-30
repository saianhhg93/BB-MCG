// FIX_103 R1 tests guarding write-only daily limiter (no GetDailyUse), active type-12 block, and DB error offer restore.
package quest

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	appangel "mcgame-server/internal/application/angel"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type writeOnlyAngelDaily struct {
	mu           sync.Mutex
	used         map[string]int
	failConsume  bool
	consumeCalls int
}

func newWriteOnlyAngelDaily() *writeOnlyAngelDaily {
	return &writeOnlyAngelDaily{used: make(map[string]int)}
}

func (d *writeOnlyAngelDaily) key(charID int64, itemID int, day time.Time) string {
	return fmt.Sprintf("%d:%d:%s", charID, itemID, day.Format("2006-01-02"))
}

func (d *writeOnlyAngelDaily) ConsumeDailyUse(_ context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.consumeCalls++
	if d.failConsume {
		return false, errors.New("daily db unavailable")
	}
	k := d.key(charID, itemID, day)
	if d.used[k] >= limit {
		return false, nil
	}
	d.used[k]++
	return true, nil
}

func (d *writeOnlyAngelDaily) RefundDailyUse(_ context.Context, charID int64, itemID int, day time.Time, amount int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, itemID, day)
	d.used[k] -= amount
	if d.used[k] < 0 {
		d.used[k] = 0
	}
	return nil
}

func setupAngelPartBR1(t *testing.T, roll func(int) int) (*Service, *appangel.Service, *angelMemQuestRepo, *writeOnlyAngelDaily, *domainchar.Character, time.Time) {
	t.Helper()
	gd := loadAngelQuestsGD(t)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)
	char := domainchar.NewCharacter(uuid.New(), "AngelR1Hero", 1, 0)
	char.ID = 60
	char.Level = 30
	charRepo := &questTestCharacterRepo{char: char}
	qRepo := newAngelMemQuestRepo()
	daily := newWriteOnlyAngelDaily()
	if _, hasReader := any(daily).(appangel.DailyUseReader); hasReader {
		t.Fatal("writeOnlyAngelDaily must NOT implement DailyUseReader")
	}
	if roll == nil {
		roll = func(int) int { return 0 }
	}
	angelSvc := appangel.NewService(appangel.Deps{
		Data: gd, Quests: qRepo, Daily: daily, NowFn: func() time.Time { return now }, Roll: roll, Logger: zap.NewNop(),
	})
	angelSvc.SetEncounterRate(100)

	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(charRepo)
	svc.SetNowFunc(func() time.Time { return now })
	svc.SetAngelQuestGate(angelSvc)
	return svc, angelSvc, qRepo, daily, char, now
}

func TestFIX103R1_Item1_WriteOnlyDailyLimitBlocksAcceptAndCachesExhausted(t *testing.T) {
	svc, angelSvc, qRepo, daily, char, now := setupAngelPartBR1(t, nil)
	ctx := context.Background()
	today := gametime.StartOfDay(now)
	daily.used[daily.key(char.ID, appangel.DailyCounterKey, today)] = appangel.DailyLimit

	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	offer, ok := angelSvc.PeekOffer(char.ID)
	if !ok {
		t.Fatal("expected first post-restart roll to create an offer without DailyUseReader")
	}

	if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, offer.QuestID, nil); err == nil {
		t.Fatal("accept MUST be rejected when ConsumeDailyUse returns false")
	} else if !strings.Contains(RuleErrorMessage(err), "đủ 3") {
		t.Fatalf("expected daily limit message containing 'đủ 3', got %q", RuleErrorMessage(err))
	}

	if active, err := qRepo.FindActiveByCharacter(ctx, char.ID); err != nil || len(active) != 0 {
		t.Fatalf("rejected quest must not be saved, got active=%d err=%v", len(active), err)
	}
	if _, err := qRepo.FindByCharacterAndQuest(ctx, char.ID, offer.QuestID); !errors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for rejected quest %d, got %v", offer.QuestID, err)
	}

	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	if _, ok := angelSvc.PeekOffer(char.ID); ok {
		t.Fatal("next wild victory on same day must NOT create an offer after DailyLimit was cached")
	}
}

func TestFIX103R1_Item3_ActiveType12BlocksAcceptingAnotherType12WithoutConsumingTurn(t *testing.T) {
	callIdx := 0
	rolls := []int{95, 0}
	svc, angelSvc, qRepo, daily, char, _ := setupAngelPartBR1(t, func(n int) int {
		if callIdx >= len(rolls) {
			return 0
		}
		v := rolls[callIdx]
		callIdx++
		if v >= n {
			return n - 1
		}
		return v
	})
	ctx := context.Background()

	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	offer, ok := angelSvc.PeekOffer(char.ID)
	if !ok || offer.QuestID != 9000 {
		t.Fatalf("expected offer 9000, got %+v (%v)", offer, ok)
	}

	active9013 := domainquest.NewQuestProgress(char.ID, 9013, nil)
	if err := qRepo.Save(ctx, active9013); err != nil {
		t.Fatal(err)
	}

	if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, 9000, nil); err == nil {
		t.Fatal("accepting 9000 while type-12 quest 9013 is active must be rejected")
	} else if RuleErrorMessage(err) != appangel.ErrAlreadyActive.Error() {
		t.Fatalf("expected ErrAlreadyActive message, got %q", RuleErrorMessage(err))
	}
	if daily.consumeCalls != 0 {
		t.Fatalf("rejected accept must not call ConsumeDailyUse, got %d calls", daily.consumeCalls)
	}
	if _, err := qRepo.FindByCharacterAndQuest(ctx, char.ID, 9000); !errors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("quest 9000 must not be saved, got err=%v", err)
	}
}

func TestFIX103R1_Item4_ConsumeDailyUseDBErrorKeepsOfferForRetry(t *testing.T) {
	svc, angelSvc, qRepo, daily, char, now := setupAngelPartBR1(t, nil)
	ctx := context.Background()

	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	offer, ok := angelSvc.PeekOffer(char.ID)
	if !ok {
		t.Fatal("expected offer")
	}

	daily.failConsume = true
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, offer.QuestID, nil); err == nil {
		t.Fatal("expected DB error from ConsumeDailyUse")
	}
	kept, ok := angelSvc.PeekOffer(char.ID)
	if !ok || kept.QuestID != offer.QuestID {
		t.Fatalf("DB error in ConsumeDailyUse must preserve offer %d, got %+v (%v)", offer.QuestID, kept, ok)
	}

	daily.failConsume = false
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, offer.QuestID, nil); err != nil {
		t.Fatalf("retry after DB recovers must succeed: %v", err)
	}
	if _, err := qRepo.FindByCharacterAndQuest(ctx, char.ID, offer.QuestID); err != nil {
		t.Fatalf("expected quest %d saved on retry, got err=%v", offer.QuestID, err)
	}
	if got := daily.used[daily.key(char.ID, appangel.DailyCounterKey, gametime.StartOfDay(now))]; got != 1 {
		t.Fatalf("expected 1 daily turn used after retry, got %d", got)
	}
}
