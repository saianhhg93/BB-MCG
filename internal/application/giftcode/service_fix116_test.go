// Unit and Postgres concurrency tests for FIX_116 Part B giftcode redemption service.
package giftcode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type memCharStore struct {
	mu      sync.Mutex
	char    *domainchar.Character
	saveErr error
}

func (s *memCharStore) GetByID(_ context.Context, _ int64) (*domainchar.Character, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.char == nil {
		return nil, errors.New("not found")
	}
	return s.char.Clone(), nil
}

func (s *memCharStore) Save(_ context.Context, char *domainchar.Character) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saveErr != nil {
		return s.saveErr
	}
	s.char = char.Clone()
	return nil
}

func (s *memCharStore) FindByID(ctx context.Context, id int64) (*domainchar.Character, error) {
	return s.GetByID(ctx, id)
}
func (s *memCharStore) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (s *memCharStore) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (s *memCharStore) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (s *memCharStore) Create(context.Context, *domainchar.Character) error { return nil }
func (s *memCharStore) Update(ctx context.Context, c *domainchar.Character) error {
	return s.Save(ctx, c)
}
func (s *memCharStore) Delete(context.Context, int64) error                { return nil }
func (s *memCharStore) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (s *memCharStore) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (s *memCharStore) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (s *memCharStore) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 0, false, nil
}
func (s *memCharStore) SetMaxVigor(context.Context, int64, int) error { return nil }
func (s *memCharStore) FindInactiveBefore(context.Context, interface{}) ([]*domainchar.Character, error) {
	return nil, nil
}

type fakeGiftRepo struct {
	mu             sync.Mutex
	preview        *CampaignPreview
	redeem         *CampaignRedeem
	legacyPreview  *LegacyReward
	legacyRedeem   *LegacyReward
	redeemCalls    int
	refundedIDs    []int64
	legacyRefunded int
}

func (r *fakeGiftRepo) PreviewCampaignCode(context.Context, string, int64) (*CampaignPreview, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.preview == nil {
		return &CampaignPreview{OK: false, Reason: ReasonNotFound}, nil
	}
	return r.preview, nil
}

func (r *fakeGiftRepo) RedeemCampaignCode(context.Context, string, int64) (*CampaignRedeem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.redeemCalls++
	if r.redeem == nil {
		return &CampaignRedeem{OK: false, Reason: ReasonNotFound}, nil
	}
	return r.redeem, nil
}

func (r *fakeGiftRepo) RefundCampaignRedemption(_ context.Context, id int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.refundedIDs = append(r.refundedIDs, id)
	return true, nil
}

func (r *fakeGiftRepo) PreviewLegacyCode(context.Context, string, int64) (*LegacyReward, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.legacyPreview == nil {
		return &LegacyReward{OK: false, Reason: ReasonNotFound}, nil
	}
	return r.legacyPreview, nil
}

func (r *fakeGiftRepo) RedeemLegacyCode(context.Context, string, int64) (*LegacyReward, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.redeemCalls++
	if r.legacyRedeem == nil {
		return &LegacyReward{OK: false, Reason: ReasonNotFound}, nil
	}
	return r.legacyRedeem, nil
}

func (r *fakeGiftRepo) RefundLegacyCode(context.Context, string, int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.legacyRefunded++
	return true, nil
}

func newTestGD(t *testing.T) *gamedata.Manager {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{
		json.RawMessage(`{"id":5001,"name":"Kiếm Thử","kind":1,"position":3,"stack_max":1,"color_code":2,"t":0}`),
		json.RawMessage(`{"id":7777,"name":"Trùng ID Trang Bị","kind":1,"position":3,"stack_max":1,"color_code":2,"t":0}`),
	}); err != nil {
		t.Fatalf("load equipt: %v", err)
	}
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{
		json.RawMessage(`{"id":9001,"name":"Thuốc Hồi","kind":5,"type":500,"stack_max":99}`),
		json.RawMessage(`{"id":9002,"name":"Quặng Đá","kind":6,"type":600,"stack_max":99}`),
		json.RawMessage(`{"id":7777,"name":"Trùng ID Vật Phẩm","kind":5,"type":500,"stack_max":99}`),
	}); err != nil {
		t.Fatalf("load item: %v", err)
	}
	return gd
}

func newFixture(t *testing.T) (*memCharStore, *memrepo.Items, *appitem.Service, *gamedata.Manager) {
	t.Helper()
	char := domainchar.NewCharacter(uuid.New(), "GiftTester", 1, 0)
	char.ID = 1
	char.Level = 10
	char.BagSlotNum = 1
	cs := &memCharStore{char: char}
	ir := memrepo.NewItems()
	gd := newTestGD(t)
	isvc := appitem.NewService(ir, zap.NewNop())
	isvc.SetGameDataManager(gd)
	isvc.SetCharacterRepository(cs)
	return cs, ir, isvc, gd
}

