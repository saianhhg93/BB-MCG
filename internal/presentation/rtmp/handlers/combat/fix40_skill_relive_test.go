// FIX_40 regression tests for skill learn position parsing and relive item fallback.
// Open-sourced by BaoLT
package combat

import (
	"context"
	"strings"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type fix40CallbackRecorder struct {
	calls []callbackCall
}

func (r *fix40CallbackRecorder) SendCallback(method string, args ...interface{}) error {
	r.calls = append(r.calls, callbackCall{method: method, args: args})
	return nil
}

func (r *fix40CallbackRecorder) GetBattleID() string {
	return ""
}

type fix40CaptureTransport struct {
	rec *fix40CallbackRecorder
}

func (t *fix40CaptureTransport) WriteCommand(ctx context.Context, method string, args []interface{}) error {
	t.rec.calls = append(t.rec.calls, callbackCall{method: method, args: args})
	return nil
}

func (t *fix40CaptureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *fix40CaptureTransport) WriteResult(ctx context.Context, txID int64, result interface{}) error {
	return nil
}

func (t *fix40CaptureTransport) WriteError(ctx context.Context, txID int64, err error) error {
	return nil
}

func (t *fix40CaptureTransport) Kind() string {
	return "mock"
}

func (t *fix40CaptureTransport) Close() error {
	return nil
}

type fix40CharRepo struct {
	domainchar.Repository
	chars map[int64]*domainchar.Character
}

func (r *fix40CharRepo) FindByID(ctx context.Context, id int64) (*domainchar.Character, error) {
	char, ok := r.chars[id]
	if !ok {
		return nil, pkgerrors.ErrNotFound
	}
	return char, nil
}

func (r *fix40CharRepo) Update(ctx context.Context, char *domainchar.Character) error {
	if r.chars == nil {
		r.chars = make(map[int64]*domainchar.Character)
	}
	copyChar := *char
	r.chars[char.ID] = &copyChar
	return nil
}

func (r *fix40CharRepo) UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error {
	if char, ok := r.chars[id]; ok && char != nil {
		char.MapID = pos.MapID
		char.PosX = pos.X
		char.PosY = pos.Y
		char.Direction = pos.Direction
	}
	return nil
}

type fix40ItemRepo struct {
	domainitem.Repository
	items map[int64]*domainitem.Item
}

func (r *fix40ItemRepo) FindByID(ctx context.Context, id int64) (*domainitem.Item, error) {
	item, ok := r.items[id]
	if !ok {
		return nil, pkgerrors.ErrNotFound
	}
	return item, nil
}

func (r *fix40ItemRepo) FindByCharacterID(ctx context.Context, characterID int64) ([]*domainitem.Item, error) {
	result := make([]*domainitem.Item, 0)
	for _, item := range r.items {
		if item.CharacterID == characterID {
			result = append(result, item)
		}
	}
	return result, nil
}

func (r *fix40ItemRepo) FindEquipped(ctx context.Context, characterID int64) ([]*domainitem.Item, error) {
	return nil, nil
}

func (r *fix40ItemRepo) FindByCharacterAndSlotType(ctx context.Context, characterID int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
	result := make([]*domainitem.Item, 0)
	for _, item := range r.items {
		if item.CharacterID == characterID && item.SlotType == slotType {
			result = append(result, item)
		}
	}
	return result, nil
}

func (r *fix40ItemRepo) Save(ctx context.Context, item *domainitem.Item) error {
	if r.items == nil {
		r.items = make(map[int64]*domainitem.Item)
	}
	copyItem := *item
	r.items[item.ID] = &copyItem
	return nil
}

func (r *fix40ItemRepo) Update(ctx context.Context, it *domainitem.Item) error {
	if r.items == nil {
		r.items = make(map[int64]*domainitem.Item)
	}
	r.items[it.ID] = it
	return nil
}

func (r *fix40ItemRepo) UpdateStack(ctx context.Context, id int64, stackCount int) error {
	item, ok := r.items[id]
	if !ok {
		return pkgerrors.ErrNotFound
	}
	item.StackCount = stackCount
	return nil
}

func (r *fix40ItemRepo) Delete(ctx context.Context, id int64) error {
	delete(r.items, id)
	return nil
}

func fix40NewHandler(charRepo *fix40CharRepo, itemRepo *fix40ItemRepo) *Handler {
	return &Handler{
		charService: appchar.NewService(charRepo, zap.NewNop()),
		itemService: appitem.NewService(itemRepo, zap.NewNop()),
		logger:      zap.NewNop(),
	}
}

func fix40NewContext(rec *fix40CallbackRecorder) *rtmp.RPCContext {
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("1")
	conn.SetTransport(&fix40CaptureTransport{rec: rec})
	return &rtmp.RPCContext{
		Context:     context.Background(),
		CharacterID: "1",
		Connection:  conn,
	}
}

func fix40FindCall(calls []callbackCall, method string) (callbackCall, bool) {
	for _, call := range calls {
		if call.method == method {
			return call, true
		}
	}
	return callbackCall{}, false
}

func fix40RequireUPP(t *testing.T, rec *fix40CallbackRecorder) map[string]interface{} {
	t.Helper()
	call, ok := fix40FindCall(rec.calls, "onUPP")
	if !ok {
		t.Fatalf("expected onUPP callback, got %v", rec.calls)
	}
	if len(call.args) == 0 {
		t.Fatalf("onUPP callback missing payload")
	}
	payload, ok := call.args[0].(map[string]interface{})
	if !ok {
		t.Fatalf("onUPP payload type = %T", call.args[0])
	}
	hp, ok := payload["currentHp"].(int)
	if !ok || hp <= 0 {
		t.Fatalf("onUPP currentHp = %v", payload["currentHp"])
	}
	return payload
}

func fix40IntPtr(v int) *int {
	return &v
}

func TestFix40_ParseSkillLearnPosition_H5AndFlashCompat(t *testing.T) {
	cases := []struct {
		name         string
		args         []interface{}
		wantPos      *int
		wantProvided bool
	}{
		{name: "empty string", args: []interface{}{2268.0, ""}, wantPos: nil, wantProvided: false},
		{name: "string position", args: []interface{}{2268.0, "3"}, wantPos: fix40IntPtr(3), wantProvided: true},
		{name: "float position", args: []interface{}{2268.0, float64(5)}, wantPos: fix40IntPtr(5), wantProvided: true},
		{name: "nil position", args: []interface{}{2268.0, nil}, wantPos: nil, wantProvided: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pos, provided, err := parseSkillLearnPosition(tc.args)
			if err != nil {
				t.Fatalf("parseSkillLearnPosition error = %v", err)
			}
			if provided != tc.wantProvided {
				t.Fatalf("provided = %v, want %v", provided, tc.wantProvided)
			}
			if tc.wantPos == nil {
				if pos != nil {
					t.Fatalf("pos = %v, want nil", *pos)
				}
			} else {
				if pos == nil || *pos != *tc.wantPos {
					t.Fatalf("pos = %v, want %d", pos, *tc.wantPos)
				}
			}
		})
	}

	intCases := []struct {
		name string
		raw  interface{}
		want int
	}{
		{name: "float64", raw: float64(2268), want: 2268},
		{name: "int", raw: 2268, want: 2268},
		{name: "int64", raw: int64(2268), want: 2268},
		{name: "string", raw: "2268", want: 2268},
	}
	for _, tc := range intCases {
		t.Run("parseFlexibleSkillInt_"+tc.name, func(t *testing.T) {
			got, ok := parseFlexibleSkillInt(tc.raw)
			if !ok || got != tc.want {
				t.Fatalf("parseFlexibleSkillInt(%v) = (%d, %v), want (%d, true)", tc.raw, got, ok, tc.want)
			}
		})
	}
}

