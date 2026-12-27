// FIX_84 Part B tests: round multiplier, level-200 clamp, daily repeat, abandon keeps turn, and cross-day finish.
package quest

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type classQuestDatedRepo struct {
	*questTestQuestRepo
	history []*domainquest.QuestHistory
}

func (r *classQuestDatedRepo) RecordHistory(_ context.Context, h *domainquest.QuestHistory) error {
	cp := *h
	r.history = append(r.history, &cp)
	return nil
}

func (r *classQuestDatedRepo) GetCompletedQuestIDs(_ context.Context, charID int64) ([]int, error) {
	seen := make(map[int]bool)
	var out []int
	for _, h := range r.history {
		if h.CharacterID == charID && !seen[h.QuestID] {
			seen[h.QuestID] = true
			out = append(out, h.QuestID)
		}
	}
	return out, nil
}

func (r *classQuestDatedRepo) GetCompletedQuestIDsWithDate(_ context.Context, charID int64) (map[int]time.Time, error) {
	out := make(map[int]time.Time)
	for _, h := range r.history {
		if h.CharacterID != charID {
			continue
		}
		if prev, ok := out[h.QuestID]; !ok || h.CompletedAt.After(prev) {
			out[h.QuestID] = h.CompletedAt
		}
	}
	return out, nil
}

func (r *classQuestDatedRepo) CountQuestCompletionsSince(_ context.Context, charID int64, since time.Time) (map[int]int, error) {
	out := make(map[int]int)
	for _, h := range r.history {
		if h.CharacterID == charID && !h.CompletedAt.Before(since) {
			out[h.QuestID]++
		}
	}
	return out, nil
}

func TestClassQuest_RoundMultiplier(t *testing.T) {
	gm := newClassQuestSixClanGameData(t)
	char := &domainchar.Character{ID: 11, Level: 100, ClassID: 4, Gender: 0, MapID: 32, QuestN: 999}
	charRepo := &questTestCharacterRepo{char: char}
	qRepo := &classQuestDatedRepo{questTestQuestRepo: newQuestTestQuestRepo()}
	featRepo := newClassQuestMemFeatureRepo()
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gm)
	svc.SetCharacterRepository(charRepo)
	svc.SetFeatureStateRepository(featRepo)
	svc.SetNowFunc(func() time.Time { return now })

	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: char.ID,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"day": gametime.DayKey(now), "n": 0, "d": 0, "offer": 6051},
	})
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(context.Background(), char.ID, 6051, nil); err != nil {
		t.Fatalf("round 1 accept: %v", err)
	}
	_, r1, err := svc.CompleteQuestWithChoice(context.Background(), char.ID, 6051, 0)
	if err != nil {
		t.Fatalf("round 1 CompleteQuestWithChoice: %v", err)
	}
	wantR1 := predef.CalcClassQuestExp(100, 0)
	if got := r1["exp"].(int64); got != wantR1 {
		t.Fatalf("round 1 exp = %d, want %d (0.6x ignoring QuestN=999)", got, wantR1)
	}

	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: char.ID,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"day": gametime.DayKey(now), "n": 9, "d": 9, "offer": 6101},
	})
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(context.Background(), char.ID, 6101, nil); err != nil {
		t.Fatalf("round 10 accept: %v", err)
	}
	_, r10, err := svc.CompleteQuestWithChoice(context.Background(), char.ID, 6101, 0)
	if err != nil {
		t.Fatalf("round 10 CompleteQuestWithChoice: %v", err)
	}
	wantR10 := predef.CalcClassQuestExp(100, 9)
	if got := r10["exp"].(int64); got != wantR10 {
		t.Fatalf("round 10 exp = %d, want %d (1.5x)", got, wantR10)
	}

	char.Level = 200
	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: char.ID,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"day": gametime.DayKey(now), "n": 0, "d": 0, "offer": 6550},
	})
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(context.Background(), char.ID, 6550, nil); err != nil {
		t.Fatalf("level 200 accept: %v", err)
	}
	_, r200, err := svc.CompleteQuestWithChoice(context.Background(), char.ID, 6550, 0)
	if err != nil {
		t.Fatalf("level 200 CompleteQuestWithChoice: %v", err)
	}
	wantExp160 := predef.CalcClassQuestExp(160, 0)
	wantMoney160 := predef.CalcClassQuestMoney(160, 0)
	if got := r200["exp"].(int64); got != wantExp160 {
		t.Fatalf("level 200 exp = %d, want %d (clamped to 160)", got, wantExp160)
	}
	if got := r200["money"].(int64); got != wantMoney160 {
		t.Fatalf("level 200 money = %d, want %d (clamped to 160)", got, wantMoney160)
	}
}

