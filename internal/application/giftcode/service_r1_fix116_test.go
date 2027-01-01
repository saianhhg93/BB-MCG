// Red-first and regression tests for FIX_116 Review Round 1 (G1 SavePlayer flush, G2 deferred quest progress).
package giftcode

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type cachedCharStore struct {
	*memCharStore
	mu              sync.Mutex
	persisted       *domainchar.Character
	savePlayerErr   error
	savePlayerCalls int
	events          *[]string
	inLockCheck     func() bool
	saveInLock      []bool
}

func (s *cachedCharStore) Save(ctx context.Context, char *domainchar.Character) error {
	s.mu.Lock()
	if s.events != nil {
		*s.events = append(*s.events, "charStore.Save")
	}
	s.mu.Unlock()
	return s.memCharStore.Save(ctx, char)
}

func (s *cachedCharStore) Update(ctx context.Context, c *domainchar.Character) error {
	return s.Save(ctx, c)
}

func (s *cachedCharStore) SavePlayer(_ context.Context, _ int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.savePlayerCalls++
	if s.inLockCheck != nil {
		s.saveInLock = append(s.saveInLock, s.inLockCheck())
	}
	if s.events != nil {
		*s.events = append(*s.events, "SavePlayer")
	}
	if s.savePlayerErr != nil {
		return s.savePlayerErr
	}
	s.memCharStore.mu.Lock()
	if s.memCharStore.char != nil {
		s.persisted = s.memCharStore.char.Clone()
	}
	s.memCharStore.mu.Unlock()
	return nil
}

type questCall struct {
	itemID int
	amount int
}

type spyQuestService struct {
	mu     sync.Mutex
	calls  []questCall
	events *[]string
}

func (q *spyQuestService) OnItemCollected(_ context.Context, _ int64, itemID int, amount int) ([]*quest.QuestProgress, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.calls = append(q.calls, questCall{itemID: itemID, amount: amount})
	if q.events != nil {
		*q.events = append(*q.events, "OnItemCollected")
	}
	return nil, nil
}

type lockTrackingItemService struct {
	*appitem.Service
	mu     sync.Mutex
	inLock bool
}

func (w *lockTrackingItemService) LockCharacter(charID int64) func() {
	unlock := w.Service.LockCharacter(charID)
	w.mu.Lock()
	w.inLock = true
	w.mu.Unlock()
	return func() {
		w.mu.Lock()
		w.inLock = false
		w.mu.Unlock()
		unlock()
	}
}

func (w *lockTrackingItemService) isLocked() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.inLock
}

type failingItemRepo struct {
	*memrepo.Items
	failTemplateID int
}

func (r *failingItemRepo) Create(ctx context.Context, it *domainitem.Item) error {
	if it != nil && it.TemplateID == r.failTemplateID {
		return errors.New("forced item create failure")
	}
	return r.Items.Create(ctx, it)
}

func TestFix116R1G1RedeemFlushesOnlineCharacter(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "OnlineHero", 1, 0)
	char.ID = 1
	char.BagSlotNum = 1
	store := &cachedCharStore{memCharStore: &memCharStore{char: char.Clone()}, persisted: char.Clone()}
	ir := memrepo.NewItems()
	gd := newTestGD(t)
	isvc := appitem.NewService(ir, zap.NewNop())
	isvc.SetGameDataManager(gd)
	isvc.SetCharacterRepository(store)
	tracked := &lockTrackingItemService{Service: isvc}
	store.inLockCheck = tracked.isLocked

	campRewards := []RewardRow{{RewardType: "gold_bind", Amount: 500}}
	repo := &fakeGiftRepo{
		preview:       &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: campRewards},
		redeem:        &CampaignRedeem{OK: true, Reason: ReasonOK, RedemptionID: 101, Rewards: campRewards},
		legacyPreview: &LegacyReward{OK: true, Reason: ReasonOK, GoldBind: 50},
		legacyRedeem:  &LegacyReward{OK: true, Reason: ReasonOK, GoldBind: 50},
	}
	svc := NewService(repo, store, tracked, gd, zap.NewNop())
	svc.SetPlayerSaver(store)

	if _, err := svc.Redeem(context.Background(), 1, "GCAMP101"); err != nil {
		t.Fatalf("campaign redeem err: %v", err)
	}
	if store.persisted.GoldBind != 500 || store.savePlayerCalls != 1 {
		t.Fatalf("campaign flush wrong: persisted=%d calls=%d", store.persisted.GoldBind, store.savePlayerCalls)
	}
	if len(store.saveInLock) != 1 || !store.saveInLock[0] {
		t.Fatalf("campaign SavePlayer must run inside LockCharacter, got %v", store.saveInLock)
	}

	repo.preview = nil
	repo.redeem = nil
	if _, err := svc.Redeem(context.Background(), 1, "GLEG0102"); err != nil {
		t.Fatalf("legacy redeem err: %v", err)
	}
	if store.persisted.GoldBind != 550 || store.savePlayerCalls != 2 {
		t.Fatalf("legacy flush wrong: persisted=%d calls=%d", store.persisted.GoldBind, store.savePlayerCalls)
	}
	if len(store.saveInLock) != 2 || !store.saveInLock[1] {
		t.Fatalf("legacy SavePlayer must run inside LockCharacter, got %v", store.saveInLock)
	}
}

