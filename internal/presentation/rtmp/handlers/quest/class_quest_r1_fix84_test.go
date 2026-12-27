// FIX_84_R1 R1 test ensuring clsData.num reflects daily completed count in both onAddChaQuest and InitQuestManager.
package quest

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type fix84R1CaptureCall struct {
	method string
	args   []interface{}
}

type fix84R1CaptureTransport struct {
	mu    sync.Mutex
	calls []fix84R1CaptureCall
}

func (t *fix84R1CaptureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	t.calls = append(t.calls, fix84R1CaptureCall{method: method, args: args})
	t.mu.Unlock()
	return nil
}

func (t *fix84R1CaptureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *fix84R1CaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *fix84R1CaptureTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *fix84R1CaptureTransport) Close() error                                          { return nil }
func (t *fix84R1CaptureTransport) Kind() string                                          { return "mock" }

func (t *fix84R1CaptureTransport) find(method string) (fix84R1CaptureCall, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.calls {
		if c.method == method {
			return c, true
		}
	}
	return fix84R1CaptureCall{}, false
}

type fix84R1FeatureRepo struct {
	states map[int64]map[string]*domainfeature.CharacterFeatureState
}

func (r *fix84R1FeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *fix84R1FeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *fix84R1FeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states[charID] {
		out = append(out, st)
	}
	return out, nil
}
func (r *fix84R1FeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states[st.CharacterID] == nil {
		r.states[st.CharacterID] = make(map[string]*domainfeature.CharacterFeatureState)
	}
	r.states[st.CharacterID][st.FeatureKey] = st
	return nil
}
func (r *fix84R1FeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *fix84R1FeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *fix84R1FeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *fix84R1FeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type fix84R1QuestRepo struct {
	*fix84QuestMemRepo
	nextID int64
}

func (r *fix84R1QuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.nextID++
	qp.ID = r.nextID
	r.active[qp.QuestID] = qp
	return nil
}

func TestFIX84R1_R1_ClassQuestClsDataNumMatchesDailyDone(t *testing.T) {
	gm := gamedata.NewManager(nil, zap.NewNop())
	m1, _ := json.Marshal(models.MapTemplate{ID: 32, Name: "Thiên Khung"})
	n1, _ := json.Marshal(models.NpcTemplate{ID: 489, Name: "Đạo Sư Thiên Khung", Type: 11, ClassID: 4, PosMapID: 32})
	q1, _ := json.Marshal(models.QuestTemplate{ID: 6051, Name: "Thu Thập Đặc Sản", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1})
	_ = gm.GetCache().LoadTable(models.TableMap, []json.RawMessage{m1})
	_ = gm.GetCache().LoadTable(models.TableNpc, []json.RawMessage{n1})
	_ = gm.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q1})

	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	char := &domainchar.Character{ID: 55, Level: 100, ClassID: 4, Gender: 0, MapID: 32}
	charRepo := &fix84QuestMemCharRepo{c: char}
	qRepo := &fix84R1QuestRepo{fix84QuestMemRepo: &fix84QuestMemRepo{active: make(map[int]*domainquest.QuestProgress)}}
	featRepo := &fix84R1FeatureRepo{states: make(map[int64]map[string]*domainfeature.CharacterFeatureState)}
	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: 55,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"day": gametime.DayKey(now), "n": 9, "d": 9, "offer": 6051},
	})

	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gm)

	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(gm)
	qs.SetCharacterRepository(charRepo)
	qs.SetItemService(itemSvc)
	qs.SetFeatureStateRepository(featRepo)
	qs.SetNowFunc(func() time.Time { return now })

	h := NewHandler(qs, zap.NewNop())
	h.SetGameDataManager(gm)
	h.SetItemService(itemSvc)

	tr := &fix84R1CaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("55")
	conn.SetSceneInfo(32, 55)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "55", Connection: conn}

	if _, err := h.TakeQuest(ctx, []interface{}{float64(6051), float64(489)}); err != nil {
		t.Fatalf("TakeQuest error: %v", err)
	}
	call, ok := tr.find("onAddChaQuest")
	if !ok {
		t.Fatalf("missing onAddChaQuest callback")
	}
	addPayload := call.args[0].(map[string]interface{})
	clsTop := addPayload["clsData"].(map[string]interface{})
	if clsTop["num"] != 9 {
		t.Fatalf("onAddChaQuest.clsData.num = %v, want 9", clsTop["num"])
	}
	inner := addPayload["d"].(map[string]interface{})
	clsInner := inner["clsData"].(map[string]interface{})
	if clsInner["num"] != 9 {
		t.Fatalf("onAddChaQuest.d.clsData.num = %v, want 9", clsInner["num"])
	}

	initRes, err := h.InitQuestManager(ctx, nil)
	if err != nil {
		t.Fatalf("InitQuestManager error: %v", err)
	}
	qMap := initRes.(map[string]interface{})["q"].(map[string]interface{})
	row := qMap["6051"].(map[string]interface{})
	clsInit := row["clsData"].(map[string]interface{})
	if clsInit["num"] != 9 {
		t.Fatalf("InitQuestManager.q.6051.clsData.num = %v, want 9", clsInit["num"])
	}
}
