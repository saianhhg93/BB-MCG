// FIX_65 Part C tests: blocked catch rate=-1 and exact Vietnamese notices (no RNG for first 3 blocks),
// normal miss rate > 0 with no notice, and end-to-end flow (class 2 char, creature 608, item 1481 -> pet 608, quest 30635 = 1/1).
package combat

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix65QuestRepo struct {
	domainquest.Repository
	quests []*domainquest.QuestProgress
}

func (r *fix65QuestRepo) FindActiveByCharacter(_ context.Context, charID int64) ([]*domainquest.QuestProgress, error) {
	var out []*domainquest.QuestProgress
	for _, q := range r.quests {
		if q.CharacterID == charID && q.Status == domainquest.QuestStatusActive {
			out = append(out, q)
		}
	}
	return out, nil
}

func (r *fix65QuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	for i, q := range r.quests {
		if q.ID == qp.ID {
			r.quests[i] = qp
			return nil
		}
	}
	return nil
}

type fix65EndToEndItemHandler struct {
	itemSvc *appitem.Service
	gd      *gamedata.Manager
}

func (h *fix65EndToEndItemHandler) ExecuteItemUse(req domaincombat.ItemUseRequest) domaincombat.ItemUseResult {
	it, err := h.itemSvc.GetItemByID(context.Background(), req.OwnerID, int64(req.ItemID))
	if err != nil || it == nil || !req.OwnerAlive || !req.BattleActive {
		return domaincombat.ItemUseResult{}
	}
	tpl := h.gd.GetItem(it.TemplateID)
	sk := h.gd.GetSkill(int(tpl.SkillID))
	buffTpl := h.gd.GetBuff(int(sk.BuffID))
	sid := it.CalculateSID()
	slotType := int(it.SlotType)
	slotIndex := it.SlotIndex
	consumed, deleted, err := h.itemSvc.ConsumeItemStackByID(context.Background(), req.OwnerID, it.ID, 1)
	if err != nil {
		return domaincombat.ItemUseResult{}
	}
	return domaincombat.ItemUseResult{
		Buff: &domaincombat.BuffSpec{
			ID:      int(buffTpl.ID),
			Name:    buffTpl.Name,
			Status:  domaincombat.StatusNormal,
			Percent: int(buffTpl.PercentFlag) != 0,
			Props:   []domaincombat.BuffProp{{ID: int(buffTpl.Prop1), Value: buffTpl.PropNum1}},
			HasIcon: int64(buffTpl.IconCode) > 0,
		},
		BuffRounds:   int(sk.BuffRound),
		ApplyToOwner: true,
		Consumed:     true,
		InventoryChange: &domaincombat.ItemInventoryChange{
			OwnerID:    req.OwnerID,
			ItemID:     consumed.ID,
			SID:        sid,
			SlotType:   slotType,
			SlotIndex:  slotIndex,
			StackCount: consumed.StackCount,
			Deleted:    deleted,
		},
	}
}

func loadFIX65PartCFixture(t *testing.T) *gamedata.Manager {
	t.Helper()
	raw, err := os.ReadFile("../../presentation/rtmp/handlers/combat/testdata/fix65_catch_items.json")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	var parsed map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("unmarshal testdata: %v", err)
	}
	tables := make(map[string][]string, len(parsed))
	for name, rows := range parsed {
		strs := make([]string, len(rows))
		for i, r := range rows {
			strs[i] = string(r)
		}
		tables[name] = strs
	}
	return memrepo.GameData(t, tables)
}