func TestFix40_ReliveUseItem_ConsumesStandInDollInBag(t *testing.T) {
	char := &domainchar.Character{
		ID:        1,
		CurrentHP: 0,
		CurrentMP: 0,
		MaxHP:     100,
		MaxMP:     50,
		Gold:      0,
	}
	doll := &domainitem.Item{
		ID:          100,
		CharacterID: 1,
		TemplateID:  standInDollTemplateID,
		SlotType:    domainitem.SlotTypeBag,
		StackCount:  2,
	}
	charRepo := &fix40CharRepo{chars: map[int64]*domainchar.Character{1: char}}
	itemRepo := &fix40ItemRepo{items: map[int64]*domainitem.Item{100: doll}}
	h := fix40NewHandler(charRepo, itemRepo)
	rec := &fix40CallbackRecorder{}
	ctx := fix40NewContext(rec)

	result, err := h.ReliveUseItem(ctx, []interface{}{})
	if err != nil {
		t.Fatalf("ReliveUseItem error = %v", err)
	}
	resp, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("response type = %T", result)
	}
	if resp["success"] != true || resp["mode"] != "item" {
		t.Fatalf("response = %v", resp)
	}
	if itemRepo.items[100].StackCount != 1 {
		t.Fatalf("doll stack = %d, want 1", itemRepo.items[100].StackCount)
	}
	stored := charRepo.chars[1]
	if stored.CurrentHP <= 0 {
		t.Fatalf("stored currentHp = %d, want > 0", stored.CurrentHP)
	}
	if _, ok := fix40FindCall(rec.calls, "onAddCharactorSlot"); !ok {
		t.Fatalf("expected onAddCharactorSlot callback, got %v", rec.calls)
	}
	fix40RequireUPP(t, rec)
}