func TestFix116CampaignMultiRewardTable19And29(t *testing.T) {
	cs, ir, isvc, gd := newFixture(t)
	rewards := []RewardRow{
		{RewardType: "gold_bind", Amount: 250},
		{RewardType: "exp", Amount: 120},
		{RewardType: "item", Amount: 1, Payload: map[string]interface{}{"item_id": float64(5001), "template_table_id": float64(19), "count": float64(1)}},
		{RewardType: "item", Amount: 5, Payload: map[string]interface{}{"item_id": float64(9001), "template_table_id": float64(29), "count": float64(5)}},
		{RewardType: "item", Amount: 4, Payload: map[string]interface{}{"item_id": float64(9002), "template_table_id": float64(29), "count": float64(4)}},
	}
	repo := &fakeGiftRepo{
		preview: &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: rewards},
		redeem:  &CampaignRedeem{OK: true, Reason: ReasonOK, RedemptionID: 42, Rewards: rewards},
	}
	svc := NewService(repo, cs, isvc, gd, zap.NewNop())

	res, err := svc.Redeem(context.Background(), 1, "GMULTI123456")
	if err != nil {
		t.Fatalf("Redeem err: %v", err)
	}
	if cs.char.GoldBind != 250 || res.ExpGained != 120 {
		t.Fatalf("currencies wrong: goldBind=%d exp=%d", cs.char.GoldBind, res.ExpGained)
	}
	bag, _ := ir.FindByCharacterAndSlotType(context.Background(), 1, domainitem.SlotTypeBag)
	if len(bag) != 3 {
		t.Fatalf("bag count = %d, want 3", len(bag))
	}
	gotTypes := map[int]domainitem.ItemType{}
	for _, it := range bag {
		gotTypes[it.TemplateID] = it.ItemType
	}
	if gotTypes[5001] != domainitem.ItemTypeEquipment {
		t.Fatalf("5001 type = %d, want equipment", gotTypes[5001])
	}
	if gotTypes[9001] != domainitem.ItemTypeConsumable {
		t.Fatalf("9001 type = %d, want consumable", gotTypes[9001])
	}
	if gotTypes[9002] != domainitem.ItemTypeMaterial {
		t.Fatalf("9002 type = %d, want material", gotTypes[9002])
	}
}

func TestFix116RefusalsDoNotConsumeCode(t *testing.T) {
	t.Run("ambiguous id without template_table_id", func(t *testing.T) {
		cs, _, isvc, gd := newFixture(t)
		rewards := []RewardRow{{RewardType: "item", Amount: 1, Payload: map[string]interface{}{"item_id": float64(7777), "count": float64(1)}}}
		repo := &fakeGiftRepo{preview: &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: rewards}}
		svc := NewService(repo, cs, isvc, gd, zap.NewNop())
		if _, err := svc.Redeem(context.Background(), 1, "GAMBIG123456"); err == nil {
			t.Fatalf("expected ambiguous error")
		}
		if repo.redeemCalls != 0 {
			t.Fatalf("code must not be consumed")
		}
	})

	for _, badType := range []string{"honor", "reputation", "vigor"} {
		t.Run("unsupported_"+badType, func(t *testing.T) {
			cs, _, isvc, gd := newFixture(t)
			rewards := []RewardRow{{RewardType: badType, Amount: 10}}
			repo := &fakeGiftRepo{preview: &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: rewards}}
			svc := NewService(repo, cs, isvc, gd, zap.NewNop())
			if _, err := svc.Redeem(context.Background(), 1, "GUNSUP123456"); err == nil {
				t.Fatalf("expected refusal for %s", badType)
			}
			if repo.redeemCalls != 0 {
				t.Fatalf("code must not be consumed for %s", badType)
			}
		})
	}

	t.Run("bag full", func(t *testing.T) {
		cs, ir, isvc, gd := newFixture(t)
		ir.FillBag(1, 9002, 30)
		rewards := []RewardRow{{RewardType: "item", Amount: 1, Payload: map[string]interface{}{"item_id": float64(5001), "template_table_id": float64(19), "count": float64(1)}}}
		repo := &fakeGiftRepo{preview: &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: rewards}}
		svc := NewService(repo, cs, isvc, gd, zap.NewNop())
		_, err := svc.Redeem(context.Background(), 1, "GFULL1234567")
		var refusal *RefusalError
		if !errors.As(err, &refusal) || refusal.Reason != "bag_full" {
			t.Fatalf("err = %v, want bag_full refusal", err)
		}
		if repo.redeemCalls != 0 {
			t.Fatalf("code must not be consumed when bag is full")
		}
	})
}

