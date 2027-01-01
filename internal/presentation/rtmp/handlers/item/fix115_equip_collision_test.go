// FIX_115 Part E regression tests: equipment sharing template IDs with consumables/quest items must never enter consumable branches.
package item

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix115LoopQuestRepo struct {
	progress map[int]*domainquest.QuestProgress
}

func (r *fix115LoopQuestRepo) Save(_ context.Context, p *domainquest.QuestProgress) error {
	r.progress[p.QuestID] = p
	return nil
}
func (r *fix115LoopQuestRepo) FindByID(context.Context, int64) (*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *fix115LoopQuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, qid int) (*domainquest.QuestProgress, error) {
	return r.progress[qid], nil
}
func (r *fix115LoopQuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	out := make([]*domainquest.QuestProgress, 0, len(r.progress))
	for _, qp := range r.progress {
		out = append(out, qp)
	}
	return out, nil
}
func (r *fix115LoopQuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *fix115LoopQuestRepo) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return r.FindActiveByCharacter(context.Background(), 0)
}
func (r *fix115LoopQuestRepo) Update(_ context.Context, p *domainquest.QuestProgress) error {
	r.progress[p.QuestID] = p
	return nil
}
func (r *fix115LoopQuestRepo) Delete(context.Context, int64) error { return nil }
func (r *fix115LoopQuestRepo) RecordHistory(context.Context, *domainquest.QuestHistory) error {
	return nil
}
func (r *fix115LoopQuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return nil, nil
}

type fix115LoopStateRepo struct {
	state *domainquest.LoopState
}

func (r *fix115LoopStateRepo) GetAll(context.Context, int64) ([]*domainquest.LoopState, error) {
	if r.state == nil {
		return nil, nil
	}
	return []*domainquest.LoopState{r.state}, nil
}
func (r *fix115LoopStateRepo) Upsert(_ context.Context, s *domainquest.LoopState) (*domainquest.LoopState, error) {
	r.state = s
	return s, nil
}
func (r *fix115LoopStateRepo) Deactivate(context.Context, int64, int) (bool, error) {
	if r.state == nil {
		return false, nil
	}
	r.state.Active = false
	return true, nil
}

type fix115PetRepo struct {
	pets map[int64]*domainpet.Pet
}

func (r *fix115PetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	r.pets[p.ID] = p
	return nil
}
func (r *fix115PetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	return r.pets[id], nil
}
func (r *fix115PetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	out := make([]*domainpet.Pet, 0, len(r.pets))
	for _, p := range r.pets {
		out = append(out, p)
	}
	return out, nil
}
func (r *fix115PetRepo) FindFollowingPet(context.Context, int64) (*domainpet.Pet, error) {
	for _, p := range r.pets {
		if p.IsFollowing {
			return p, nil
		}
	}
	return nil, nil
}
func (r *fix115PetRepo) Delete(_ context.Context, id int64) error {
	delete(r.pets, id)
	return nil
}
func (r *fix115PetRepo) Count(context.Context, int64) (int, error) { return len(r.pets), nil }
func (r *fix115PetRepo) UpdateFollowState(_ context.Context, petID int64, isFollowing bool) error {
	if p, ok := r.pets[petID]; ok {
		p.IsFollowing = isFollowing
	}
	return nil
}
func (r *fix115PetRepo) ClearFollowing(context.Context, int64) error {
	for _, p := range r.pets {
		p.IsFollowing = false
	}
	return nil
}

