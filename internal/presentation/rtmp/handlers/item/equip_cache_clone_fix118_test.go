// FIX_118 Review Round 1 R1 tests: item operations through PlayerCache and CachedItemRepository.
package item

import (
	"context"
	"encoding/json"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix118NoopQuests struct{ domainquest.Repository }

func (fix118NoopQuests) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}

type fix118CloneEnv struct {
	h        *Handler
	ctx      *rtmp.RPCContext
	out      *fix44Transport
	pc       *cache.PlayerCache
	itemRepo *cache.CachedItemRepository
	petSvc   *apppet.Service
	petRepo  *memrepo.Pets
}

func newFIX118CloneEnv(t *testing.T, protocol string, items ...*domainitem.Item) *fix118CloneEnv {
	t.Helper()
	char := &domainchar.Character{ID: 1, Name: "P", Level: 100, BagSlots: 60, BankSlots: 30}
	mem := memrepo.NewItems(items...)
	petRepo := memrepo.NewPets(&domainpet.Pet{ID: 55, CharacterID: 1, Name: "Pet", Level: 50, IsFollowing: true})
	pc := cache.NewPlayerCache(memrepo.NewCharacters(char), mem, memrepo.NewSkills(1), petRepo, fix118NoopQuests{}, nil, zap.NewNop())
	if _, err := pc.LoadPlayer(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	cachedItems := cache.NewCachedItemRepository(pc, mem)
	h, ctx := buildItemTestHandlerWithRepo(t, char, cachedItems)
	_ = h.gameData.GetCache().LoadTable("TBL_EQUIPT_TEMPLATE", []json.RawMessage{
		json.RawMessage(`{"id":2001,"position":1}`),
		json.RawMessage(`{"id":2008,"position":8}`),
		json.RawMessage(`{"id":2015,"position":15,"kind":10}`),
		json.RawMessage(`{"id":9001,"name":"PetArmor","kind":9,"position":50,"req_level":1,"endure_max":100}`),
	})
	_ = h.gameData.GetCache().LoadTable("TBL_ITEM_TEMPLATE", []json.RawMessage{
		json.RawMessage(`{"id":1001,"name":"Mat","kind":6,"type":501,"stack_max":99}`),
	})
	petSvc := apppet.NewService(petRepo, zap.NewNop())
	petSvc.SetItemRepository(cachedItems)
	petSvc.SetGameDataManager(h.gameData)
	h.SetPetService(petSvc)
	out := &fix44Transport{kind: protocol}
	ctx.Connection.SetTransport(out)
	h.sendCallbackFn = nil
	return &fix118CloneEnv{h: h, ctx: ctx, out: out, pc: pc, itemRepo: cachedItems, petSvc: petSvc, petRepo: petRepo}
}

func fix118Gear(id int64, tplID int, st domainitem.SlotType, idx int) *domainitem.Item {
	return &domainitem.Item{
		ID:          id,
		CharacterID: 1,
		TemplateID:  tplID,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    st,
		SlotIndex:   idx,
		StackCount:  1,
	}
}

func TestFIX118_EquipViaUseThroughCache(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, p string) {
		g := fix118Gear(700, 2001, domainitem.SlotTypeBag, 4)
		from := g.CalculateSID()
		env := newFIX118CloneEnv(t, p, g, fix118Gear(701, 2001, domainitem.SlotTypeEquipped, 0))
		if _, err := env.h.UseItem(env.ctx, []interface{}{float64(1), float64(-1), float64(700)}); err != nil {
			t.Fatal(err)
		}
		want := fix118Gear(700, 2001, domainitem.SlotTypeEquipped, 0).CalculateSID()
		m := env.out.all("onMoveItem")
		if len(m) < 2 || m[0][0] != float64(from) || m[0][1] != float64(want) {
			t.Fatalf("gear move wrong: got %v want first %d->%d", m, from, want)
		}
		if m[1][0] != float64(want) {
			t.Fatalf("displaced gear source wrong: got %v want %d", m[1][0], want)
		}
		gotNew, _ := env.itemRepo.FindByID(context.Background(), 700)
		gotOld, _ := env.itemRepo.FindByID(context.Background(), 701)
		if gotNew == nil || gotNew.SlotType != domainitem.SlotTypeEquipped || gotNew.SlotIndex != 0 {
			t.Fatalf("new gear cached slot wrong: %+v", gotNew)
		}
		if gotOld == nil || gotOld.SlotType != domainitem.SlotTypeBag {
			t.Fatalf("old gear cached slot wrong: %+v", gotOld)
		}
	})
}

