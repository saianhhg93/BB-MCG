// FIX_79_R2 S1 tests verifying pending stage rewards flush into onChooseCharactor.i on login.
package auth_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appinstance "mcgame-server/internal/application/instance"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/presentation/rtmp/handlers/auth"
	instancehandler "mcgame-server/internal/presentation/rtmp/handlers/instance"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type recordedCall struct {
	method string
	args   []interface{}
}

type recordingTransport struct {
	mu    sync.Mutex
	calls []recordedCall
}

func (t *recordingTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls = append(t.calls, recordedCall{method: method, args: args})
	return nil
}

func (t *recordingTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *recordingTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *recordingTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *recordingTransport) Close() error                                          { return nil }
func (t *recordingTransport) Kind() string                                          { return "rtmp" }

func (t *recordingTransport) findFirst(method string) (int, []interface{}) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for idx, c := range t.calls {
		if c.method == method {
			return idx, c.args
		}
	}
	return -1, nil
}

func (t *recordingTransport) count(method string) int {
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

type memFeatureRepo struct {
	mu      sync.Mutex
	states  map[int64]map[string]*domainfeature.CharacterFeatureState
	listErr error
}

func newMemFeatureRepo() *memFeatureRepo {
	return &memFeatureRepo{states: make(map[int64]map[string]*domainfeature.CharacterFeatureState)}
}

func (r *memFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}

func (r *memFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}

func (r *memFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.listErr != nil {
		return nil, r.listErr
	}
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states[charID] {
		out = append(out, &domainfeature.CharacterFeatureState{
			CharacterID: st.CharacterID,
			FeatureKey:  st.FeatureKey,
			State:       stagerun.CloneMap(st.State),
		})
	}
	return out, nil
}

func (r *memFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.states[st.CharacterID] == nil {
		r.states[st.CharacterID] = make(map[string]*domainfeature.CharacterFeatureState)
	}
	r.states[st.CharacterID][st.FeatureKey] = &domainfeature.CharacterFeatureState{
		CharacterID: st.CharacterID,
		FeatureKey:  st.FeatureKey,
		State:       stagerun.CloneMap(st.State),
	}
	return nil
}

func (r *memFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}

func (r *memFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}

func (r *memFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}

func (r *memFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func newStageLoginHarness(t *testing.T, mapID int) (*auth.Handler, *instancehandler.Handler, *memFeatureRepo, *appinstance.Service, *stagerun.CorridorService, *domainchar.Character, *rtmp.RPCContext, *recordingTransport) {
	t.Helper()
	accountID := uuid.New()
	char := domainchar.NewCharacter(accountID, "tester_r2", 1, 0)
	char.ID = 7902
	char.Level = 140
	char.MapID = mapID
	char.RecalculateStats()

	charRepo := memrepo.NewCharacters(char)
	charSvc := appchar.NewService(charRepo, zap.NewNop())
	itemRepo := memrepo.NewItems()
	gm := gamedata.NewManager(nil, zap.NewNop())
	var rows []json.RawMessage
	for _, id := range []int{4926, 3627} {
		raw, _ := json.Marshal(models.ItemTemplateTemplate{ID: int64(id), Name: "Item", StackMax: 99999})
		rows = append(rows, raw)
	}
	if err := gm.GetCache().LoadTable(models.TableItemTemplate, rows); err != nil {
		t.Fatalf("load item table: %v", err)
	}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gm)

	featureRepo := newMemFeatureRepo()
	instSvc := appinstance.NewService(featureRepo, charRepo, nil, zap.NewNop())
	instSvc.SetItemService(itemSvc)
	corridorSvc := stagerun.NewCorridorService(instSvc.StateStore(), itemSvc)
	corridorSvc.SetLogger(zap.NewNop())

	instHandler := instancehandler.NewHandler(instSvc, charRepo, nil, nil)
	instHandler.SetItemService(itemSvc)
	instHandler.SetCorridorService(corridorSvc)
	instHandler.SetLogger(zap.NewNop())

	authHandler := auth.NewHandler(nil, charSvc, itemSvc, nil, nil, nil, nil, zap.NewNop())
	authHandler.SetStagePreLoginHook(instHandler.FlushStagePendingOnLogin)
	authHandler.SetStageLoginHook(instHandler.HandleStageLogin)

	tr := &recordingTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{
		Context:    context.Background(),
		ConnID:     1,
		AccountID:  accountID.String(),
		Connection: conn,
	}
	return authHandler, instHandler, featureRepo, instSvc, corridorSvc, char, ctx, tr
}

func asInt(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func TestFIX79R2_S1_ChooseCharacterFlushesPendingBeforeOnChooseCharactor(t *testing.T) {
	authHandler, _, _, instSvc, _, char, ctx, tr := newStageLoginHarness(t, 1)

	_, err := instSvc.StateStore().Update(ctx.Context, char.ID, domainfeature.FeatureCorridor, func(st map[string]interface{}) (bool, error) {
		stagerun.QueuePending(st, "corridor_first_1", []stagerun.RewardGrant{{TemplateID: 4926, Qty: 1}})
		return true, nil
	})
	if err != nil {
		t.Fatalf("seed corridor pending: %v", err)
	}
	_, err = instSvc.StateStore().Update(ctx.Context, char.ID, domainfeature.FeatureNineFloor, func(st map[string]interface{}) (bool, error) {
		stagerun.QueuePending(st, "nf_first_1", []stagerun.RewardGrant{{TemplateID: 3627, Qty: 10}})
		return true, nil
	})
	if err != nil {
		t.Fatalf("seed nine_floor pending: %v", err)
	}

	if _, err := authHandler.ChooseCharacter(ctx, []interface{}{float64(char.ID)}); err != nil {
		t.Fatalf("ChooseCharacter error: %v", err)
	}

	idx, args := tr.findFirst("onChooseCharactor")
	if idx < 0 || len(args) < 1 {
		t.Fatalf("onChooseCharactor callback not emitted")
	}
	payload, ok := args[0].(map[string]interface{})
	if !ok {
		t.Fatalf("onChooseCharactor payload has unexpected type %T", args[0])
	}
	bag, ok := payload["i"].(map[string]interface{})
	if !ok {
		t.Fatalf("onChooseCharactor.i has unexpected type %T", payload["i"])
	}

	found := make(map[int]int)
	for _, raw := range bag {
		dto, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		found[asInt(dto["tid"])] += asInt(dto["stackNum"])
	}
	if found[4926] != 1 || found[3627] != 10 {
		t.Fatalf("onChooseCharactor.i = %v, want 4926:1 and 3627:10", found)
	}
	if got := tr.count("onAddCharactorSlot"); got != 0 {
		t.Fatalf("expected 0 onAddCharactorSlot during login, got %d", got)
	}
	if got := tr.count("onUpChaSlotStackNum"); got != 0 {
		t.Fatalf("expected 0 onUpChaSlotStackNum during login, got %d", got)
	}
}

func TestFIX79R2_S1_PreLoginFlushErrorDoesNotBlockLogin(t *testing.T) {
	authHandler, _, featureRepo, _, _, char, ctx, tr := newStageLoginHarness(t, 1)
	featureRepo.listErr = errors.New("db down")

	if _, err := authHandler.ChooseCharacter(ctx, []interface{}{float64(char.ID)}); err != nil {
		t.Fatalf("ChooseCharacter should not fail on pre-login flush error: %v", err)
	}
	if idx, _ := tr.findFirst("onChooseCharactor"); idx < 0 {
		t.Fatalf("expected onChooseCharactor callback even when pre-login flush fails")
	}
}

func TestFIX79R2_S1_TrialsResumeStillRunsAfterOnChooseCharactor(t *testing.T) {
	authHandler, _, _, instSvc, _, char, ctx, tr := newStageLoginHarness(t, 561)
	future := time.Now().Add(10 * time.Minute).UnixMilli()
	_, err := instSvc.StateStore().Update(ctx.Context, char.ID, domainfeature.FeatureTrials, func(st map[string]interface{}) (bool, error) {
		st["v"] = 2
		st["run"] = 1
		st["endAt"] = future
		st["life"] = 3
		return true, nil
	})
	if err != nil {
		t.Fatalf("seed trials state: %v", err)
	}

	if _, err := authHandler.ChooseCharacter(ctx, []interface{}{float64(char.ID)}); err != nil {
		t.Fatalf("ChooseCharacter error: %v", err)
	}
	chooseIdx, _ := tr.findFirst("onChooseCharactor")
	hudIdx, _ := tr.findFirst("onUpdateTrialsLifeAndTime")
	if chooseIdx < 0 || hudIdx < 0 {
		t.Fatalf("expected both onChooseCharactor (%d) and onUpdateTrialsLifeAndTime (%d)", chooseIdx, hudIdx)
	}
	if chooseIdx >= hudIdx {
		t.Fatalf("expected onChooseCharactor (%d) before onUpdateTrialsLifeAndTime (%d)", chooseIdx, hudIdx)
	}
}
