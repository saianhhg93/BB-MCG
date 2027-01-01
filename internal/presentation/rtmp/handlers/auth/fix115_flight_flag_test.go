// FIX_115 R4 Part C tests: login flight flag initialization and BackToCharSelect reset.
package auth

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix115AuthCharRepo struct {
	*memrepo.Characters
	chars []*domainchar.Character
}

func (r *fix115AuthCharRepo) FindByAccountID(_ context.Context, accountID uuid.UUID) ([]*domainchar.Character, error) {
	var out []*domainchar.Character
	for _, c := range r.chars {
		if c.AccountID == accountID {
			out = append(out, c)
		}
	}
	return out, nil
}

func newFix115AuthFlightBench(t *testing.T, withFlyer bool) (*Handler, *rtmp.RPCContext, *domainchar.Character) {
	t.Helper()
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)

	rawEquips := []models.EquiptTemplateTemplate{
		{ID: 9001, Name: "Phi Hành Test", Position: 14, ReqLevel: 50},
	}
	eb, _ := json.Marshal(rawEquips)
	var eRows []json.RawMessage
	_ = json.Unmarshal(eb, &eRows)
	if err := gd.GetCache().LoadTable(models.TableEquiptTemplate, eRows); err != nil {
		t.Fatalf("load equipment: %v", err)
	}

	accountID := uuid.New()
	char := domainchar.NewCharacter(accountID, "FlightAuth", 1, 0)
	char.ID = 401
	char.Level = 60
	char.MapID = 32
	charRepo := &fix115AuthCharRepo{Characters: memrepo.NewCharacters(char), chars: []*domainchar.Character{char}}
	charSvc := appchar.NewService(charRepo, logger)

	itemRepo := memrepo.NewItems()
	if withFlyer {
		itemRepo.Put(&domainitem.Item{
			ID:          7001,
			CharacterID: char.ID,
			TemplateID:  9001,
			ItemType:    domainitem.ItemTypeEquipment,
			SlotType:    domainitem.SlotTypeEquipped,
			SlotIndex:   13,
			StackCount:  1,
		})
	}
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)

	sm := rtmp.NewSceneManager()
	h := NewHandler(nil, charSvc, itemSvc, nil, nil, nil, nil, logger)
	h.SetGameDataManager(gd)
	h.SetSceneManager(sm)

	conn := rtmp.NewConnection(1, nil, nil, logger)
	conn.SetCharacter(strconv.FormatInt(char.ID, 10))
	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		Connection:  conn,
		AccountID:   accountID.String(),
		CharacterID: strconv.FormatInt(char.ID, 10),
		ConnID:      1,
	}
	return h, ctx, char
}

func TestFix115_R4_LoginAndBackToCharSelectFlightFlag(t *testing.T) {
	hFly, ctxFly, charFly := newFix115AuthFlightBench(t, true)
	hFly.sendOnChooseCharactorCallback(ctxFly, charFly)
	if !ctxFly.Connection.IsFlying() {
		t.Fatalf("login with flyer equipped must set connection IsFlying=true")
	}

	ctxFly.Connection.SetSceneInfo(32, charFly.ID)
	hFly.sceneManager.AddToScene(0, 32, ctxFly.Connection)
	if _, err := hFly.BackToCharSelect(ctxFly, nil); err != nil {
		t.Fatalf("BackToCharSelect returned error: %v", err)
	}
	if ctxFly.Connection.IsFlying() {
		t.Fatalf("BackToCharSelect must clear IsFlying")
	}
	if mapID, charID := ctxFly.Connection.GetSceneInfo(); mapID != 0 || charID != 0 {
		t.Fatalf("BackToCharSelect must clear scene info, got map=%d char=%d", mapID, charID)
	}

	hGround, ctxGround, charGround := newFix115AuthFlightBench(t, false)
	ctxGround.Connection.SetFlying(true)
	hGround.sendOnChooseCharactorCallback(ctxGround, charGround)
	if ctxGround.Connection.IsFlying() {
		t.Fatalf("login without flyer equipped must set connection IsFlying=false")
	}
}
