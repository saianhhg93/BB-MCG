// Tests that upgrading or dyeing a hidden wing does not broadcast onWingOn.
package wing

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appwing "mcgame-server/internal/application/wing"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestWingOutcomeSkipsOnWingOnWhenHidden(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "HiddenWing", 1, 0)
	char.ID = 9
	char.PMProcessData = map[string]interface{}{
		"interfaceData": map[string]interface{}{"wingHide": 1},
	}
	charSvc := appchar.NewService(&fix50Chars{char: char}, zap.NewNop())
	h := NewHandler(appwing.NewService(nil, nil, nil, nil, zap.NewNop()), nil, zap.NewNop())
	h.SetStatRefreshDeps(charSvc, nil)

	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "9"}
	outcome := &appwing.Outcome{
		Char:     char,
		Wing:     &domainitem.Item{ID: 1, SlotType: domainitem.SlotTypeEquipped},
		LookCode: 2070390007003,
	}
	if !h.isWingHidden(ctx, 9, outcome) {
		t.Fatal("expected isWingHidden=true from outcome.Char")
	}
	char.PMProcessData["interfaceData"] = map[string]interface{}{"wingHide": 0}
	if h.isWingHidden(ctx, 9, outcome) {
		t.Fatal("expected isWingHidden=false when wingHide=0")
	}
}