func TestFix116R1G1SavePlayerErrorNoRefundAndLogs(t *testing.T) {
	core, logs := observer.New(zapcore.ErrorLevel)
	logger := zap.New(core)
	char := domainchar.NewCharacter(uuid.New(), "FlushErrHero", 1, 0)
	char.ID = 1
	char.BagSlotNum = 1
	store := &cachedCharStore{
		memCharStore:  &memCharStore{char: char.Clone()},
		persisted:     char.Clone(),
		savePlayerErr: errors.New("db offline"),
	}
	ir := memrepo.NewItems()
	gd := newTestGD(t)
	isvc := appitem.NewService(ir, logger)
	isvc.SetGameDataManager(gd)
	isvc.SetCharacterRepository(store)

	campRewards := []RewardRow{
		{RewardType: "gold_bind", Amount: 300},
		{RewardType: "item", Amount: 2, Payload: map[string]interface{}{"item_id": float64(9001), "template_table_id": float64(29), "count": float64(2)}},
	}
	repo := &fakeGiftRepo{
		preview:       &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: campRewards},
		redeem:        &CampaignRedeem{OK: true, Reason: ReasonOK, RedemptionID: 777, Rewards: campRewards},
		legacyPreview: &LegacyReward{OK: true, Reason: ReasonOK, GoldBind: 80},
		legacyRedeem:  &LegacyReward{OK: true, Reason: ReasonOK, GoldBind: 80},
	}
	svc := NewService(repo, store, isvc, gd, logger)
	svc.SetPlayerSaver(store)

	res, err := svc.Redeem(context.Background(), 1, "GFLUSH01")
	if err != nil || res == nil {
		t.Fatalf("expected success when SavePlayer fails, got res=%v err=%v", res, err)
	}
	if len(repo.refundedIDs) != 0 || store.memCharStore.char.GoldBind != 300 {
		t.Fatalf("must not refund or lose buffered reward: refunded=%v goldBind=%d", repo.refundedIDs, store.memCharStore.char.GoldBind)
	}
	bag, _ := ir.FindByCharacterAndSlotType(context.Background(), 1, domainitem.SlotTypeBag)
	if len(bag) != 1 || bag[0].StackCount != 2 {
		t.Fatalf("granted items must remain in bag, got %+v", bag)
	}
	entries := logs.FilterMessage("giftcode: SavePlayer failed after reward grant").All()
	if len(entries) != 1 || entries[0].ContextMap()["redemption_id"] != int64(777) {
		t.Fatalf("expected 1 error log with redemption_id=777, got %d entries", len(entries))
	}

	repo.preview = nil
	repo.redeem = nil
	resLeg, errLeg := svc.Redeem(context.Background(), 1, "GFLUSHL2")
	if errLeg != nil || resLeg == nil {
		t.Fatalf("expected legacy success when SavePlayer fails, got res=%v err=%v", resLeg, errLeg)
	}
	if repo.legacyRefunded != 0 || store.memCharStore.char.GoldBind != 380 {
		t.Fatalf("legacy must not refund or lose buffered reward: refunded=%d goldBind=%d", repo.legacyRefunded, store.memCharStore.char.GoldBind)
	}
	if logs.FilterMessage("giftcode: SavePlayer failed after reward grant").Len() != 2 {
		t.Fatalf("expected 2 total error logs after legacy SavePlayer failure, got %d", logs.Len())
	}
}

