// FIX_55: the blood bag and the maze heal towards the maximum with everything worn, never down to the ungeared one.
package combat

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX55_RecoveryUsesTheGearedMaximum(t *testing.T) {
	gear := &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 5000, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, StackCount: 1,
		Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 1966083, "mainProp2": 2, "mainPropNum2": 500000}}
	chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Level: 80, CurrentHP: 1733748, CurrentMP: 400000})
	h := &Handler{charService: appchar.NewService(chars, zap.NewNop()), itemService: appitem.NewService(memrepo.NewItems(gear), zap.NewNop()), logger: zap.NewNop()}
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: rtmp.NewConnection(1, nil, nil, zap.NewNop())}
	if _, err := h.UseBloodBag(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got := chars.Get(1); got.CurrentHP != 1734248 || got.CurrentMP != 400500 {
		t.Fatalf("blood bag: hp %d mp %d, want +500 each", got.CurrentHP, got.CurrentMP)
	}
	if _, err := h.MazeRecover(ctx, []interface{}{float64(100)}); err != nil {
		t.Fatal(err)
	}
	if got := chars.Get(1).CurrentHP; got != 1734348 {
		t.Fatalf("maze: hp %d, want 1734348", got)
	}
}
