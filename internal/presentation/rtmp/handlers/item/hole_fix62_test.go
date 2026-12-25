// FIX_62(A): getHoleNum returns 0/false for magic weapon artifacts (kind = 8).
package item

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX62A_GetHoleNumRejectsArtifact(t *testing.T) {
	repo := memrepo.NewItems(&domainitem.Item{
		ID:          296,
		CharacterID: 1,
		TemplateID:  2300,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   14,
		StackCount:  1,
		IsBound:     true,
		Properties:  map[string]interface{}{"t1": 4802, "t2": 4808, "t3": 4867},
	})
	svc := appitem.NewService(repo, zap.NewNop())
	svc.SetGameDataManager(memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {`{"id":2300,"kind":8,"type":800,"position":15,"reqLevel":50}`},
	}))
	h := &Handler{itemService: svc}
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1"}

	raw, err := h.GetHoleNum(ctx, []interface{}{float64(296)})
	if err != nil {
		t.Fatalf("GetHoleNum: %v", err)
	}
	res := raw.(map[string]interface{})
	if res["holeNum"] != 0 || res["flag"] != false {
		t.Fatalf("GetHoleNum = %#v, want holeNum=0 flag=false", res)
	}
}
