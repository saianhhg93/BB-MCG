// Regression tests for FIX_21.2 RAM-only persistence, race safety, FindBack guards, and BuildClientItemDTO pushes.
package activity

import (
	"context"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type actFix21FeatureRepo struct {
	mu     sync.Mutex
	states map[int64]map[string]*domainfeature.CharacterFeatureState
}

func newActFix21FeatureRepo() *actFix21FeatureRepo {
	return &actFix21FeatureRepo{
		states: make(map[int64]map[string]*domainfeature.CharacterFeatureState),
	}
}

func (r *actFix21FeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *actFix21FeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *actFix21FeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m := r.states[charID]
	out := make([]*domainfeature.CharacterFeatureState, 0, len(m))
	for _, st := range m {
		out = append(out, st)
	}
	return out, nil
}
func (r *actFix21FeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.states[st.CharacterID] == nil {
		r.states[st.CharacterID] = make(map[string]*domainfeature.CharacterFeatureState)
	}
	r.states[st.CharacterID][st.FeatureKey] = st
	return nil
}
func (r *actFix21FeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *actFix21FeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *actFix21FeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *actFix21FeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}
func (r *actFix21FeatureRepo) RecordPPVEScore(context.Context, int64, int) error { return nil }
func (r *actFix21FeatureRepo) GetPPVERanking(context.Context, int64, int) (*domainfeature.PPVERankResult, error) {
	return nil, nil
}
func (r *actFix21FeatureRepo) ListPetsByCharacter(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}

type actFix21Cmd struct {
	method string
	args   []interface{}
}

type actFix21Transport struct {
	mu   sync.Mutex
	cmds []actFix21Cmd
}

func (t *actFix21Transport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, actFix21Cmd{method: method, args: args})
	return nil
}
func (t *actFix21Transport) WriteCommandSync(_ context.Context, method string, args []interface{}) error {
	return t.WriteCommand(context.Background(), method, args)
}
func (t *actFix21Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *actFix21Transport) WriteError(context.Context, int64, error) error       { return nil }
func (t *actFix21Transport) Kind() string                                        { return "mock" }
func (t *actFix21Transport) Close() error                                        { return nil }

func TestSendCombineAndFindBackPersistence_RestartAndGuards(t *testing.T) {
	ctxBg := context.Background()
	fRepo := newActFix21FeatureRepo()
	charRepo := &fakeSendCombineCharacterRepo{
		character: &domainchar.Character{
			ID:            7,
			AccountID:     uuid.New(),
			Level:         40,
			Gold:          50000,
			Money:         50000,
			PetGuardData:  map[string]interface{}{},
			PMProcessData: map[string]interface{}{},
		},
	}
	itemSvc := appitem.NewService(newFakeSendCombineItemRepo(), zap.NewNop())

	tr := &actFix21Transport{}
	conn := rtmp.NewConnection(1, nil, rtmp.NewRPCDispatcher(zap.NewNop()), zap.NewNop())
	conn.SetTransport(tr)
	rpcCtx := &rtmp.RPCContext{Context: ctxBg, ConnID: 1, CharacterID: "7", Connection: conn}

	h1 := NewHandler(itemSvc, zap.NewNop())
	h1.SetCharacterRepository(charRepo)
	h1.SetStatFeatureRepository(fRepo)

	if _, err := h1.BuySendCombine(rpcCtx, []interface{}{"0", false, false, false}); err != nil {
		t.Fatalf("BuySendCombine failed: %v", err)
	}
	for _, cmd := range tr.cmds {
		if cmd.method == "onAddItem" || cmd.method == "onAddCharactorSlot" {
			if _, isMap := cmd.args[0].(map[string]interface{}); !isMap {
				t.Fatalf("%s expected BuildClientItemDTO map, got %T", cmd.method, cmd.args[0])
			}
		}
	}

	h2 := NewHandler(itemSvc, zap.NewNop())
	h2.SetCharacterRepository(charRepo)
	h2.SetStatFeatureRepository(fRepo)
	if cnt := h2.getSendCombineBuyCount(ctxBg, 7, "0"); cnt != 1 {
		t.Fatalf("expected hydrated sendCombine buy count = 1 after restart, got %d", cnt)
	}

	claim1Raw, err := h2.FindBackXiuXing(rpcCtx, []interface{}{float64(2)})
	if err != nil {
		t.Fatalf("FindBackXiuXing error: %v", err)
	}
	claim1 := claim1Raw.(map[string]interface{})
	if claim1["flag"] != true || claim1["exp"].(int64) <= 0 {
		t.Fatalf("expected first FindBack claim ok, got %#v", claim1)
	}

	h3 := NewHandler(itemSvc, zap.NewNop())
	h3.SetCharacterRepository(charRepo)
	h3.SetStatFeatureRepository(fRepo)
	claimDupRaw, _ := h3.FindBackXiuXing(rpcCtx, []interface{}{float64(2)})
	claimDup := claimDupRaw.(map[string]interface{})
	if claimDup["flag"] != false || claimDup["exp"].(int64) != 0 {
		t.Fatalf("expected duplicate FindBack after restart rejected, got %#v", claimDup)
	}

	charRepo.character.Gold = 0
	expBefore := charRepo.character.Experience
	claimPoorRaw, _ := h3.FindBackPanJun(rpcCtx, []interface{}{float64(2)})
	claimPoor := claimPoorRaw.(map[string]interface{})
	if claimPoor["flag"] != false || charRepo.character.Experience != expBefore {
		t.Fatalf("expected insufficient gold rejected without granting EXP, got %#v expBefore=%d expAfter=%d",
			claimPoor, expBefore, charRepo.character.Experience)
	}
}

func TestOnlineRewardState_ConcurrentRaceSafeAndPersistedDTO(t *testing.T) {
	ctxBg := context.Background()
	fRepo := newActFix21FeatureRepo()
	itemSvc := appitem.NewService(newFakeSendCombineItemRepo(), zap.NewNop())

	tr := &actFix21Transport{}
	conn := rtmp.NewConnection(2, nil, rtmp.NewRPCDispatcher(zap.NewNop()), zap.NewNop())
	conn.SetTransport(tr)

	h := NewHandler(itemSvc, zap.NewNop())
	h.SetStatFeatureRepository(fRepo)

	state := h.getRewardState(ctxBg, 15)
	state.mu.Lock()
	state.StartTime = gametime.Now().Add(-120 * time.Second)
	state.IsClaimedDate = gametime.DayKey(gametime.Now())
	state.mu.Unlock()

	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			h.SendNextOnlineReward(conn, 15)
			if idx%2 == 0 {
				_, _ = h.TakeNewGift(&rtmp.RPCContext{Context: ctxBg, ConnID: 2, CharacterID: "15", Connection: conn}, nil)
			}
		}(i)
	}
	wg.Wait()

	for _, cmd := range tr.cmds {
		if cmd.method == "onAddItem" || cmd.method == "onAddCharactorSlot" {
			if _, isMap := cmd.args[0].(map[string]interface{}); !isMap {
				t.Fatalf("online reward %s expected BuildClientItemDTO map, got %T", cmd.method, cmd.args[0])
			}
		}
	}

	hRestarted := NewHandler(itemSvc, zap.NewNop())
	hRestarted.SetStatFeatureRepository(fRepo)
	stAfter := hRestarted.getRewardState(ctxBg, 15)
	stAfter.mu.Lock()
	stepAfter := stAfter.StepIndex
	stAfter.mu.Unlock()
	if stepAfter < 1 {
		t.Fatalf("expected persisted online reward StepIndex >= 1 after restart, got %d", stepAfter)
	}
}