func newFix115CollisionBench(t *testing.T, charLevel int) (*Handler, *memrepo.Items, *fakeTunnelScrollRunner, *fix44Transport, *rtmp.RPCContext, *domainchar.Character) {
	t.Helper()
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)

	rawItems := []models.ItemTemplateTemplate{
		{ID: 128, Name: "Sách Dịch Chuyển Mật Đạo", Type: 500, UseType: 1, StackMax: 99},
		{ID: 2137, Name: "Sách Dịch Chuyển Mật Đạo 4 Giờ", Type: 500, UseType: 1, StackMax: 99},
		{ID: 2263, Name: "Lệnh Truy Bắt", Type: 508, UseType: 1, StackMax: 99},
	}
	ib, _ := json.Marshal(rawItems)
	var iRows []json.RawMessage
	_ = json.Unmarshal(ib, &iRows)
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, iRows); err != nil {
		t.Fatalf("load items: %v", err)
	}

	rawEquips := []models.EquiptTemplateTemplate{
		{ID: 128, Name: "Si Tâm Thạch", Position: 7, ReqLevel: 50, EndureMax: 100},
		{ID: 2137, Name: "Đạt Nhân Giới Chỉ", Position: 7, ReqLevel: 50, EndureMax: 100},
		{ID: 2263, Name: "Thiên Hỏa Lăng", Position: 3, ReqLevel: 50, EndureMax: 100},
		{ID: 9001, Name: "Giáp Pet", Kind: 9, Position: 50, ReqLevel: 1, EndureMax: 100},
	}
	eb, _ := json.Marshal(rawEquips)
	var eRows []json.RawMessage
	_ = json.Unmarshal(eb, &eRows)
	if err := gd.GetCache().LoadTable(models.TableEquiptTemplate, eRows); err != nil {
		t.Fatalf("load equips: %v", err)
	}

	char := domainchar.NewCharacter(uuid.New(), "RingHero", 1, 0)
	char.ID = 77
	char.Level = charLevel
	char.BagSlots = 60
	char.MapID = 3
	charRepo := memrepo.NewCharacters(char)

	itemRepo := memrepo.NewItems()
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)
	charSvc := appchar.NewService(charRepo, logger)

	h := NewHandler(itemSvc, nil, charSvc, nil, gd, logger)
	runner := &fakeTunnelScrollRunner{}
	h.SetTunnelScrollRunner(runner)

	qRepo := &fix115LoopQuestRepo{progress: map[int]*domainquest.QuestProgress{
		4671: domainquest.NewQuestProgress(77, 4671, []domainquest.Objective{
			{Type: domainquest.ObjectiveKillMonster, Target: 775, Required: 1, Current: 0},
		}),
	}}
	lRepo := &fix115LoopStateRepo{state: &domainquest.LoopState{CharacterID: 77, LoopID: 4, Active: true, ActiveQuestID: 4671}}
	qSvc := appquest.NewService(qRepo, logger)
	qSvc.SetLoopRepository(lRepo)
	h.SetQuestService(qSvc)

	tr := &fix44Transport{kind: "flash"}
	conn := rtmp.NewConnection(1, nil, nil, logger)
	conn.SetTransport(tr)
	conn.SetCharacter(strconv.FormatInt(char.ID, 10))
	conn.SetSceneInfo(3, char.ID)
	h.sendCallbackFn = nil

	ctx := &rtmp.RPCContext{Context: context.Background(), Connection: conn, CharacterID: strconv.FormatInt(char.ID, 10), ConnID: 1}
	return h, itemRepo, runner, tr, ctx, char
}

func TestFix115_EquipmentWithCollidingIDsEquipsNormally(t *testing.T) {
	for _, tid := range []int{2137, 128, 2263} {
		h, itemRepo, runner, tr, ctx, _ := newFix115CollisionBench(t, 60)
		dur := 100
		eq := &domainitem.Item{
			ID:            int64(1000 + tid),
			CharacterID:   77,
			TemplateID:    tid,
			ItemType:      domainitem.ItemTypeEquipment,
			SlotType:      domainitem.SlotTypeBag,
			SlotIndex:     0,
			StackCount:    1,
			Durability:    &dur,
			MaxDurability: &dur,
		}
		itemRepo.Put(eq)

		res, err := h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(eq.ID)})
		if err != nil {
			t.Fatalf("tid %d: UseItem err: %v", tid, err)
		}
		if runner.called != 0 {
			t.Fatalf("tid %d: equipment entered Mật Đạo! called=%d dur=%v", tid, runner.called, runner.lastDur)
		}
		if len(tr.all("onBossOn")) != 0 {
			t.Fatalf("tid %d: equipment summoned loop boss! calls=%v", tid, tr.all("onBossOn"))
		}
		after, err := itemRepo.FindByID(context.Background(), eq.ID)
		if err != nil || after == nil {
			t.Fatalf("tid %d: equipment was deleted/lost", tid)
		}
		if after.SlotType != domainitem.SlotTypeEquipped {
			t.Fatalf("tid %d: expected equipped slot, got slotType=%d res=%v", tid, after.SlotType, res)
		}
	}
}

