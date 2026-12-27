// FIX_80A Part D tests: atomic Pharaoh reward flush (PreLogin in-place vs PlayEnd callbacks), bag-full, and rollback.
package instance

import (
	"context"
	"errors"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap/zaptest"
)

type rewTestItemRepo struct {
	nextID int64
	items  map[int64]*domainitem.Item
}

func newRewTestItemRepo() *rewTestItemRepo {
	return &rewTestItemRepo{nextID: 1, items: make(map[int64]*domainitem.Item)}
}
func (r *rewTestItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	if it, ok := r.items[id]; ok {
		return it.Clone(), nil
	}
	return nil, errors.New("not found")
}
func (r *rewTestItemRepo) FindByCharacterID(_ context.Context, cid int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *rewTestItemRepo) FindByCharacterAndSlotType(_ context.Context, cid int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *rewTestItemRepo) FindBySlot(_ context.Context, cid int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st && it.SlotIndex == idx {
			return it.Clone(), nil
		}
	}
	return nil, errors.New("empty")
}
func (r *rewTestItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *rewTestItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	it.ID = r.nextID
	r.nextID++
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *rewTestItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *rewTestItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *rewTestItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *rewTestItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *rewTestItemRepo) UpdateStack(_ context.Context, id int64, stack int) error {
	if it, ok := r.items[id]; ok {
		it.StackCount = stack
	}
	return nil
}
func (r *rewTestItemRepo) FindFirstEmptySlot(_ context.Context, cid int64, st domainitem.SlotType, maxSlots int) (int, error) {
	used := map[int]bool{}
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			used[it.SlotIndex] = true
		}
	}
	for i := 0; i < maxSlots; i++ {
		if !used[i] {
			return i, nil
		}
	}
	return -1, errors.New("full")
}
func (r *rewTestItemRepo) CountBySlotType(_ context.Context, cid int64, st domainitem.SlotType) (int, error) {
	n := 0
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			n++
		}
	}
	return n, nil
}

type rewMemDungeonRepo struct {
	lifeMemDungeonRepo
}

func (r *rewMemDungeonRepo) SetMemberPendingReward(_ context.Context, runID, cid int64, rw dungeonrun.PendingReward) (bool, error) {
	run, ok := r.runs[runID]
	if !ok {
		return false, nil
	}
	m, ok := run.Members[cid]
	if !ok || m.RewardState != dungeonrun.RewardStateNone {
		return false, nil
	}
	m.RewardState = dungeonrun.RewardStatePending
	m.Reward = rw
	return true, nil
}
func (r *rewMemDungeonRepo) ClaimMemberReward(_ context.Context, runID, cid int64) (bool, error) {
	run, ok := r.runs[runID]
	if !ok {
		return false, nil
	}
	m, ok := run.Members[cid]
	if !ok || m.RewardState != dungeonrun.RewardStatePending {
		return false, nil
	}
	m.RewardState = dungeonrun.RewardStateClaimed
	return true, nil
}
func (r *rewMemDungeonRepo) SetMemberDailyReward(ctx context.Context, runID, charID int64, rw dungeonrun.PendingReward, _ string) (bool, error) {
	return r.SetMemberPendingReward(ctx, runID, charID, rw)
}
func (r *rewMemDungeonRepo) ListDailyRewarded(context.Context, string, string, []int64) ([]int64, error) {
	return nil, nil
}
func (r *rewMemDungeonRepo) RevertMemberRewardPending(_ context.Context, runID, cid int64) (bool, error) {
	run, ok := r.runs[runID]
	if !ok {
		return false, nil
	}
	m, ok := run.Members[cid]
	if !ok || m.RewardState != dungeonrun.RewardStateClaimed {
		return false, nil
	}
	m.RewardState = dungeonrun.RewardStatePending
	return true, nil
}
func (r *rewMemDungeonRepo) ListPendingRewards(_ context.Context, cid int64) ([]dungeonrun.PendingRewardRecord, error) {
	var out []dungeonrun.PendingRewardRecord
	for _, run := range r.runs {
		if m, ok := run.Members[cid]; ok && m.RewardState == dungeonrun.RewardStatePending {
			out = append(out, dungeonrun.PendingRewardRecord{RunID: run.ID, Dungeon: run.Dungeon, Reward: m.Reward})
		}
	}
	return out, nil
}

type failUpdateCharRepo struct {
	lifeMemCharRepo
	failUpdate bool
}

func (r *failUpdateCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	if r.failUpdate {
		return errors.New("forced update fail")
	}
	r.chars[c.ID] = c.Clone()
	return nil
}

func TestDungeonRewardService_RollbackAndFlush(t *testing.T) {
	logger := zaptest.NewLogger(t)
	dRepo := &rewMemDungeonRepo{lifeMemDungeonRepo{runs: map[int64]*dungeonrun.Run{}}}
	runs := dungeonrun.NewService(dRepo)
	runs.SetClock(func() time.Time { return time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC) })
	spec, _ := dungeonrun.SpecByKey(dungeonrun.DesertTreasureKey)
	run, _ := runs.CreateRun(context.Background(), spec, 1, 1, 1, []int64{1})
	reward := dungeonrun.CalcFinalReward(spec.Final, 60, func() float64 { return 0.25 })
	_, _ = runs.SetPendingReward(context.Background(), run.ID, 1, reward)

	cRepo := &failUpdateCharRepo{
		lifeMemCharRepo: lifeMemCharRepo{chars: map[int64]*domainchar.Character{
			1: {ID: 1, Name: "P1", Level: 60, MoneyBind: 1000},
		}},
		failUpdate: true,
	}
	iRepo := newRewTestItemRepo()
	itemSvc := appitem.NewService(iRepo, logger)
	svc := NewDungeonRewardService(runs, appchar.NewService(cRepo, logger), itemSvc, logger)

	conn := infrartmp.NewConnection(1, nil, nil, logger)
	spy := &lifeSpyTransport{}
	conn.SetTransport(spy)

	svc.FlushPendingForChar(context.Background(), conn, cRepo.chars[1], true)
	if pending, _ := runs.ListPendingRewards(context.Background(), 1); len(pending) != 1 {
		t.Fatal("char update failure must revert reward_state back to pending")
	}
	if len(iRepo.items) != 0 {
		t.Fatalf("char update failure must undo granted items, found %d", len(iRepo.items))
	}

	cRepo.failUpdate = false
	ch := cRepo.chars[1].Clone()
	svc.FlushPendingForChar(context.Background(), conn, ch, false)
	if len(spy.msgs) != 0 {
		t.Fatalf("PreLogin flush (sendCallbacks=false) must not send callbacks, got %+v", spy.msgs)
	}
	if ch.MoneyBind != 1000+77039 {
		t.Fatalf("PreLogin flush must update char MoneyBind in-place, got %d", ch.MoneyBind)
	}
	if pending, _ := runs.ListPendingRewards(context.Background(), 1); len(pending) != 0 {
		t.Fatal("reward should be claimed after successful flush")
	}
}