func TestFIX118_MoveToTempBagThroughCache(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, p string) {
		it := &domainitem.Item{
			ID:          800,
			CharacterID: 1,
			TemplateID:  1001,
			ItemType:    domainitem.ItemTypeMaterial,
			SlotType:    domainitem.SlotTypeBag,
			SlotIndex:   4,
			StackCount:  1,
		}
		env := newFIX118CloneEnv(t, p, it)
		dst := *it
		dst.SlotType, dst.SlotIndex = domainitem.SlotTypeTempBag, 3
		env.h.itemService.SetGameDataManager(nil)
		if _, err := env.h.MoveItem(env.ctx, []interface{}{float64(it.CalculateSID()), float64(dst.CalculateSID())}); err != nil {
			t.Fatal(err)
		}
		calls := append(env.out.all("onMoveToTBag"), env.out.all("onMoveMXToTBag")...)
		if len(calls) == 0 {
			t.Fatal("expected temp bag move callback")
		}
		for _, c := range calls {
			d := c[2].(map[string]interface{})
			if d["sid"] != float64(dst.CalculateSID()) && d["sid"] != dst.CalculateSID() {
				t.Fatalf("temp bag DTO has old sid: got %v want %d", d["sid"], dst.CalculateSID())
			}
		}
	})
}

func TestFIX118_RingSlot2AndArtifactAndEquipOffThroughCache(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, p string) {
		ring1 := fix118Gear(710, 2008, domainitem.SlotTypeEquipped, 7)
		ring2 := fix118Gear(711, 2008, domainitem.SlotTypeBag, 2)
		mw := fix118Gear(720, 2015, domainitem.SlotTypeBag, 5)
		env := newFIX118CloneEnv(t, p, ring1, ring2, mw)

		if _, err := env.h.UseItem(env.ctx, []interface{}{float64(1), float64(-1), float64(ring2.ID)}); err != nil {
			t.Fatal(err)
		}
		moves := env.out.all("onMoveItem")
		wantRing2SID := float64(fix118Gear(711, 2008, domainitem.SlotTypeEquipped, 8).CalculateSID())
		if len(moves) != 1 || moves[0][1] != wantRing2SID {
			t.Fatalf("ring2 move=%v, want single move to %v", moves, wantRing2SID)
		}
		gotR1, _ := env.itemRepo.FindByID(context.Background(), ring1.ID)
		gotR2, _ := env.itemRepo.FindByID(context.Background(), ring2.ID)
		if gotR1.SlotType != domainitem.SlotTypeEquipped || gotR1.SlotIndex != 7 {
			t.Fatalf("ring1 disturbed: %+v", gotR1)
		}
		if gotR2.SlotType != domainitem.SlotTypeEquipped || gotR2.SlotIndex != 8 {
			t.Fatalf("ring2 slot=%+v, want equipped index 8", gotR2)
		}

		env.out.calls = nil
		if _, err := env.h.UseItem(env.ctx, []interface{}{float64(1), float64(-1), float64(mw.ID)}); err != nil {
			t.Fatal(err)
		}
		moves = env.out.all("onMoveItem")
		wantMWSID := float64(fix118Gear(720, 2015, domainitem.SlotTypeEquipped, 14).CalculateSID())
		if len(moves) != 1 || moves[0][1] != wantMWSID {
			t.Fatalf("artifact move=%v, want single move to %v", moves, wantMWSID)
		}
		gotMW, _ := env.itemRepo.FindByID(context.Background(), mw.ID)
		if gotMW.SlotType != domainitem.SlotTypeEquipped || gotMW.SlotIndex != 14 {
			t.Fatalf("artifact slot=%+v, want equipped index 14", gotMW)
		}

		env.out.calls = nil
		if _, err := env.h.EquipOff(env.ctx, []interface{}{float64(ring1.ID)}); err != nil {
			t.Fatal(err)
		}
		gotR1Off, _ := env.itemRepo.FindByID(context.Background(), ring1.ID)
		if gotR1Off.SlotType != domainitem.SlotTypeBag {
			t.Fatalf("ring1 not unequipped to bag: %+v", gotR1Off)
		}
		moves = env.out.all("onMoveItem")
		if len(moves) != 1 || moves[0][0] != float64(ring1.CalculateSID()) || moves[0][1] != float64(gotR1Off.CalculateSID()) {
			t.Fatalf("EquipOff auto callback=%v want %d->%d", moves, ring1.CalculateSID(), gotR1Off.CalculateSID())
		}

		env.out.calls = nil
		explicitBagSID := 2101 + 10
		if _, err := env.h.EquipOff(env.ctx, []interface{}{float64(mw.ID), float64(explicitBagSID)}); err != nil {
			t.Fatal(err)
		}
		gotMWOff, _ := env.itemRepo.FindByID(context.Background(), mw.ID)
		if gotMWOff.SlotType != domainitem.SlotTypeBag || gotMWOff.SlotIndex != 10 {
			t.Fatalf("EquipOff explicit slot=%+v want bag 10", gotMWOff)
		}
		moves = env.out.all("onMoveItem")
		if len(moves) != 1 || moves[0][1] != float64(explicitBagSID) {
			t.Fatalf("EquipOff explicit callback=%v want target %d", moves, explicitBagSID)
		}
	})
}

