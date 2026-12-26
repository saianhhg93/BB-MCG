// FIX_64 N10 tests: ContribMaterial rolls back consumed items and warehouse slots on downstream failures.
package guild

import (
	"context"
	"errors"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appguild "mcgame-server/internal/application/guild"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainguild "mcgame-server/internal/domain/guild"
	domainitem "mcgame-server/internal/domain/item"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
)

type n10GuildRepo struct {
	*fix64MultiRepo
	upsertErr  error
	contribErr error
}

func (r *n10GuildRepo) UpsertWarehouseMaterial(_ context.Context, guildID int64, templateID int, count int) (*domainguild.GuildWarehouseSlot, error) {
	if r.upsertErr != nil {
		return nil, r.upsertErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.warehouse[guildID] {
		if s.TemplateID == templateID {
			s.StackCount += count
			cp := *s
			return &cp, nil
		}
	}
	slot := &domainguild.GuildWarehouseSlot{
		ID:         int64(len(r.warehouse[guildID]) + 1),
		GuildID:    guildID,
		SlotIndex:  len(r.warehouse[guildID]),
		TemplateID: templateID,
		StackCount: count,
	}
	r.warehouse[guildID] = append(r.warehouse[guildID], slot)
	cp := *slot
	return &cp, nil
}

func (r *n10GuildRepo) DeleteWarehouseSlot(_ context.Context, guildID int64, slotID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	kept := r.warehouse[guildID][:0]
	for _, s := range r.warehouse[guildID] {
		if s.ID != slotID {
			kept = append(kept, s)
		}
	}
	r.warehouse[guildID] = kept
	return nil
}

func (r *n10GuildRepo) UpdateWarehouseSlot(_ context.Context, guildID int64, slotID int64, slotIndex int, stackCount int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.warehouse[guildID] {
		if s.ID == slotID {
			s.SlotIndex = slotIndex
			s.StackCount = stackCount
			return nil
		}
	}
	return nil
}

func (r *n10GuildRepo) AddMemberContribution(_ context.Context, guildID int64, charID int64, normalDelta, donateDelta, totalDelta int64) error {
	if r.contribErr != nil {
		return r.contribErr
	}
	return r.fix64MultiRepo.AddMemberContribution(context.Background(), guildID, charID, normalDelta, donateDelta, totalDelta)
}

func newN10TestHarness(t *testing.T, stackCount int, upsertErr, contribErr error) (*Handler, *n10GuildRepo, *memrepo.Items, *fix64Transport, *infrartmp.RPCContext) {
	t.Helper()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":2039,"name":"Nguyên Liệu Đặc Biệt","kind":6,"color":2,"stack_max":9999}`,
		},
	})
	baseRepo := newFix64MultiRepo()
	baseRepo.guilds[1] = &domainguild.Guild{ID: 1, Name: "Test", LeaderID: 1, Level: 1, Buildings: map[int]int{}}
	baseRepo.members[1] = []*domainguild.GuildMember{{GuildID: 1, CharacterID: 1, Rank: domainguild.RankLeader}}
	repo := &n10GuildRepo{fix64MultiRepo: baseRepo, upsertErr: upsertErr, contribErr: contribErr}

	gid := int64(1)
	ch := &domainchar.Character{ID: 1, Name: "TieuBao", GuildID: &gid, Level: 50}
	chars := memrepo.NewCharacters(ch)
	charSvc := appchar.NewService(chars, zap.NewNop())

	items := memrepo.NewItems(&domainitem.Item{
		ID:          10,
		CharacterID: 1,
		TemplateID:  2039,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   3,
		StackCount:  stackCount,
		IsBound:     true,
		ColorCode:   2,
	})
	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetGameDataManager(gd)

	gSvc := appguild.NewService(repo, charSvc, zap.NewNop())
	gSvc.SetGameDataManager(gd)
	h := NewHandler(zaptest.NewLogger(t))
	h.SetGuildService(gSvc)
	h.SetCharacterService(charSvc)
	h.SetItemService(itemSvc)

	tr := &fix64Transport{}
	ctx := makeCtx(1, tr, h)
	return h, repo, items, tr, ctx
}