func TestFIX65C_All4BlockedCasesAndNormalMiss(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_CREATURE": {
			`{"id":342,"name":"Cây Mê Ảo","use_lv":50,"catchable":0}`,
			`{"id":608,"name":"Chim Ưng Cổ","use_lv":100,"catchable":10}`,
			`{"id":999,"name":"Quái Cấp Cao","use_lv":160,"catchable":5}`,
		},
	})
	ch := &domainchar.Character{ID: 1, Name: "TieuBao", ClassID: 2, Level: 150, PetMaxNum: 36}
	chars := memrepo.NewCharacters(ch)

	makeHandler := func(petRepo *catchTestPetRepo, rngCalled *bool) *combatCatchHandler {
		petSvc := apppet.NewService(petRepo, zap.NewNop())
		petSvc.SetGameDataManager(gd)
		petSvc.SetCharacterRepository(chars)
		svc := NewService(newTestBattleRepo(), nil, nil, chars, nil, nil, zap.NewNop())
		svc.SetGameDataManager(gd)
		svc.SetPetService(petSvc)
		return &combatCatchHandler{
			service: svc,
			rng: func(int) int {
				*rngCalled = true
				return 99
			},
		}
	}

	t.Run("difficulty_0", func(t *testing.T) {
		repo := &catchTestPetRepo{}
		rngCalled := false
		res := makeHandler(repo, &rngCalled).AttemptCatch(domaincombat.CatchRequest{
			ActorID: "1", CreatureEntityID: 342, CreatureLevel: 50, CurrentHP: 100, MaxHP: 1000,
		})
		if res.Success || res.Rate != -1 || res.Notice != "Quái này không thể bắt." || rngCalled || repo.saveCount != 0 {
			t.Fatalf("got %+v rngCalled=%v saves=%d", res, rngCalled, repo.saveCount)
		}
	})

	t.Run("level_too_high", func(t *testing.T) {
		repo := &catchTestPetRepo{}
		rngCalled := false
		res := makeHandler(repo, &rngCalled).AttemptCatch(domaincombat.CatchRequest{
			ActorID: "1", CreatureEntityID: 999, CreatureLevel: 160, CurrentHP: 100, MaxHP: 1000,
		})
		if res.Success || res.Rate != -1 || res.Notice != "Pet cao hơn bạn 5 cấp, không thể bắt!" || rngCalled || repo.saveCount != 0 {
			t.Fatalf("got %+v rngCalled=%v saves=%d", res, rngCalled, repo.saveCount)
		}
	})

	t.Run("pet_bag_full", func(t *testing.T) {
		repo := &catchTestPetRepo{}
		for i := 1; i <= 36; i++ {
			repo.pets = append(repo.pets, &domainpet.Pet{ID: int64(i), CharacterID: 1})
		}
		rngCalled := false
		res := makeHandler(repo, &rngCalled).AttemptCatch(domaincombat.CatchRequest{
			ActorID: "1", CreatureEntityID: 608, CreatureLevel: 100, CurrentHP: 100, MaxHP: 1000,
		})
		if res.Success || res.Rate != -1 || res.Notice != "Pet đã đầy!" || rngCalled || repo.saveCount != 0 {
			t.Fatalf("got %+v rngCalled=%v saves=%d", res, rngCalled, repo.saveCount)
		}
	})

	t.Run("save_error", func(t *testing.T) {
		repo := &catchTestPetRepo{saveErr: errors.New("db error")}
		rngCalled := false
		h := makeHandler(repo, &rngCalled)
		h.rng = func(int) int {
			rngCalled = true
			return 0
		}
		res := h.AttemptCatch(domaincombat.CatchRequest{
			ActorID: "1", CreatureEntityID: 608, CreatureLevel: 100, CurrentHP: 100, MaxHP: 1000,
		})
		if res.Success || res.Rate != -1 || res.Notice != "Bắt pet không thành công, vui lòng thử lại." || !rngCalled {
			t.Fatalf("got %+v rngCalled=%v", res, rngCalled)
		}
	})

	t.Run("normal_miss_keeps_positive_rate", func(t *testing.T) {
		repo := &catchTestPetRepo{}
		rngCalled := false
		res := makeHandler(repo, &rngCalled).AttemptCatch(domaincombat.CatchRequest{
			ActorID: "1", CreatureEntityID: 608, CreatureLevel: 100, CurrentHP: 100, MaxHP: 1000,
		})
		if res.Success || res.Rate <= 0 || res.Notice != "" || !rngCalled {
			t.Fatalf("got %+v rngCalled=%v, want positive rate and empty notice", res, rngCalled)
		}
	})
}