func TestFIX118_EquipOnAutoSlotDisplacedSourceSIDThroughCache(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, p string) {
		gNew := fix118Gear(730, 2001, domainitem.SlotTypeBag, 3)
		gOld := fix118Gear(731, 2001, domainitem.SlotTypeEquipped, 0)
		env := newFIX118CloneEnv(t, p, gNew, gOld)
		if _, err := env.h.EquipOn(env.ctx, []interface{}{float64(gNew.ID), float64(-1)}); err != nil {
			t.Fatal(err)
		}
		moves := env.out.all("onMoveItem")
		wantEquipSID := float64(fix118Gear(730, 2001, domainitem.SlotTypeEquipped, 0).CalculateSID())
		if len(moves) < 2 || moves[0][1] != wantEquipSID || moves[1][0] != wantEquipSID {
			t.Fatalf("EquipOn auto-slot callbacks wrong: %v want slot %v", moves, wantEquipSID)
		}
	})
}

func TestFIX118_SortBagAndBankThroughCache(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, p string) {
		m1 := &domainitem.Item{ID: 810, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 5, StackCount: 3}
		m2 := &domainitem.Item{ID: 811, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 9, StackCount: 4}
		b1 := &domainitem.Item{ID: 812, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBank, SlotIndex: 7, StackCount: 2}
		env := newFIX118CloneEnv(t, p, m1, m2, b1)

		if _, err := env.h.BagSort(env.ctx, nil); err != nil {
			t.Fatal(err)
		}
		gotM1, _ := env.itemRepo.FindByID(context.Background(), 810)
		if gotM1 == nil || gotM1.SlotType != domainitem.SlotTypeBag || gotM1.SlotIndex != 0 || gotM1.StackCount != 7 {
			t.Fatalf("BagSort cached item wrong: %+v", gotM1)
		}
		bagAfter, _ := env.itemRepo.FindByCharacterAndSlotType(context.Background(), 1, domainitem.SlotTypeBag)
		for _, bi := range bagAfter {
			if bi.ID == 811 {
				t.Fatal("expected merged stack item 811 removed from cached bag after BagSort")
			}
		}
		if err := env.pc.SavePlayer(context.Background(), 1); err != nil {
			t.Fatalf("SavePlayer after BagSort err: %v", err)
		}
		if _, err := env.itemRepo.FindByID(context.Background(), 811); err == nil {
			t.Fatal("expected merged stack item 811 deleted from DB after SavePlayer")
		}
		sortCalls := env.out.all("onItemSort")
		if len(sortCalls) != 1 {
			t.Fatalf("expected 1 onItemSort call, got %v", sortCalls)
		}

		env.out.calls = nil
		if _, err := env.h.BagToBank(env.ctx, []interface{}{float64(gotM1.CalculateSID()), float64(domainitem.SlotTypeBank)}); err != nil {
			t.Fatal(err)
		}
		gotBanked, _ := env.itemRepo.FindByID(context.Background(), 810)
		if gotBanked == nil || gotBanked.SlotType != domainitem.SlotTypeBank {
			t.Fatalf("BagToBank deposit failed: %+v", gotBanked)
		}
		addCalls := env.out.all("onAddCharactorSlot")
		if len(addCalls) != 1 {
			t.Fatalf("expected 1 onAddCharactorSlot on deposit, got %v", addCalls)
		}
		dto := addCalls[0][0].(map[string]interface{})
		if dto["sid"] != float64(gotBanked.CalculateSID()) && dto["sid"] != gotBanked.CalculateSID() {
			t.Fatalf("BagToBank DTO sid=%v want %d", dto["sid"], gotBanked.CalculateSID())
		}

		if _, err := env.h.BankSort(env.ctx, nil); err != nil {
			t.Fatal(err)
		}
		gotBankSorted, _ := env.itemRepo.FindByID(context.Background(), 810)
		if gotBankSorted == nil || gotBankSorted.SlotType != domainitem.SlotTypeBank || gotBankSorted.SlotIndex != 0 || gotBankSorted.StackCount != 9 {
			t.Fatalf("BankSort cached item wrong: %+v", gotBankSorted)
		}

		env.out.calls = nil
		if _, err := env.h.BagToBank(env.ctx, []interface{}{float64(gotBankSorted.CalculateSID()), float64(domainitem.SlotTypeBag)}); err != nil {
			t.Fatal(err)
		}
		gotWithdrawn, _ := env.itemRepo.FindByID(context.Background(), 810)
		if gotWithdrawn == nil || gotWithdrawn.SlotType != domainitem.SlotTypeBag {
			t.Fatalf("BagToBank withdraw failed: %+v", gotWithdrawn)
		}
	})
}