func TestFIX64N10_ContribMaterialWarehouseErrorRestoresPartialStack(t *testing.T) {
	h, repo, items, tr, ctx := newN10TestHarness(t, 10, errors.New("ambiguous column"), nil)
	_, err := h.ContribMaterial(ctx, []interface{}{map[string]interface{}{"slotId": float64(10), "num": float64(4)}})
	if err == nil {
		t.Fatal("expected error when warehouse upsert fails")
	}
	it, findErr := items.FindByID(context.Background(), 10)
	if findErr != nil || it == nil || it.StackCount != 10 {
		t.Fatalf("item stack = %+v err=%v, want restored StackCount=10", it, findErr)
	}
	if len(repo.warehouse[1]) != 0 {
		t.Fatalf("warehouse must remain empty, got %+v", repo.warehouse[1])
	}
	if _, ok := tr.last("onDelCharactorSlot"); ok {
		t.Fatalf("must not emit onDelCharactorSlot on failure")
	}
	if _, ok := tr.last("onAddCharactorSlot"); ok {
		t.Fatalf("must not emit onAddCharactorSlot on failure")
	}
}

func TestFIX64N10_ContribMaterialWarehouseErrorRestoresDeletedStack(t *testing.T) {
	h, repo, items, _, ctx := newN10TestHarness(t, 4, errors.New("ambiguous column"), nil)
	_, err := h.ContribMaterial(ctx, []interface{}{map[string]interface{}{"slotId": float64(10), "num": float64(4)}})
	if err == nil {
		t.Fatal("expected error when warehouse upsert fails")
	}
	bag, listErr := items.FindByCharacterAndSlotType(context.Background(), 1, domainitem.SlotTypeBag)
	if listErr != nil || len(bag) != 1 {
		t.Fatalf("expected 1 restored item in bag, got %+v err=%v", bag, listErr)
	}
	if bag[0].TemplateID != 2039 || bag[0].StackCount != 4 || bag[0].SlotIndex != 3 || !bag[0].IsBound || bag[0].ColorCode != 2 {
		t.Fatalf("restored item mismatch: %+v", bag[0])
	}
	if len(repo.warehouse[1]) != 0 {
		t.Fatalf("warehouse must remain empty, got %+v", repo.warehouse[1])
	}
}

func TestFIX64N10_ContribMaterialContribErrorRollsBackBoth(t *testing.T) {
	h, repo, items, _, ctx := newN10TestHarness(t, 4, nil, errors.New("contrib failed"))
	_, err := h.ContribMaterial(ctx, []interface{}{map[string]interface{}{"slotId": float64(10), "num": float64(4)}})
	if err == nil {
		t.Fatal("expected error when contribution update fails")
	}
	bag, listErr := items.FindByCharacterAndSlotType(context.Background(), 1, domainitem.SlotTypeBag)
	if listErr != nil || len(bag) != 1 || bag[0].StackCount != 4 {
		t.Fatalf("expected restored bag item count=4, got %+v err=%v", bag, listErr)
	}
	if len(repo.warehouse[1]) != 0 {
		t.Fatalf("expected warehouse slot rolled back, got %+v", repo.warehouse[1])
	}
}

func TestFIX64N10_ContribMaterialSuccess(t *testing.T) {
	h, repo, items, tr, ctx := newN10TestHarness(t, 10, nil, nil)
	res, err := h.ContribMaterial(ctx, []interface{}{map[string]interface{}{"slotId": float64(10), "num": float64(4)}})
	if err != nil || res != 1 {
		t.Fatalf("ContribMaterial got res=%v err=%v", res, err)
	}
	it, _ := items.FindByID(context.Background(), 10)
	if it == nil || it.StackCount != 6 {
		t.Fatalf("remaining item = %+v, want 6", it)
	}
	if len(repo.warehouse[1]) != 1 || repo.warehouse[1][0].StackCount != 4 {
		t.Fatalf("warehouse = %+v, want 1 slot with 4", repo.warehouse[1])
	}
	if _, ok := tr.last("onUPP"); !ok {
		t.Fatalf("expected onUPP callback")
	}
	if _, ok := tr.last("onUpdatePerNumProp"); !ok {
		t.Fatalf("expected onUpdatePerNumProp callback")
	}
	if _, ok := tr.last("onAddCharactorSlot"); !ok {
		t.Fatalf("expected onAddCharactorSlot callback")
	}
}