func TestFIX65C_EndToEndQuest30635WithItem1481(t *testing.T) {
	ctx := context.Background()
	gd := loadFIX65PartCFixture(t)
	ch := &domainchar.Character{ID: 1, Name: "TieuBao", ClassID: 2, Level: 150, PetMaxNum: 36}
	chars := memrepo.NewCharacters(ch)
	items := memrepo.NewItems(
		&domainitem.Item{ID: 312, CharacterID: 1, TemplateID: 1481, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 97, StackCount: 1},
	)
	itemSvc := appitem.NewService(items, zap.NewNop())
	petsRepo := &catchTestPetRepo{}
	petSvc := apppet.NewService(petsRepo, zap.NewNop())
	petSvc.SetGameDataManager(gd)
	combatSvc := NewService(newTestBattleRepo(), nil, nil, chars, nil, nil, zap.NewNop())
	combatSvc.SetGameDataManager(gd)
	combatSvc.SetPetService(petSvc)
	catchHandler := &combatCatchHandler{service: combatSvc, rng: func(int) int { return 0 }}

	b := domaincombat.NewBattle(domaincombat.BattleTypePVE, 1)
	b.AddParticipant(&domaincombat.Participant{
		ID: "1", EntityID: 1, EntityType: domaincombat.ParticipantTypeCharacter,
		Name: "TieuBao", Side: domaincombat.SidePlayer, Position: 10, Level: 150,
		MaxHP: 1000, CurrentHP: 1000, Speed: 100, IsAlive: true,
	})
	b.AddParticipant(&domaincombat.Participant{
		ID: "npc_608", EntityID: 608, EntityType: domaincombat.ParticipantTypeCreature,
		Name: "Chim Ưng Cổ", Side: domaincombat.SideEnemy, Position: 0, Level: 100,
		MaxHP: 1000, CurrentHP: 100, Speed: 10, IsAlive: true, IsNPC: true,
	})
	b.Start()

	tp1 := domaincombat.NewTurnProcessor(b, nil)
	tp1.SetItemHandler(&fix65EndToEndItemHandler{itemSvc: itemSvc, gd: gd})
	tp1.SetCatchHandler(catchHandler)
	tp1.SetCommand(&domaincombat.BattleCommand{ActorID: "1", TargetID: "npc_608", ActionType: domaincombat.ClientActionItem, ItemSlot: 312})
	r1 := tp1.ProcessRound()
	if len(r1.ItemChanges) != 1 || !r1.ItemChanges[0].Deleted || r1.ItemChanges[0].ItemID != 312 {
		t.Fatalf("round 1 item changes = %+v, want deleted item 312", r1.ItemChanges)
	}

	tp2 := domaincombat.NewTurnProcessor(b, nil)
	tp2.SetItemHandler(&fix65EndToEndItemHandler{itemSvc: itemSvc, gd: gd})
	tp2.SetCatchHandler(catchHandler)
	tp2.SetCommand(&domaincombat.BattleCommand{ActorID: "1", TargetID: "npc_608", ActionType: domaincombat.ClientActionCatch})
	r2 := tp2.ProcessRound()
	if len(r2.CatchNotices) != 0 {
		t.Fatalf("unexpected catch notice: %+v", r2.CatchNotices)
	}
	if len(petsRepo.pets) != 1 || petsRepo.pets[0].TemplateID != 608 {
		t.Fatalf("expected pet 608 saved, got %+v", petsRepo.pets)
	}

	qRepo := &fix65QuestRepo{quests: []*domainquest.QuestProgress{
		{
			ID:          1,
			CharacterID: 1,
			QuestID:     30635,
			Status:      domainquest.QuestStatusActive,
			Objectives: []domainquest.Objective{
				{Type: domainquest.ObjectiveSubmitPet, Target: 608, Required: 1, Current: 0, Quality: 1},
			},
		},
	}}
	qSvc := appquest.NewService(qRepo, zap.NewNop())
	qSvc.SetGameDataManager(gd)
	qSvc.SetPetService(petSvc)
	active, err := qSvc.GetActiveQuests(ctx, 1)
	if err != nil || len(active) != 1 {
		t.Fatalf("GetActiveQuests err=%v len=%d", err, len(active))
	}
	if active[0].Objectives[0].Current != 1 || !active[0].IsComplete() {
		t.Fatalf("quest 30635 progress = %+v, want 1/1 complete", active[0].Objectives[0])
	}
}
