// FIX_84 Part E end-to-end test covering all 6 class quest categories from master click through reward payout.
package npc_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"
	npchandler "mcgame-server/internal/presentation/rtmp/handlers/npc"
	questhandler "mcgame-server/internal/presentation/rtmp/handlers/quest"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type e2eTransport struct {
	mu    sync.Mutex
	calls []e2eCall
}

type e2eCall struct {
	method string
	args   []interface{}
}

func (t *e2eTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	t.calls = append(t.calls, e2eCall{method: method, args: args})
	t.mu.Unlock()
	return nil
}
func (t *e2eTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *e2eTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *e2eTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *e2eTransport) Close() error                                          { return nil }
func (t *e2eTransport) Kind() string                                          { return "mock" }
func (t *e2eTransport) count(method string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := 0
	for _, c := range t.calls {
		if c.method == method {
			n++
		}
	}
	return n
}

type e2eQuestRepo struct {
	domainquest.Repository
	mu      sync.Mutex
	active  map[int]*domainquest.QuestProgress
	history []*domainquest.QuestHistory
	nextID  int64
}

func newE2EQuestRepo() *e2eQuestRepo {
	return &e2eQuestRepo{active: make(map[int]*domainquest.QuestProgress)}
}
func (r *e2eQuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainquest.QuestProgress
	for _, qp := range r.active {
		if qp.Status == domainquest.QuestStatusActive {
			out = append(out, qp)
		}
	}
	return out, nil
}
func (r *e2eQuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, qid int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active[qid], nil
}
func (r *e2eQuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	qp.ID = r.nextID
	r.active[qp.QuestID] = qp
	return nil
}
func (r *e2eQuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active[qp.QuestID] = qp
	return nil
}
func (r *e2eQuestRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, qp := range r.active {
		if qp.ID == id {
			delete(r.active, k)
		}
	}
	return nil
}
func (r *e2eQuestRepo) RecordHistory(_ context.Context, h *domainquest.QuestHistory) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *h
	r.history = append(r.history, &cp)
	return nil
}
func (r *e2eQuestRepo) GetCompletedQuestIDs(_ context.Context, charID int64) ([]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []int
	for _, h := range r.history {
		if h.CharacterID == charID {
			out = append(out, h.QuestID)
		}
	}
	return out, nil
}
func (r *e2eQuestRepo) GetCompletedQuestIDsWithDate(_ context.Context, charID int64) (map[int]time.Time, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[int]time.Time)
	for _, h := range r.history {
		if h.CharacterID == charID {
			out[h.QuestID] = h.CompletedAt
		}
	}
	return out, nil
}

type e2eFeatureRepo struct {
	states map[int64]map[string]*domainfeature.CharacterFeatureState
}