func TestFix116R1G1RefusalsSkipSavePlayer(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "RefuseHero", 1, 0)
	char.ID = 1
	char.BagSlotNum = 1
	store := &cachedCharStore{memCharStore: &memCharStore{char: char.Clone()}, persisted: char.Clone()}
	ir := memrepo.NewItems()
	ir.FillBag(1, 500, 30)
	gd := newTestGD(t)
	isvc := appitem.NewService(ir, zap.NewNop())
	isvc.SetGameDataManager(gd)
	isvc.SetCharacterRepository(store)

	itemRewards := []RewardRow{{RewardType: "item", Amount: 1, Payload: map[string]interface{}{"item_id": float64(5001), "template_table_id": float64(19), "count": float64(1)}}}
	cases := []struct {
		name string
		code string
		repo *fakeGiftRepo
	}{
		{name: "invalid_len", code: "BAD", repo: &fakeGiftRepo{}},
		{name: "not_found", code: "GMISS001", repo: &fakeGiftRepo{}},
		{name: "expired", code: "GEXPIR01", repo: &fakeGiftRepo{preview: &CampaignPreview{OK: false, Reason: ReasonExpired}}},
		{name: "already_redeemed", code: "GUSED001", repo: &fakeGiftRepo{preview: &CampaignPreview{OK: false, Reason: ReasonAlreadyRedeemed}}},
		{name: "bag_full", code: "GFULL001", repo: &fakeGiftRepo{preview: &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: itemRewards}}},
	}
	for _, tc := range cases {
		svc := NewService(tc.repo, store, isvc, gd, zap.NewNop())
		svc.SetPlayerSaver(store)
		if _, err := svc.Redeem(context.Background(), 1, tc.code); err == nil {
			t.Fatalf("%s: expected refusal error", tc.name)
		}
	}
	if store.savePlayerCalls != 0 {
		t.Fatalf("expected 0 SavePlayer calls for refusals, got %d", store.savePlayerCalls)
	}
}

func TestFix116R1G2QuestNotCreditedOnSaveError(t *testing.T) {
	cs, ir, isvc, gd := newFixture(t)
	spy := &spyQuestService{}
	isvc.SetQuestService(spy)
	cs.saveErr = errors.New("save failed")

	rewards := []RewardRow{
		{RewardType: "item", Amount: 7, Payload: map[string]interface{}{"item_id": float64(9001), "template_table_id": float64(29), "count": float64(7)}},
		{RewardType: "gold_bind", Amount: 100},
	}
	repo := &fakeGiftRepo{
		preview: &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: rewards},
		redeem:  &CampaignRedeem{OK: true, Reason: ReasonOK, RedemptionID: 202, Rewards: rewards},
	}
	svc := NewService(repo, cs, isvc, gd, zap.NewNop())

	if _, err := svc.Redeem(context.Background(), 1, "GQUEST01"); err == nil {
		t.Fatalf("expected refusal error when charStore.Save fails")
	}
	bag, _ := ir.FindByCharacterAndSlotType(context.Background(), 1, domainitem.SlotTypeBag)
	if len(bag) != 0 || len(spy.calls) != 0 || len(repo.refundedIDs) != 1 || repo.refundedIDs[0] != 202 {
		t.Fatalf("unexpected rollback state: bag=%d quest=%+v refunded=%v", len(bag), spy.calls, repo.refundedIDs)
	}
}