func TestFIX118_PetGearEquipAndUnequipThroughCache(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, p string) {
		dur := 100
		pg1 := &domainitem.Item{ID: 9100, CharacterID: 1, TemplateID: 9001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 1, Durability: &dur, MaxDurability: &dur}
		pg2 := &domainitem.Item{ID: 9101, CharacterID: 1, TemplateID: 9001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 1, Durability: &dur, MaxDurability: &dur}
		env := newFIX118CloneEnv(t, p, pg1, pg2)

		if _, err := env.h.UseItem(env.ctx, []interface{}{float64(recoverTargetPet), float64(55), float64(pg1.ID)}); err != nil {
			t.Fatal(err)
		}
		got1, _ := env.itemRepo.FindByID(context.Background(), pg1.ID)
		if got1 == nil || got1.SlotType != domainitem.SlotTypePetEquipped {
			t.Fatalf("pet gear 1 not equipped: %+v", got1)
		}
		moves := env.out.all("onMoveItem")
		if len(moves) != 1 || moves[0][0] != float64(pg1.CalculateSID()) || moves[0][1] != float64(got1.CalculateSID()) {
			t.Fatalf("pet equip1 callback=%v want %d->%d", moves, pg1.CalculateSID(), got1.CalculateSID())
		}

		env.out.calls = nil
		if _, err := env.h.UseItem(env.ctx, []interface{}{float64(recoverTargetPet), float64(55), float64(pg2.ID)}); err != nil {
			t.Fatal(err)
		}
		got1After, _ := env.itemRepo.FindByID(context.Background(), pg1.ID)
		got2After, _ := env.itemRepo.FindByID(context.Background(), pg2.ID)
		if got2After == nil || got2After.SlotType != domainitem.SlotTypePetEquipped {
			t.Fatalf("pet gear 2 not equipped: %+v", got2After)
		}
		if got1After == nil || got1After.SlotType != domainitem.SlotTypeBag || got1After.SlotIndex != 2 {
			t.Fatalf("displaced pet gear 1 cached slot wrong: %+v", got1After)
		}
		moves = env.out.all("onMoveItem")
		if len(moves) != 2 || moves[0][1] != float64(got2After.CalculateSID()) || moves[1][1] != float64(got1After.CalculateSID()) {
			t.Fatalf("pet equip2 swap callbacks=%v", moves)
		}

		unequipRes, err := env.petSvc.UnequipPetItem(context.Background(), 1, 55, pg2.ID)
		if err != nil {
			t.Fatalf("UnequipPetItem err: %v", err)
		}
		got2Off, _ := env.itemRepo.FindByID(context.Background(), pg2.ID)
		if got2Off == nil || got2Off.SlotType != domainitem.SlotTypeBag {
			t.Fatalf("pet gear 2 not unequipped to bag: %+v", got2Off)
		}
		if unequipRes.Move.FromSID != got2After.CalculateSID() || unequipRes.Move.ToSID != got2Off.CalculateSID() {
			t.Fatalf("UnequipPetItem move=%+v want %d->%d", unequipRes.Move, got2After.CalculateSID(), got2Off.CalculateSID())
		}
	})
}