func TestClassQuest_Level200Reward(t *testing.T) {
	exp160 := predef.CalcClassQuestExp(160, 0)
	exp200 := predef.CalcClassQuestExp(200, 0)
	if exp200 != exp160 {
		t.Fatalf("level 200 exp %d != level 160 exp %d", exp200, exp160)
	}
	m160 := predef.CalcClassQuestMoney(160, 0)
	m200 := predef.CalcClassQuestMoney(200, 0)
	if m200 != m160 {
		t.Fatalf("level 200 money %d != level 160 money %d", m200, m160)
	}
}

func TestClassQuest_RepeatNextDay(t *testing.T) {
	gm := newClassQuestSixClanGameData(t)
	char := &domainchar.Character{ID: 12, Level: 40, ClassID: 4, Gender: 0, MapID: 32}
	charRepo := &questTestCharacterRepo{char: char}
	qRepo := &classQuestDatedRepo{questTestQuestRepo: newQuestTestQuestRepo()}
	featRepo := newClassQuestMemFeatureRepo()
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gm)
	svc.SetCharacterRepository(charRepo)
	svc.SetFeatureStateRepository(featRepo)
	svc.SetNowFunc(func() time.Time { return now })

	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: char.ID,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"day": "2026-12-27", "n": 0, "d": 0, "offer": 6001},
	})
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(context.Background(), char.ID, 6001, nil); err != nil {
		t.Fatalf("accept 6001 day 1: %v", err)
	}
	if _, _, err := svc.CompleteQuestWithChoice(context.Background(), char.ID, 6001, 0); err != nil {
		t.Fatalf("complete 6001 day 1: %v", err)
	}
	completedToday, _ := svc.GetCompletedQuestIDs(context.Background(), char.ID)
	foundToday := false
	for _, id := range completedToday {
		if id == 6001 {
			foundToday = true
		}
	}
	if !foundToday {
		t.Fatalf("expected 6001 to be blocked as completed today, got %v", completedToday)
	}

	now = now.Add(24 * time.Hour)
	completedNext, _ := svc.GetCompletedQuestIDs(context.Background(), char.ID)
	for _, id := range completedNext {
		if id == 6001 {
			t.Fatalf("expected 6001 to reset next day, got %v", completedNext)
		}
	}
	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: char.ID,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"day": "2026-12-28", "n": 0, "d": 0, "offer": 6001},
	})
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(context.Background(), char.ID, 6001, nil); err != nil {
		t.Fatalf("re-accept 6001 day 2 failed: %v", err)
	}
}

func TestClassQuest_AbandonKeepsTurn(t *testing.T) {
	gm := newClassQuestSixClanGameData(t)
	char := &domainchar.Character{ID: 13, Level: 40, ClassID: 4, Gender: 0, MapID: 32}
	charRepo := &questTestCharacterRepo{char: char}
	qRepo := &classQuestDatedRepo{questTestQuestRepo: newQuestTestQuestRepo()}
	featRepo := newClassQuestMemFeatureRepo()
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)

	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gm)
	svc.SetCharacterRepository(charRepo)
	svc.SetFeatureStateRepository(featRepo)
	svc.SetNowFunc(func() time.Time { return now })

	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: char.ID,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"day": "2026-12-27", "n": 0, "d": 0, "offer": 6001},
	})
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(context.Background(), char.ID, 6001, nil); err != nil {
		t.Fatalf("accept: %v", err)
	}
	if err := svc.AbandonQuest(context.Background(), char.ID, 6001); err != nil {
		t.Fatalf("abandon: %v", err)
	}
	st, _ := svc.loadClassQuestState(context.Background(), char.ID)
	if st.N != 1 || st.D != 0 {
		t.Fatalf("expected n=1 d=0 after abandon, got %+v", st)
	}
}

func TestClassQuest_AcceptYesterdayFinishToday(t *testing.T) {
	gm := newClassQuestSixClanGameData(t)
	char := &domainchar.Character{ID: 14, Level: 40, ClassID: 4, Gender: 0, MapID: 32}
	charRepo := &questTestCharacterRepo{char: char}
	qRepo := &classQuestDatedRepo{questTestQuestRepo: newQuestTestQuestRepo()}
	featRepo := newClassQuestMemFeatureRepo()
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gm)
	svc.SetCharacterRepository(charRepo)
	svc.SetFeatureStateRepository(featRepo)
	svc.SetNowFunc(func() time.Time { return now })

	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: char.ID,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"day": gametime.DayKey(now), "n": 0, "d": 0, "offer": 6001},
	})
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(context.Background(), char.ID, 6001, nil); err != nil {
		t.Fatalf("accept yesterday: %v", err)
	}
	now = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	if _, _, err := svc.CompleteQuestWithChoice(context.Background(), char.ID, 6001, 0); err != nil {
		t.Fatalf("complete today: %v", err)
	}
	st, _ := svc.loadClassQuestState(context.Background(), char.ID)
	if st.D != 1 || st.N != 0 {
		t.Fatalf("expected today d=1 n=0, got %+v", st)
	}
}