func TestFix40_ReliveUseItem_AutoBuysWith18GoldWhenNoDoll(t *testing.T) {
	char := &domainchar.Character{
		ID:        1,
		CurrentHP: 0,
		CurrentMP: 0,
		MaxHP:     100,
		MaxMP:     50,
		Gold:      50,
	}
	charRepo := &fix40CharRepo{chars: map[int64]*domainchar.Character{1: char}}
	itemRepo := &fix40ItemRepo{items: map[int64]*domainitem.Item{}}
	h := fix40NewHandler(charRepo, itemRepo)
	rec := &fix40CallbackRecorder{}
	ctx := fix40NewContext(rec)

	result, err := h.ReliveUseItem(ctx, []interface{}{})
	if err != nil {
		t.Fatalf("ReliveUseItem error = %v", err)
	}
	resp, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("response type = %T", result)
	}
	if resp["success"] != true || resp["mode"] != "gold" {
		t.Fatalf("response = %v", resp)
	}
	stored := charRepo.chars[1]
	if stored.Gold != 32 {
		t.Fatalf("stored gold = %d, want 32", stored.Gold)
	}
	if stored.CurrentHP <= 0 {
		t.Fatalf("stored currentHp = %d, want > 0", stored.CurrentHP)
	}
	if _, ok := fix40FindCall(rec.calls, "onMinusMoney"); !ok {
		t.Fatalf("expected onMinusMoney callback, got %v", rec.calls)
	}
	payload := fix40RequireUPP(t, rec)
	if gold, ok := payload["gold"].(int64); !ok || gold != 32 {
		t.Fatalf("onUPP gold = %v, want 32", payload["gold"])
	}
}

func TestFix40_ReliveUseItem_InsufficientGoldFallsBackToSafeNoLoop(t *testing.T) {
	char := &domainchar.Character{
		ID:        1,
		CurrentHP: 0,
		CurrentMP: 0,
		MaxHP:     100,
		MaxMP:     50,
		Gold:      5,
	}
	charRepo := &fix40CharRepo{chars: map[int64]*domainchar.Character{1: char}}
	itemRepo := &fix40ItemRepo{items: map[int64]*domainitem.Item{}}
	h := fix40NewHandler(charRepo, itemRepo)
	rec := &fix40CallbackRecorder{}
	ctx := fix40NewContext(rec)

	result, err := h.ReliveUseItem(ctx, []interface{}{})
	if err != nil {
		t.Fatalf("ReliveUseItem error = %v", err)
	}
	resp, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("response type = %T", result)
	}
	if resp["success"] != false || resp["error"] != "insufficient_gold" || resp["mode"] != "safe_fallback" {
		t.Fatalf("response = %v", resp)
	}
	stored := charRepo.chars[1]
	if stored.Gold != 5 {
		t.Fatalf("stored gold = %d, want 5", stored.Gold)
	}
	if stored.CurrentHP <= 0 {
		t.Fatalf("stored currentHp = %d, want > 0", stored.CurrentHP)
	}
	msgCall, ok := fix40FindCall(rec.calls, "onSystemMidMsg")
	if !ok {
		t.Fatalf("expected onSystemMidMsg callback, got %v", rec.calls)
	}
	if len(msgCall.args) == 0 {
		t.Fatalf("onSystemMidMsg missing message")
	}
	msg, ok := msgCall.args[0].(string)
	if !ok || strings.TrimSpace(msg) == "" {
		t.Fatalf("onSystemMidMsg message = %v", msgCall.args[0])
	}
	fix40RequireUPP(t, rec)
	if _, ok := fix40FindCall(rec.calls, "onCharTeleport"); !ok {
		t.Fatalf("expected onCharTeleport callback, got %v", rec.calls)
	}
}