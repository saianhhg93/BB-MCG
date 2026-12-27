// FIX_78 Test #10: verifies book 2951 (buff 278) doubles only LoopSpiritualityID rewards while active,
// stops when expired, stacks duration (2 books = 2 hours), and does not double other loops.
package quest

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type stubSpiritBuffRepo struct {
	domainbuff.Repository
	buffs map[int]*domainbuff.Buff
}

func (r *stubSpiritBuffRepo) ListActive(_ context.Context, _ int64) ([]*domainbuff.Buff, error) {
	now := time.Now()
	var out []*domainbuff.Buff
	for _, b := range r.buffs {
		if b.ExpiresAt == nil || b.ExpiresAt.After(now) {
			cp := *b
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *stubSpiritBuffRepo) Upsert(_ context.Context, b *domainbuff.Buff) (*domainbuff.Buff, error) {
	if r.buffs == nil {
		r.buffs = map[int]*domainbuff.Buff{}
	}
	cp := *b
	r.buffs[cp.BuffID] = &cp
	return &cp, nil
}

func (r *stubSpiritBuffRepo) FindByCharacterAndBuff(_ context.Context, _ int64, bid int) (*domainbuff.Buff, error) {
	if r.buffs == nil {
		return nil, nil
	}
	b := r.buffs[bid]
	if b == nil {
		return nil, nil
	}
	cp := *b
	return &cp, nil
}

func (r *stubSpiritBuffRepo) ListByCharacter(ctx context.Context, charID int64) ([]*domainbuff.Buff, error) {
	return r.ListActive(ctx, charID)
}

func (r *stubSpiritBuffRepo) DeleteExpired(_ context.Context, _ int64, now time.Time) (int64, error) {
	var deleted int64
	for k, b := range r.buffs {
		if b.ExpiresAt != nil && !b.ExpiresAt.After(now) {
			delete(r.buffs, k)
			deleted++
		}
	}
	return deleted, nil
}

func TestFIX78B_Item10_SpiritBook2951DoublesOnlyLoop7AndStacksDuration(t *testing.T) {
	ctx := context.Background()
	loops := []models.QuestLoopTemplate{
		{ID: 7, Name: "Thần Tu", Num: 10, Refresh: 600, MinLevel: 50, MaxLevel: 160},
		{ID: 4, Name: "Trị An", Num: 10, Refresh: 600, MinLevel: 30, MaxLevel: 160},
	}
	quests := []models.QuestTemplate{
		{ID: 7001, Name: "TT1", Type: 7, SubType: "7-7", MinLevel: 1, MaxLevel: 160, Gender: 2},
		{ID: 4001, Name: "TA1", Type: 7, SubType: "7-4", MinLevel: 1, MaxLevel: 160, Gender: 2},
	}
	svc, c, _, _, _, _ := newFIX77LoopEnv(t, 100, loops, quests)
	b278, _ := json.Marshal(models.BuffTemplate{ID: 278, Name: "Nhân Đôi Thần Tu", Type: 4})
	_ = svc.gameDataManager.GetCache().LoadTable(models.TableBuff, []json.RawMessage{b278})
	buffRepo := &stubSpiritBuffRepo{buffs: map[int]*domainbuff.Buff{}}
	buffSvc := appbuff.NewService(buffRepo, svc.gameDataManager, zap.NewNop())
	svc.SetBuffChecker(buffSvc)

	b1, err := buffSvc.ExtendTimed(ctx, c.ID, domainbuff.DoubleSpiritualityBuffID, time.Hour, "levelling_book")
	if err != nil || b1 == nil {
		t.Fatalf("first ExtendTimed failed: %v", err)
	}
	b2, err := buffSvc.ExtendTimed(ctx, c.ID, domainbuff.DoubleSpiritualityBuffID, time.Hour, "levelling_book")
	if err != nil || b2 == nil || b2.ExpiresAt == nil {
		t.Fatalf("second ExtendTimed failed: %v", err)
	}
	if rem := time.Until(*b2.ExpiresAt); rem < 118*time.Minute || rem > 122*time.Minute {
		t.Fatalf("two books should stack to ~2 hours, got %v", rem)
	}

	c.Spirituality = "0"
	_, _, err = svc.TakeLoop(ctx, c.ID, 7)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.CompleteQuest(ctx, c.ID, 7001); err != nil {
		t.Fatal(err)
	}
	if c.Spirituality != "12000" {
		t.Fatalf("Thần Tu round 1 with buff 278 = %q, want 12000", c.Spirituality)
	}

	past := time.Now().Add(-time.Minute)
	buffRepo.buffs[domainbuff.DoubleSpiritualityBuffID].ExpiresAt = &past
	if _, _, err := svc.CompleteQuest(ctx, c.ID, 7001); err != nil {
		t.Fatal(err)
	}
	if c.Spirituality != "19000" {
		t.Fatalf("Thần Tu round 2 after expiry added wrong amount: total=%q want 19000 (12000+7000)", c.Spirituality)
	}

	expBefore := c.Experience
	_, _, _ = svc.TakeLoop(ctx, c.ID, 4)
	if _, _, err := svc.CompleteQuest(ctx, c.ID, 4001); err != nil {
		t.Fatal(err)
	}
	if got := c.Experience - expBefore; got != CalcLoopRoundRewards(4, 100, 1).CharExp {
		t.Fatalf("loop 4 EXP must not be affected by buff 278: got %d", got)
	}
}
