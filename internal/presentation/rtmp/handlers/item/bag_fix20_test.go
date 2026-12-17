// Regression test for FIX_20.4 recognizing pet skill books (type 506) as pet bag items.
package item

import (
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

func TestIsPetItem_IncludesSkillBookType506(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	if err := mgr.GetCache().LoadTable("TBL_ITEM_TEMPLATE", []json.RawMessage{
		json.RawMessage(`{"id":9506,"name":"Sách Pet","type":506}`),
	}); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	svc := appitem.NewService(nil, zap.NewNop())
	svc.SetGameDataManager(mgr)
	h := &Handler{itemService: svc}

	if !h.isPetItem(&domainitem.Item{TemplateID: 9506, SlotType: domainitem.SlotTypeBag}) {
		t.Fatalf("expected item template type 506 to be treated as pet item")
	}
}
