// Regression tests verifying live onUPP and onInitViewProp pushes across all Stone Seal mutators.
package stoneseal

import (
	"context"
	"sync"
	"testing"

	appstoneseal "mcgame-server/internal/application/stoneseal"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type capturedCmd struct {
	method string
	args   []interface{}
}

type captureTransport struct {
	mu   sync.Mutex
	cmds []capturedCmd
}

func (t *captureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, capturedCmd{method: method, args: args})
	return nil
}

func (t *captureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *captureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *captureTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *captureTransport) Kind() string                                         { return "ws" }
func (t *captureTransport) Close() error                                         { return nil }

func (t *captureTransport) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = nil
}

func (t *captureTransport) countMethod(method string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := 0
	for _, c := range t.cmds {
		if c.method == method {
			n++
		}
	}
	return n
}

func (t *captureTransport) lastPayload(method string) map[string]interface{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i := len(t.cmds) - 1; i >= 0; i-- {
		if t.cmds[i].method == method && len(t.cmds[i].args) > 0 {
			if m, ok := t.cmds[i].args[0].(map[string]interface{}); ok {
				return m
			}
		}
	}
	return nil
}

type fakeStatRefresh struct {
	atkBonus int
}

func (f *fakeStatRefresh) ApplyCharacterElementState(context.Context, *domainchar.Character) {}
func (f *fakeStatRefresh) ApplyCharacterMakerSetState(context.Context, *domainchar.Character) {}
func (f *fakeStatRefresh) AggregateEquipmentStats(context.Context, int64) domainchar.EquipmentStatBonuses {
	b := domainchar.NewEquipmentStatBonuses()
	b.AddFlat(domainchar.PropAttack, f.atkBonus)
	return b
}

type fakeCharLoader struct {
	char *domainchar.Character
}

func (f *fakeCharLoader) GetByID(context.Context, int64) (*domainchar.Character, error) {
	cp := *f.char
	return &cp, nil
}

type fakeCharRepo struct {
	char *domainchar.Character
}

func (f *fakeCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (f *fakeCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	cp := *f.char
	return &cp, nil
}
func (f *fakeCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (f *fakeCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (f *fakeCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (f *fakeCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	cp := *c
	f.char = &cp
	return nil
}
func (f *fakeCharRepo) Delete(context.Context, int64) error                  { return nil }
func (f *fakeCharRepo) ExistsByName(context.Context, string) (bool, error)   { return false, nil }
func (f *fakeCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (f *fakeCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }

type fakeFeatureRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (f *fakeFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (f *fakeFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (f *fakeFeatureRepo) ListCharacterFeatureStates(_ context.Context, _ int64) ([]*domainfeature.CharacterFeatureState, error) {
	out := make([]*domainfeature.CharacterFeatureState, 0, len(f.states))
	for _, st := range f.states {
		out = append(out, st)
	}
	return out, nil
}
func (f *fakeFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if f.states == nil {
		f.states = map[string]*domainfeature.CharacterFeatureState{}
	}
	f.states[st.FeatureKey] = st
	return nil
}
func (f *fakeFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (f *fakeFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (f *fakeFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (f *fakeFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type fakeItemPort struct {
	nextID int64
	items  map[int64]*domainitem.Item
}

func (f *fakeItemPort) GetItemByID(_ context.Context, _ int64, itemID int64) (*domainitem.Item, error) {
	return f.items[itemID], nil
}

func (f *fakeItemPort) ConsumeItemStackByID(_ context.Context, _ int64, itemID int64, count int) (*domainitem.Item, bool, error) {
	it := f.items[itemID]
	if it == nil {
		return nil, false, nil
	}
	it.StackCount -= count
	if it.StackCount <= 0 {
		delete(f.items, itemID)
		return it, true, nil
	}
	return it, false, nil
}

func (f *fakeItemPort) AddItemWithBind(_ context.Context, charID int64, templateID int, itemType domainitem.ItemType, stackCount int, isBound bool) (*domainitem.Item, error) {
	f.nextID++
	it := domainitem.NewItem(charID, templateID, itemType, domainitem.SlotTypeBag, 0)
	it.ID = f.nextID
	it.StackCount = stackCount
	it.IsBound = isBound
	f.items[it.ID] = it
	return it, nil
}

func (f *fakeItemPort) IsDiamondItem(templateID int) bool {
	return templateID == 9001
}

func TestStoneSealMutatorsPushLiveStatRefresh(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "Sealer", 1, 0)
	char.ID = 701
	char.Gold = 50000
	char.StoneSealPoint = 500000
	char.Attack = 100

	featureRepo := &fakeFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	charRepo := &fakeCharRepo{char: char}
	stone := domainitem.NewItem(701, 6101, domainitem.ItemTypeMaterial, domainitem.SlotTypeBag, 0)
	stone.ID = 11
	stone.StackCount = 5
	itemPort := &fakeItemPort{nextID: 20, items: map[int64]*domainitem.Item{11: stone}}

	svc := appstoneseal.NewService(featureRepo, charRepo, itemPort, zap.NewNop())
	h := NewHandler(svc, zap.NewNop())
	statSvc := &fakeStatRefresh{atkBonus: 42}
	h.SetItemService(statSvc)
	h.SetCharacterService(&fakeCharLoader{char: char})

	tr := &captureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetCharacter("701")
	ctx := &rtmp.RPCContext{ConnID: 1, CharacterID: "701", Context: context.Background(), Connection: conn}

	mustFlagTrue := func(name string, res interface{}, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s err=%v", name, err)
		}
		m, ok := res.(map[string]interface{})
		if !ok || m["flag"] != true {
			t.Fatalf("%s unexpected resp: %#v", name, res)
		}
		if tr.countMethod("onUPP") != 1 || tr.countMethod("onInitViewProp") != 1 {
			t.Fatalf("%s expected 1 onUPP + 1 onInitViewProp, got upp=%d view=%d",
				name, tr.countMethod("onUPP"), tr.countMethod("onInitViewProp"))
		}
		if tr.lastPayload("onUPP") == nil {
			t.Fatalf("%s missing onUPP payload", name)
		}
		tr.reset()
	}

	res, err := h.Bore(ctx, []interface{}{float64(1), float64(1), float64(1)})
	mustFlagTrue("Bore1", res, err)
	res, err = h.Bore(ctx, []interface{}{float64(1), float64(2), float64(1)})
	mustFlagTrue("Bore2", res, err)
	res, err = h.SetStone(ctx, []interface{}{float64(1), float64(1), float64(11)})
	mustFlagTrue("SetStone", res, err)
	res, err = h.SwapStone(ctx, []interface{}{float64(1), float64(1), float64(2)})
	mustFlagTrue("SwapStone", res, err)
	res, err = h.Succinct(ctx, []interface{}{float64(1), float64(1)})
	mustFlagTrue("Succinct", res, err)
	res, err = h.RemoveStone(ctx, []interface{}{float64(1), float64(2)})
	mustFlagTrue("RemoveStone", res, err)
	res, err = h.RemoveAllStone(ctx, []interface{}{float64(1)})
	mustFlagTrue("RemoveAllStone", res, err)
}