func TestFix116R1G2QuestNotCreditedOnMidGrantItemError(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "MidFailHero", 1, 0)
	char.ID = 1
	char.BagSlotNum = 1
	store := &cachedCharStore{memCharStore: &memCharStore{char: char.Clone()}, persisted: char.Clone()}
	baseRepo := memrepo.NewItems()
	failRepo := &failingItemRepo{Items: baseRepo, failTemplateID: 9002}
	gd := newTestGD(t)
	isvc := appitem.NewService(failRepo, zap.NewNop())
	isvc.SetGameDataManager(gd)
	isvc.SetCharacterRepository(store)
	spy := &spyQuestService{}
	isvc.SetQuestService(spy)

	rewards := []RewardRow{
		{RewardType: "item", Amount: 3, Payload: map[string]interface{}{"item_id": float64(9001), "template_table_id": float64(29), "count": float64(3)}},
		{RewardType: "item", Amount: 4, Payload: map[string]interface{}{"item_id": float64(9002), "template_table_id": float64(29), "count": float64(4)}},
	}
	repo := &fakeGiftRepo{
		preview: &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: rewards},
		redeem:  &CampaignRedeem{OK: true, Reason: ReasonOK, RedemptionID: 303, Rewards: rewards},
	}
	svc := NewService(repo, store, isvc, gd, zap.NewNop())
	svc.SetPlayerSaver(store)

	if _, err := svc.Redeem(context.Background(), 1, "GMIDFL01"); err == nil {
		t.Fatalf("expected error when second item grant fails")
	}
	bag, _ := baseRepo.FindByCharacterAndSlotType(context.Background(), 1, domainitem.SlotTypeBag)
	if len(bag) != 0 || len(spy.calls) != 0 || store.savePlayerCalls != 0 || len(repo.refundedIDs) != 1 {
		t.Fatalf("unexpected mid-grant rollback state: bag=%d quest=%+v savePlayer=%d refunded=%v", len(bag), spy.calls, store.savePlayerCalls, repo.refundedIDs)
	}
}

func TestFix116R1G2QuestCreditedOnceAfterSaveAndFlush(t *testing.T) {
	var events []string
	char := domainchar.NewCharacter(uuid.New(), "QuestOKHero", 1, 0)
	char.ID = 1
	char.BagSlotNum = 1
	store := &cachedCharStore{memCharStore: &memCharStore{char: char.Clone()}, persisted: char.Clone(), events: &events}
	ir := memrepo.NewItems()
	gd := newTestGD(t)
	isvc := appitem.NewService(ir, zap.NewNop())
	isvc.SetGameDataManager(gd)
	isvc.SetCharacterRepository(store)
	spy := &spyQuestService{events: &events}
	isvc.SetQuestService(spy)

	rewards := []RewardRow{
		{RewardType: "item", Amount: 7, Payload: map[string]interface{}{"item_id": float64(9001), "template_table_id": float64(29), "count": float64(7)}},
		{RewardType: "gold_bind", Amount: 100},
	}
	repo := &fakeGiftRepo{
		preview:       &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: rewards},
		redeem:        &CampaignRedeem{OK: true, Reason: ReasonOK, RedemptionID: 404, Rewards: rewards},
		legacyPreview: &LegacyReward{OK: true, Reason: ReasonOK, GoldBind: 25, ItemID: 9002, ItemQty: 5},
		legacyRedeem:  &LegacyReward{OK: true, Reason: ReasonOK, GoldBind: 25, ItemID: 9002, ItemQty: 5},
	}
	svc := NewService(repo, store, isvc, gd, zap.NewNop())
	svc.SetPlayerSaver(store)

	wantEvents := []string{"charStore.Save", "SavePlayer", "OnItemCollected"}
	if _, err := svc.Redeem(context.Background(), 1, "GQUESTOK"); err != nil {
		t.Fatalf("campaign redeem err: %v", err)
	}
	if !reflect.DeepEqual(events, wantEvents) || !reflect.DeepEqual(spy.calls, []questCall{{itemID: 9001, amount: 7}}) {
		t.Fatalf("unexpected campaign order/calls: events=%v calls=%+v", events, spy.calls)
	}

	events = nil
	spy.calls = nil
	repo.preview = nil
	repo.redeem = nil
	if _, err := svc.Redeem(context.Background(), 1, "GLEGOK01"); err != nil {
		t.Fatalf("legacy redeem err: %v", err)
	}
	if !reflect.DeepEqual(events, wantEvents) || !reflect.DeepEqual(spy.calls, []questCall{{itemID: 9002, amount: 5}}) {
		t.Fatalf("unexpected legacy order/calls: events=%v calls=%+v", events, spy.calls)
	}
}