func TestFix116MidGrantFailureRefundsAndRollsBack(t *testing.T) {
	cs, ir, isvc, gd := newFixture(t)
	cs.saveErr = errors.New("db write error")
	rewards := []RewardRow{
		{RewardType: "gold_bind", Amount: 500},
		{RewardType: "item", Amount: 1, Payload: map[string]interface{}{"item_id": float64(5001), "template_table_id": float64(19), "count": float64(1)}},
	}
	repo := &fakeGiftRepo{
		preview: &CampaignPreview{OK: true, Reason: ReasonOK, Rewards: rewards},
		redeem:  &CampaignRedeem{OK: true, Reason: ReasonOK, RedemptionID: 99, Rewards: rewards},
	}
	svc := NewService(repo, cs, isvc, gd, zap.NewNop())

	if _, err := svc.Redeem(context.Background(), 1, "GFAIL1234567"); err == nil {
		t.Fatalf("expected error on save failure")
	}
	if len(repo.refundedIDs) != 1 || repo.refundedIDs[0] != 99 {
		t.Fatalf("refundedIDs = %v, want [99]", repo.refundedIDs)
	}
	bag, _ := ir.FindByCharacterAndSlotType(context.Background(), 1, domainitem.SlotTypeBag)
	if len(bag) != 0 {
		t.Fatalf("bag count = %d after rollback, want 0", len(bag))
	}
	if cs.char.GoldBind != 0 {
		t.Fatalf("goldBind = %d, want 0", cs.char.GoldBind)
	}
}

func TestFix116ReasonMessagesDistinct(t *testing.T) {
	reasons := []string{ReasonNotFound, ReasonInactive, ReasonNotStarted, ReasonExpired, ReasonAlreadyRedeemed, ReasonPlayerLimitReached, ReasonExhausted}
	seen := map[string]string{}
	for _, r := range reasons {
		msg := ReasonMessage(r)
		if msg == "" {
			t.Fatalf("empty message for %s", r)
		}
		if prev, dup := seen[msg]; dup {
			t.Fatalf("duplicate message between %s and %s: %q", prev, r, msg)
		}
		seen[msg] = r
	}
}

func TestFix116GiftcodeConcurrentRedeemPostgres(t *testing.T) {
	dbURL := os.Getenv("FIX116_TEST_DB_URL")
	if dbURL == "" {
		t.Skip("FIX116_TEST_DB_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	key := fmt.Sprintf("fix116-race-%d", os.Getpid())
	code := strings.ToUpper(fmt.Sprintf("GRACE%07d", os.Getpid()%10000000))
	var campID int64
	if err := pool.QueryRow(ctx,
		"INSERT INTO public.giftcode_campaigns (campaign_key, name, status, max_total_uses, max_uses_per_player) VALUES ($1, $2, 1, 1, 1) RETURNING id",
		key, "Race Test").Scan(&campID); err != nil {
		t.Fatalf("insert campaign: %v", err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, "DELETE FROM public.giftcode_campaigns WHERE id = $1", campID)
	}()
	if _, err := pool.Exec(ctx,
		"INSERT INTO public.giftcode_rewards (campaign_id, sort_order, reward_type, amount, payload) VALUES ($1, 0, 'gold_bind', 100, '{}'::jsonb)",
		campID); err != nil {
		t.Fatalf("insert reward: %v", err)
	}
	if _, err := pool.Exec(ctx,
		"INSERT INTO public.giftcode_codes (campaign_id, code, status, max_uses) VALUES ($1, $2, 1, 1)",
		campID, code); err != nil {
		t.Fatalf("insert code: %v", err)
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	oks := make(chan bool, 2)
	reasons := make(chan string, 2)
	charIDs := []int64{1, 2}
	for _, cid := range charIDs {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			<-start
			var ok bool
			var reason string
			var redID, cID, codeID int64
			var raw []byte
			if err := pool.QueryRow(ctx,
				"SELECT ok, reason, redemption_id, campaign_id, code_id, rewards FROM public.redeem_giftcode($1, $2)",
				code, id).Scan(&ok, &reason, &redID, &cID, &codeID, &raw); err != nil {
				t.Errorf("redeem err for %d: %v", id, err)
				return
			}
			oks <- ok
			reasons <- reason
		}(cid)
	}
	close(start)
	wg.Wait()
	close(oks)
	close(reasons)

	okCount := 0
	for ok := range oks {
		if ok {
			okCount++
		}
	}
	if okCount != 1 {
		var rs []string
		for r := range reasons {
			rs = append(rs, r)
		}
		t.Fatalf("concurrent redeem succeeded %d times, want 1 (reasons=%v)", okCount, rs)
	}
}
