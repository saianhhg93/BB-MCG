// Regression tests for FIX_23 post-audit concurrency and daily gift guard.
package activity

import (
	"context"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type syncActItemRepo struct {
	mu    sync.Mutex
	inner *fakeSendCombineItemRepo
}

func newSyncActItemRepo() *syncActItemRepo {
	return &syncActItemRepo{inner: newFakeSendCombineItemRepo()}
}

func (r *syncActItemRepo) FindByID(ctx context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.FindByID(ctx, id)
}

func (r *syncActItemRepo) FindByCharacterID(ctx context.Context, charID int64) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.FindByCharacterID(ctx, charID)
}

func (r *syncActItemRepo) FindByCharacterAndSlotType(ctx context.Context, charID int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.FindByCharacterAndSlotType(ctx, charID, slotType)
}

func (r *syncActItemRepo) FindBySlot(ctx context.Context, charID int64, slotType domainitem.SlotType, slotIndex int) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.FindBySlot(ctx, charID, slotType, slotIndex)
}

func (r *syncActItemRepo) FindEquipped(ctx context.Context, charID int64) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.FindEquipped(ctx, charID)
}

func (r *syncActItemRepo) Create(ctx context.Context, item *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.Create(ctx, item)
}

func (r *syncActItemRepo) Update(ctx context.Context, item *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.Update(ctx, item)
}

func (r *syncActItemRepo) Delete(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.Delete(ctx, id)
}

func (r *syncActItemRepo) DeleteByCharacterID(ctx context.Context, charID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.DeleteByCharacterID(ctx, charID)
}

func (r *syncActItemRepo) MoveItem(ctx context.Context, id int64, slotType domainitem.SlotType, slotIndex int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.MoveItem(ctx, id, slotType, slotIndex)
}

func (r *syncActItemRepo) UpdateStack(ctx context.Context, id int64, stackCount int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.UpdateStack(ctx, id, stackCount)
}

func (r *syncActItemRepo) FindFirstEmptySlot(ctx context.Context, charID int64, slotType domainitem.SlotType, maxSlots int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.FindFirstEmptySlot(ctx, charID, slotType, maxSlots)
}

func (r *syncActItemRepo) CountBySlotType(ctx context.Context, charID int64, slotType domainitem.SlotType) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.inner.CountBySlotType(ctx, charID, slotType)
}

func (r *syncActItemRepo) totalStackCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := 0
	for _, it := range r.inner.items {
		total += it.StackCount
	}
	return total
}

func TestTakeSPGift_DailyOneClaimGuard(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "spuser", 1, 0)
	char.ID = 10
	itemRepo := newSyncActItemRepo()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())

	h := NewHandler(itemSvc, zap.NewNop())
	h.SetCharacterRepository(&fakeSendCombineCharacterRepo{character: char})
	h.SetStatFeatureRepository(newActFix21FeatureRepo())

	tr := &actFix21Transport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Connection: conn, Context: context.Background(), CharacterID: "10"}

	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = h.TakeSPGift(ctx, nil)
		}()
	}
	wg.Wait()

	if got := itemRepo.totalStackCount(); got != 1 {
		t.Fatalf("expected exactly 1 SP gift granted per day, got %d", got)
	}
}

func TestTakeNewGift_ConcurrentSameStepGuard(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "newgiftuser", 1, 0)
	char.ID = 11
	itemRepo := newSyncActItemRepo()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())

	h := NewHandler(itemSvc, zap.NewNop())
	h.SetCharacterRepository(&fakeSendCombineCharacterRepo{character: char})
	fRepo := newActFix21FeatureRepo()
	h.SetStatFeatureRepository(fRepo)

	state := h.getRewardState(context.Background(), 11)
	state.mu.Lock()
	state.StartTime = gametime.Now().Add(-120 * time.Second)
	state.IsClaimedDate = gametime.DayKey(gametime.Now())
	state.mu.Unlock()

	tr := &actFix21Transport{}
	conn := rtmp.NewConnection(2, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Connection: conn, Context: context.Background(), CharacterID: "11"}

	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = h.TakeNewGift(ctx, nil)
		}()
	}
	wg.Wait()

	state.mu.Lock()
	stepAfter := state.StepIndex
	state.mu.Unlock()
	if stepAfter != 1 {
		t.Fatalf("expected concurrent TakeNewGift on step 0 to advance only once to step 1, got %d", stepAfter)
	}
	if got := itemRepo.totalStackCount(); got != onlineRewardSteps[0].Quantity {
		t.Fatalf("expected exact step-0 reward stack count %d, got %d", onlineRewardSteps[0].Quantity, got)
	}
}
