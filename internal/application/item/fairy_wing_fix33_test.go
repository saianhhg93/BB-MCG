// FIX_33 Bugs 2 & 6 tests verifying Fairy award type 86 and 0-based Wing display colors.
package item

import (
	"context"
	"encoding/json"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type stubFairyGranter struct {
	adopted []int
}

func (g *stubFairyGranter) Adopt(_ context.Context, _ int64, tid int) (map[string]interface{}, error) {
	g.adopted = append(g.adopted, tid)
	return map[string]interface{}{"tid": tid, "name": "Miya"}, nil
}

func TestFIX33_FairyBoxAwardType86(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	bBox, _ := json.Marshal(models.ItemTemplateTemplate{ID: 3609, Name: "Túi Quà Miya", Type: 550, UseType: 1})
	_ = mgr.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{bBox})
	bAward, _ := json.Marshal(models.ItemAwardTemplate{ID: 190007, ItemID: 3609, AwardID: 7, Type: awardTypeFairy, Count: 1, Rate: 10000})
	_ = mgr.GetCache().LoadTable(models.TableItemAward, []json.RawMessage{bAward})

	svc := NewService(newItemServiceTestRepo(), zap.NewNop())
	svc.SetGameDataManager(mgr)
	fg := &stubFairyGranter{}
	svc.SetFairyGranter(fg)

	char := character.NewCharacter(uuid.New(), "FairyTester", 1, 0)
	char.ID = 10
	box := domainitem.NewItem(10, 3609, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 0)
	res, err := (&awardEffectHandler{itemService: svc, gameData: mgr}).Apply(context.Background(), &UseContext{Quantity: 1}, char, box, mgr.GetItem(3609))
	if err != nil {
		t.Fatalf("awardHandler.Apply fairy err=%v", err)
	}
	if len(fg.adopted) != 1 || fg.adopted[0] != 7 || len(res.GrantedFairies) != 1 {
		t.Fatalf("expected fairy tid=7 adopted, got adopted=%v res=%+v", fg.adopted, res.GrantedFairies)
	}
}

func TestFIX33_WingColorZeroBasedContract(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	bWing, _ := json.Marshal(models.EquiptTemplateTemplate{ID: 1677, Name: "Cánh Ác Ma", Kind: 13, Position: 22})
	_ = mgr.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{bWing})

	svc := NewService(newItemServiceTestRepo(), zap.NewNop())
	svc.SetGameDataManager(mgr)

	purple := domainitem.NewItem(10, 1677, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
	purple.ColorCode = 3
	dto := svc.BuildClientItemDTO(purple)
	if dto["color"] != 3 || dto["colorCode"] != 3 {
		t.Fatalf("purple wing (colorCode=3) must stay 0-based color=3, got color=%v colorCode=%v", dto["color"], dto["colorCode"])
	}

	white := domainitem.NewItem(10, 1677, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 1)
	white.ColorCode = 0
	wDto := svc.BuildClientItemDTO(white)
	if wDto["color"] != 0 || wDto["colorCode"] != 0 {
		t.Fatalf("white wing (colorCode=0) must stay color=0, got color=%v colorCode=%v", wDto["color"], wDto["colorCode"])
	}
}
