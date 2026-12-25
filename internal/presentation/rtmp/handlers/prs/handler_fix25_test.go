// Unit tests for FIX_25 PRS RTMP handlers: initial tid="1", FreeCollect/AddSoulTreeLvl/GoldCollectThree/SwapChip callbacks and error messages.
package prs

import (
	"context"
	"encoding/json"
	"math/rand"
	"testing"

	appprs "mcgame-server/internal/application/prs"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmpmsg "mcgame-server/pkg/rtmp/message"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type prsCapturedCallback struct {
	name string
	args []interface{}
}

type prsCaptureTransport struct {
	callbacks []prsCapturedCallback
	results   []int64
}

func (t *prsCaptureTransport) WriteCommand(_ context.Context, name string, args []interface{}) error {
	t.callbacks = append(t.callbacks, prsCapturedCallback{name: name, args: args})
	return nil
}

func (t *prsCaptureTransport) WriteCommandSync(_ context.Context, name string, args []interface{}) error {
	t.callbacks = append(t.callbacks, prsCapturedCallback{name: name, args: args})
	return nil
}

func (t *prsCaptureTransport) WriteResult(_ context.Context, txID int64, _ interface{}) error {
	t.results = append(t.results, txID)
	return nil
}

func (t *prsCaptureTransport) WriteError(_ context.Context, _ int64, _ error) error { return nil }
func (t *prsCaptureTransport) Kind() string                                         { return "rtmp" }
func (t *prsCaptureTransport) Close() error                                         { return nil }

func (t *prsCaptureTransport) count(name string) int {
	n := 0
	for _, c := range t.callbacks {
		if c.name == name {
			n++
		}
	}
	return n
}

func (t *prsCaptureTransport) findFirst(name string) (prsCapturedCallback, bool) {
	for _, c := range t.callbacks {
		if c.name == name {
			return c, true
		}
	}
	return prsCapturedCallback{}, false
}

func (t *prsCaptureTransport) reset() {
	t.callbacks = nil
	t.results = nil
}

type memPRSFeatureRepo struct {
	states map[int64][]*domainfeature.CharacterFeatureState
}

func (r *memPRSFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	return r.states[charID], nil
}

func (r *memPRSFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	list := r.states[st.CharacterID]
	for i, existing := range list {
		if existing.FeatureKey == st.FeatureKey {
			list[i] = st
			r.states[st.CharacterID] = list
			return nil
		}
	}
	r.states[st.CharacterID] = append(list, st)
	return nil
}

func (r *memPRSFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *memPRSFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *memPRSFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *memPRSFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *memPRSFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *memPRSFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type memPRSCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *memPRSCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *memPRSCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c
	return nil
}
func (r *memPRSCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *memPRSCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *memPRSCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *memPRSCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *memPRSCharRepo) Delete(context.Context, int64) error                 { return nil }
func (r *memPRSCharRepo) ExistsByName(context.Context, string) (bool, error)  { return false, nil }
func (r *memPRSCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *memPRSCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *memPRSCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

func newPRSHarness(t *testing.T, char *domainchar.Character) (*Handler, *rtmp.RPCDispatcher, *rtmp.Connection, *prsCaptureTransport) {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	_ = mgr.GetCache().LoadTable(models.TablePrsTree, []json.RawMessage{
		json.RawMessage(`{"id":1,"cost_stone":230,"next_id":2,"level":1}`),
		json.RawMessage(`{"id":2,"cost_stone":305,"next_id":3,"level":2}`),
		json.RawMessage(`{"id":3,"cost_stone":0,"next_id":0,"level":3}`),
	})
	_ = mgr.GetCache().LoadTable(models.TablePrsChip, []json.RawMessage{
		json.RawMessage(`{"id":1,"cost_crystal":200,"show_id":1}`),
		json.RawMessage(`{"id":2,"cost_crystal":200,"show_id":2}`),
		json.RawMessage(`{"id":3,"cost_crystal":200,"show_id":3}`),
	})
	_ = mgr.GetCache().LoadTable(models.TablePrsShow, []json.RawMessage{
		json.RawMessage(`{"id":1,"need_chip_id":1,"need_num":10,"limit_type":0}`),
	})

	featRepo := &memPRSFeatureRepo{states: map[int64][]*domainfeature.CharacterFeatureState{}}
	charRepo := &memPRSCharRepo{chars: map[int64]*domainchar.Character{char.ID: char}}
	svc := appprs.NewService(featRepo, charRepo, mgr, zap.NewNop())
	svc.SetRandSource(rand.NewSource(7))
	h := NewHandler(svc, zap.NewNop())

	dispatcher := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(dispatcher)

	tr := &prsCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, dispatcher, zap.NewNop())
	conn.SetCharacter("101")
	conn.SetTransport(tr)
	return h, dispatcher, conn, tr
}

func TestPRSHandler_InitFreeCollectUpgradeAndSwapFlow(t *testing.T) {
	char := &domainchar.Character{
		ID:            101,
		Gold:          2000,
		RealSoulWater: 1,
		RealSoulStone: 205,
	}
	h, _, conn, tr := newPRSHarness(t, char)
	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		ConnID:      1,
		CharacterID: "",
		Connection:  conn,
	}

	panelRaw, err := h.InitPanel(ctx, []interface{}{float64(101)})
	if err != nil {
		t.Fatalf("InitPanel error: %v", err)
	}
	panel := panelRaw.(map[string]interface{})
	if panel["tid"] != "1" {
		t.Fatalf("initial tid = %v, want \"1\"", panel["tid"])
	}

	if _, err := h.AddSoulTreeLvl(ctx, []interface{}{float64(101)}); err != nil {
		t.Fatalf("AddSoulTreeLvl error: %v", err)
	}
	if tr.count("onSystemMidMsg") != 1 {
		t.Fatalf("expected onSystemMidMsg for insufficient stone (205 < 230), callbacks=%+v", tr.callbacks)
	}
	tr.reset()

	if _, err := h.FreeCollect(ctx, []interface{}{float64(101)}); err != nil {
		t.Fatalf("FreeCollect error: %v", err)
	}
	if char.RealSoulWater != 0 || char.RealSoulStone != 230 {
		t.Fatalf("after FreeCollect water=%d stone=%d, want 0/230", char.RealSoulWater, char.RealSoulStone)
	}
	if tr.count("onMinusMoney") != 1 || tr.count("onAddMoney") != 1 || tr.count("onUPP") != 1 || tr.count("updatePRSChipBag") != 1 || tr.count("updatePRSPanel") != 1 {
		t.Fatalf("expected full FreeCollect callbacks, got %+v", tr.callbacks)
	}
	tr.reset()

	if _, err := h.AddSoulTreeLvl(ctx, []interface{}{float64(101)}); err != nil {
		t.Fatalf("AddSoulTreeLvl after FreeCollect error: %v", err)
	}
	if char.RealSoulStone != 0 {
		t.Fatalf("stone after upgrade 1->2 = %d, want 0", char.RealSoulStone)
	}
	cb, ok := tr.findFirst("updatePRSPanel")
	if !ok {
		t.Fatalf("expected updatePRSPanel after AddSoulTreeLvl")
	}
	if cb.args[0].(map[string]interface{})["tid"] != "2" {
		t.Fatalf("expected tid=2 after upgrade, got %+v", cb.args[0])
	}
	if tr.count("onMinusMoney") != 1 || tr.count("onUPP") != 1 {
		t.Fatalf("expected stone deduction callbacks, got %+v", tr.callbacks)
	}
	tr.reset()

	if _, err := h.GoldCollectThree(ctx, []interface{}{float64(101)}); err != nil {
		t.Fatalf("GoldCollectThree error: %v", err)
	}
	if char.Gold != 2000-888 || char.RealSoulStone != 150 {
		t.Fatalf("after GoldCollectThree gold=%d stone=%d, want 1112/150", char.Gold, char.RealSoulStone)
	}
	if tr.count("onMinusMoney") != 1 || tr.count("onGetPRSChip") < 1 || tr.count("updatePRSPanel") != 1 {
		t.Fatalf("expected GoldCollectThree callbacks and >=1 chip, got %+v", tr.callbacks)
	}
	tr.reset()

	char.RealSoulCrystal = 1000
	for i := 0; i < 3; i++ {
		if _, err := h.ExchangeChip(ctx, []interface{}{float64(101), float64(i + 1)}); err != nil {
			t.Fatalf("ExchangeChip(%d): %v", i+1, err)
		}
	}
	stateData, err := h.InitPanel(ctx, []interface{}{float64(101)})
	if err != nil {
		t.Fatalf("InitPanel before move: %v", err)
	}
	chipBag := stateData.(map[string]interface{})["chipBag"].(map[string]interface{})
	excSlot := 1
	for posStr, slotRaw := range chipBag {
		slotMap := slotRaw.(map[string]interface{})
		cid := slotMap["chipId"].(int)
		if cid >= 1 && cid <= 3 && excSlot <= 3 {
			if _, err := h.MoveChip(ctx, []interface{}{float64(101), posStr, float64(excSlot), float64(1)}); err != nil {
				t.Fatalf("MoveChip(%s->%d): %v", posStr, excSlot, err)
			}
			excSlot++
		}
	}
	tr.reset()

	if err := conn.OnUnknownCommandMessage(0, &rtmpmsg.CommandMessage{
		CommandName:   "swapPRSChip",
		TransactionID: 55,
		DecodedArgs:   []interface{}{float64(101)},
	}); err != nil {
		t.Fatalf("dispatcher swapPRSChip error: %v", err)
	}
	if tr.count("updatePRSExcBag") != 1 || tr.count("updatePRSChipBag") != 1 || tr.count("updatePRSPanel") != 1 || tr.count("onGetPRSChip") != 1 {
		t.Fatalf("expected SwapChip callbacks, got %+v", tr.callbacks)
	}
	if err := conn.OnUnknownCommandMessage(0, &rtmpmsg.CommandMessage{
		CommandName:   "initPRSPanel",
		TransactionID: 56,
		DecodedArgs:   []interface{}{float64(101)},
	}); err != nil {
		t.Fatalf("dispatcher initPRSPanel error: %v", err)
	}
	if len(tr.results) != 1 || tr.results[0] != 56 {
		t.Fatalf("expected _result for txID=56 on initPRSPanel, got %v", tr.results)
	}
}