func (r *e2eFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *e2eFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *e2eFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states[charID] {
		out = append(out, st)
	}
	return out, nil
}
func (r *e2eFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states[st.CharacterID] == nil {
		r.states[st.CharacterID] = make(map[string]*domainfeature.CharacterFeatureState)
	}
	r.states[st.CharacterID][st.FeatureKey] = st
	return nil
}
func (r *e2eFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *e2eFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *e2eFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *e2eFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type e2ePetRepo struct {
	domainpet.Repository
	pets   []*domainpet.Pet
	nextID int64
}

func (r *e2ePetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return r.pets, nil
}
func (r *e2ePetRepo) FindActiveByCharacter(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (r *e2ePetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	for _, p := range r.pets {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, nil
}
func (r *e2ePetRepo) Delete(_ context.Context, id int64) error {
	var kept []*domainpet.Pet
	for _, p := range r.pets {
		if p.ID != id {
			kept = append(kept, p)
		}
	}
	r.pets = kept
	return nil
}

type e2eBattleLogRepo struct{ combatdomain.BattleLogRepository }

func (e2eBattleLogRepo) Save(context.Context, *combatdomain.Battle) error { return nil }
func (e2eBattleLogRepo) CreateInitial(context.Context, *combatdomain.Battle) (int64, error) {
	return 1, nil
}

func TestClassQuest_AllSixCategoriesEndToEnd(t *testing.T) {
	gm := gamedata.NewManager(nil, zap.NewNop())
	var mRaws, nRaws, qRaws, rRaws, iRaws, cRaws []json.RawMessage
	for _, m := range []models.MapTemplate{{ID: 32, Name: "Thiên Khung"}, {ID: 3, Name: "Xuất Vân Thôn"}} {
		b, _ := json.Marshal(m)
		mRaws = append(mRaws, b)
	}
	for _, n := range []models.NpcTemplate{
		{ID: 489, Name: "Đạo Sư Thiên Khung", Type: 11, ClassID: 4, PosMapID: 32},
		{ID: 231, Name: "NPC Thăm Hỏi", Type: 1, PosMapID: 3},
		{ID: 1681, Name: "DL1", Type: 1, PosMapID: 12},
		{ID: 1682, Name: "DL2", Type: 1, PosMapID: 13},
		{ID: 1683, Name: "DL3", Type: 1, PosMapID: 11},
	} {
		b, _ := json.Marshal(n)
		nRaws = append(nRaws, b)
	}
	for _, it := range []models.ItemTemplateTemplate{
		{ID: 3260, Name: "DL1", Kind: 5, StackMax: 99999},
		{ID: 3261, Name: "DL2", Kind: 5, StackMax: 99999},
		{ID: 3262, Name: "DL3", Kind: 5, StackMax: 99999},
		{ID: 500, Name: "Vật tư", Kind: 5, StackMax: 99999},
	} {
		b, _ := json.Marshal(it)
		iRaws = append(iRaws, b)
	}
	for _, c := range []models.CreatureTemplate{
		{ID: 700, Name: "Thỏ", GrowBase: 1.2, QLevel: 1},
		{ID: 1068, Name: "Quái Tuần Tra", AttStamina: 160, AttStrength: 250, AttIntelligence: 200, AttAgility: 160, AttEnergy: 200, GrowBase: 1.0, QLevel: 3},
		{ID: 635, Name: "Phản Đồ", AttStamina: 250, AttStrength: 150, AttIntelligence: 100, AttAgility: 100, AttEnergy: 100, GrowBase: 1.0, QLevel: 3},
	} {
		b, _ := json.Marshal(c)
		cRaws = append(cRaws, b)
	}
	qList := []models.QuestTemplate{
		{ID: 6001, Name: "Thăm Hỏi", Type: 3, StartNPC: -1, FinishNPC: 231, MinLevel: 20, MaxLevel: 49, Gender: 2, ReqClass: "all", MoneyType: 1},
		{ID: 6051, Name: "Thu Thập Đặc Sản", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1},
		{ID: 6101, Name: "Tìm Vật Tư", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 30, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1},
		{ID: 6401, Name: "Bắt Pet", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2},
		{ID: 6701, Name: "Tuần Tra", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2},
		{ID: 6801, Name: "Phản Đồ", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 80, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2},
	}
	for _, q := range qList {
		b, _ := json.Marshal(q)
		qRaws = append(qRaws, b)
	}
	reqList := []models.QuestRequireTemplate{
		{ID: 1, Qid: 6051, Kind: 1, Type: 29, ItemID: 3260, Num: 2, Q: -1},
		{ID: 2, Qid: 6051, Kind: 1, Type: 29, ItemID: 3261, Num: 2, Q: -1},
		{ID: 3, Qid: 6051, Kind: 1, Type: 29, ItemID: 3262, Num: 2, Q: -1},
		{ID: 4, Qid: 6101, Kind: 1, Type: 29, ItemID: 500, Num: 2, Q: -1},
		{ID: 5, Qid: 6401, Kind: 3, Type: 12, ItemID: 700, Num: 1, Q: 1},
		{ID: 6, Qid: 6701, Kind: 2, Type: 12, ItemID: 1068, Num: 2, Q: -1},
		{ID: 7, Qid: 6801, Kind: 2, Type: 12, ItemID: 635, Num: 1, Q: -1},
	}
	for _, r := range reqList {
		b, _ := json.Marshal(r)
		rRaws = append(rRaws, b)
	}
	_ = gm.GetCache().LoadTable(models.TableMap, mRaws)
	_ = gm.GetCache().LoadTable(models.TableNpc, nRaws)
	_ = gm.GetCache().LoadTable(models.TableQuest, qRaws)
	_ = gm.GetCache().LoadTable(models.TableQuestRequire, rRaws)
	_ = gm.GetCache().LoadTable(models.TableItemTemplate, iRaws)
	_ = gm.GetCache().LoadTable(models.TableCreature, cRaws)

	char := domainchar.NewCharacter(uuid.New(), "E2EHero", 4, 0)
	char.ID, char.Level, char.ClassID, char.MapID = 500, 40, 4, 32
	char.MaxHP, char.CurrentHP, char.MaxMP, char.CurrentMP = 5000, 5000, 2000, 2000
	charRepo := memrepo.NewCharacters(char)
	itemRepo := memrepo.NewItems()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gm)
	petRepo := &e2ePetRepo{pets: []*domainpet.Pet{{ID: 1, CharacterID: 500, TemplateID: 700, Name: "Thỏ", GrowRate: 1.2}}}
	petSvc := apppet.NewService(petRepo, zap.NewNop())
	petSvc.SetCharacterRepository(charRepo)
	petSvc.SetGameDataManager(gm)
	featRepo := &e2eFeatureRepo{states: make(map[int64]map[string]*domainfeature.CharacterFeatureState)}
	qRepo := newE2EQuestRepo()
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(gm)
	qs.SetCharacterRepository(charRepo)
	qs.SetItemService(itemSvc)
	qs.SetPetService(petSvc)
	qs.SetFeatureStateRepository(featRepo)
	cs := appcombat.NewService(postgres.NewInMemoryBattleRepository(), e2eBattleLogRepo{}, nil, charRepo, nil, petRepo, zap.NewNop())
	cs.SetGameDataManager(gm)

	npcH := npchandler.NewHandler(nil, appchar.NewService(charRepo, zap.NewNop()), qs, nil, nil, zap.NewNop())
	npcH.SetGameDataManager(gm)
	npcH.SetItemService(itemSvc)
	npcH.SetCombatService(cs)
	questH := questhandler.NewHandler(qs, zap.NewNop())
	questH.SetGameDataManager(gm)
	questH.SetItemService(itemSvc)
	questH.SetPetService(petSvc)
	questH.SetQuestNotifyHelper(questhandler.NewQuestNotifyHelper(qs, gm, zap.NewNop()))

	tr := &e2eTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("500")
	conn.SetSceneInfo(32, 500)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "500", Connection: conn}

	steps := []struct {
		qid       int
		finishMap int
		prepare   func()
	}{
		{6001, 3, func() {}},
		{6051, 32, func() {
			for _, nid := range []int{1681, 1682, 1683} {
				_, _ = npcH.ClickNpc(ctx, []interface{}{float64(nid)})
				_, _ = npcH.ClickNpc(ctx, []interface{}{float64(nid)})
			}
		}},
		{6101, 32, func() {
			_ = itemRepo.Create(ctx.Context, &domainitem.Item{CharacterID: 500, TemplateID: 500, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 2})
		}},
		{6401, 32, func() {}},
		{6701, 32, func() {
			_, _ = qs.UpdateObjectiveProgress(ctx.Context, 500, domainquest.ObjectiveKillMonster, 1068, 2)
		}},
		{6801, 32, func() {
			_, _ = qs.UpdateObjectiveProgress(ctx.Context, 500, domainquest.ObjectiveKillMonster, 635, 1)
		}},
	}

	directRes, _ := questH.TakeQuest(ctx, []interface{}{float64(6101), float64(489)})
	if m, ok := directRes.(map[string]interface{}); !ok || m["flag"] != false {
		t.Fatalf("direct TakeQuest unoffered class quest must fail, got %#v", directRes)
	}
	directBuildRes, _ := questH.TakeBuildQuest(ctx, []interface{}{map[string]interface{}{"id": float64(6101), "nid": float64(489)}})
	if m, ok := directBuildRes.(map[string]interface{}); !ok || m["flag"] != false {
		t.Fatalf("direct TakeBuildQuest unoffered class quest must fail, got %#v", directBuildRes)
	}

	for round, s := range steps {
		if s.qid == 6801 {
			char.Level = 80
			_ = charRepo.Update(ctx.Context, char)
		}
		conn.SetSceneInfo(32, 500)
		_ = featRepo.UpsertCharacterFeatureState(ctx.Context, &domainfeature.CharacterFeatureState{
			CharacterID: 500, FeatureKey: domainfeature.FeatureClassQuest,
			State: map[string]interface{}{"day": gametime.DayKey(time.Now()), "n": round, "d": round, "offer": s.qid},
		})
		beforeAdd := tr.count("onAddChaQuest")
		if _, err := questH.TakeQuest(ctx, []interface{}{float64(s.qid), float64(489)}); err != nil {
			t.Fatalf("quest %d TakeQuest err: %v", s.qid, err)
		}
		if tr.count("onAddChaQuest")-beforeAdd != 1 {
			t.Fatalf("quest %d expected exactly 1 onAddChaQuest", s.qid)
		}
		s.prepare()
		conn.SetSceneInfo(s.finishMap, 500)
		res, err := questH.FinishQuest(ctx, []interface{}{map[string]interface{}{"i": float64(s.qid)}})
		if err != nil || res.(map[string]interface{})["flag"] != true {
			t.Fatalf("quest %d FinishQuest failed: res=%#v err=%v", s.qid, res, err)
		}
	}
	_ = predef.QuestTypeClass
}