func TestFix115_RealScrollsAndOrderStillWork(t *testing.T) {
	for _, tc := range []struct {
		tid int
		dur time.Duration
	}{
		{tid: 128, dur: 60 * time.Minute},
		{tid: 2137, dur: 240 * time.Minute},
	} {
		h, itemRepo, runner, _, ctx, _ := newFix115CollisionBench(t, 60)
		scroll := &domainitem.Item{
			ID:          int64(2000 + tc.tid),
			CharacterID: 77,
			TemplateID:  tc.tid,
			ItemType:    domainitem.ItemTypeConsumable,
			SlotType:    domainitem.SlotTypeBag,
			SlotIndex:   0,
			StackCount:  1,
		}
		itemRepo.Put(scroll)

		res, err := h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(scroll.ID)})
		if err != nil {
			t.Fatalf("scroll %d: err %v", tc.tid, err)
		}
		if runner.called != 1 || runner.lastDur != tc.dur {
			t.Fatalf("scroll %d: got called=%d dur=%v want 1/%v res=%v", tc.tid, runner.called, runner.lastDur, tc.dur, res)
		}
	}

	h, itemRepo, runner, tr, ctx, _ := newFix115CollisionBench(t, 60)
	order := &domainitem.Item{
		ID:          5000,
		CharacterID: 77,
		TemplateID:  2263,
		ItemType:    domainitem.ItemTypeQuest,
		SlotType:    domainitem.SlotTypeQuestBag,
		SlotIndex:   0,
		StackCount:  1,
	}
	itemRepo.Put(order)
	if _, err := h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(order.ID)}); err != nil {
		t.Fatalf("order 2263 err: %v", err)
	}
	if runner.called != 0 {
		t.Fatalf("order 2263 should not enter Mat Dao")
	}
	bosses := tr.all("onBossOn")
	if len(bosses) != 1 {
		t.Fatalf("expected 1 onBossOn callback, got %v", bosses)
	}
	payload := bosses[0][0].(map[string]interface{})
	if payload["nid"] != 1143 {
		t.Fatalf("expected boss nid 1143, got %v", payload)
	}
}

func TestFix115_EquipmentLevelTooLowRejectedIntact(t *testing.T) {
	h, itemRepo, runner, _, ctx, _ := newFix115CollisionBench(t, 20)
	dur := 100
	eq := &domainitem.Item{
		ID:            3137,
		CharacterID:   77,
		TemplateID:    2137,
		ItemType:      domainitem.ItemTypeEquipment,
		SlotType:      domainitem.SlotTypeBag,
		SlotIndex:     0,
		StackCount:    1,
		Durability:    &dur,
		MaxDurability: &dur,
	}
	itemRepo.Put(eq)

	_, _ = h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(eq.ID)})
	if runner.called != 0 {
		t.Fatalf("low-level equipment must not enter Mat Dao")
	}
	after, err := itemRepo.FindByID(context.Background(), eq.ID)
	if err != nil || after == nil || after.SlotType != domainitem.SlotTypeBag {
		t.Fatalf("low-level equipment must remain in bag, got %+v err=%v", after, err)
	}
}

func TestFix115_PetEquipmentStillRoutesToPet(t *testing.T) {
	h, itemRepo, _, _, ctx, _ := newFix115CollisionBench(t, 60)
	pet := &domainpet.Pet{ID: 55, CharacterID: 77, Name: "Pet", Level: 50, IsFollowing: true}
	petRepo := &fix115PetRepo{pets: map[int64]*domainpet.Pet{55: pet}}
	petSvc := apppet.NewService(petRepo, zap.NewNop())
	petSvc.SetItemRepository(itemRepo)
	petSvc.SetGameDataManager(h.gameData)
	h.SetPetService(petSvc)

	dur := 100
	petGear := &domainitem.Item{
		ID:            9100,
		CharacterID:   77,
		TemplateID:    9001,
		ItemType:      domainitem.ItemTypeEquipment,
		SlotType:      domainitem.SlotTypeBag,
		SlotIndex:     1,
		StackCount:    1,
		Durability:    &dur,
		MaxDurability: &dur,
	}
	itemRepo.Put(petGear)

	res, err := h.UseItem(ctx, []interface{}{float64(recoverTargetPet), float64(55), float64(petGear.ID)})
	if err != nil {
		t.Fatalf("pet equip err: %v", err)
	}
	after, err := itemRepo.FindByID(context.Background(), petGear.ID)
	if err != nil || after == nil || after.SlotType != domainitem.SlotTypePetEquipped {
		t.Fatalf("expected pet gear in SlotTypePetEquipped, got %+v err=%v res=%v", after, err, res)
	}
}
