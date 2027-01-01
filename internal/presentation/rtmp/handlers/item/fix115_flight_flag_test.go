// FIX_115 R4 Part C tests: EquipOff/MoveItem unequip clears flight, and item transport/track clear flight via map-change hook.
package item

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appscene "mcgame-server/internal/application/scene"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix115ItemPosCharRepo struct {
	*memrepo.Characters
}

func (r *fix115ItemPosCharRepo) UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error {
	c, err := r.Characters.FindByID(ctx, id)
	if err != nil {
		return err
	}
	c.MapID = pos.MapID
	c.PosX = pos.X
	c.PosY = pos.Y
	return r.Characters.Update(ctx, c)
}

func newFix115ItemFlightBench(t *testing.T) (*Handler, *rtmp.Server, *memrepo.Items, *rtmp.RPCContext, *domainchar.Character, *domainchar.Character, *rtmp.Connection) {
	t.Helper()
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)

	rawEquips := []models.EquiptTemplateTemplate{
		{ID: 9001, Name: "Phi Hành Test", Position: 14, ReqLevel: 50},
	}
	eb, _ := json.Marshal(rawEquips)
	var eRows []json.RawMessage
	_ = json.Unmarshal(eb, &eRows)
	_ = gd.GetCache().LoadTable(models.TableEquiptTemplate, eRows)

	rawMaps := []models.MapTemplate{
		{ID: 32, Name: "Map 32 Flyable", Flyable: 1, SafeX: 100, SafeY: 100},
		{ID: 10, Name: "Map 10 Ground Only", Flyable: -1, SafeX: 200, SafeY: 200},
	}
	mb, _ := json.Marshal(rawMaps)
	var mRows []json.RawMessage
	_ = json.Unmarshal(mb, &mRows)
	_ = gd.GetCache().LoadTable(models.TableMap, mRows)

	char := domainchar.NewCharacter(uuid.New(), "FlyItemHero", 1, 0)
	char.ID = 501
	char.Level = 60
	char.MapID = 32
	char.BagSlots = 60

	target := domainchar.NewCharacter(uuid.New(), "TargetHero", 1, 0)
	target.ID = 502
	target.Level = 60
	target.MapID = 10
	target.PosX = 200
	target.PosY = 200

	charRepo := &fix115ItemPosCharRepo{Characters: memrepo.NewCharacters(char, target)}
	charSvc := appchar.NewService(charRepo, logger)
	sceneSvc := appscene.NewService(charRepo, nil, nil, nil, logger)
	sceneSvc.SetGameDataManager(gd)

	itemRepo := memrepo.NewItems()
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)

	srv := rtmp.NewServer(config.RTMPConfig{}, logger, rtmp.NewRPCDispatcher(logger))
	srv.SetMapChangeHandler(func(conn *rtmp.Connection, _ int64, _, newMapID int) {
		if mt := gd.GetMap(newMapID); mt != nil && int(mt.Flyable) != 1 {
			conn.SetFlying(false)
		}
	})
	sm := srv.GetSceneManager()

	h := NewHandler(itemSvc, sceneSvc, charSvc, sm, gd, logger)
	h.SetRTMPServer(srv)

	conn := rtmp.NewConnection(1, nil, nil, logger)
	conn.SetCharacter(strconv.FormatInt(char.ID, 10))
	conn.SetSceneInfo(32, char.ID)
	srv.RegisterConnection(conn)
	sm.AddToScene(0, 32, conn)

	targetConn := rtmp.NewConnection(2, nil, nil, logger)
	targetConn.SetCharacter(strconv.FormatInt(target.ID, 10))
	targetConn.SetSceneInfo(10, target.ID)
	srv.RegisterConnection(targetConn)
	sm.AddToScene(0, 10, targetConn)

	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		Connection:  conn,
		CharacterID: strconv.FormatInt(char.ID, 10),
		ConnID:      1,
	}
	return h, srv, itemRepo, ctx, char, target, targetConn
}

func TestFix115_R4_EquipOffAndMoveItemClearFlight(t *testing.T) {
	h, _, itemRepo, ctx, char, _, _ := newFix115ItemFlightBench(t)

	flyer := &domainitem.Item{
		ID:          7101,
		CharacterID: char.ID,
		TemplateID:  9001,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   13,
		StackCount:  1,
	}
	itemRepo.Put(flyer)
	ctx.Connection.SetFlying(true)

	if _, err := h.EquipOff(ctx, []interface{}{float64(flyer.ID)}); err != nil {
		t.Fatalf("EquipOff returned error: %v", err)
	}
	if ctx.Connection.IsFlying() {
		t.Fatalf("EquipOff of flyer must clear IsFlying")
	}

	_ = itemRepo.Delete(context.Background(), flyer.ID)
	flyer2 := &domainitem.Item{
		ID:          7102,
		CharacterID: char.ID,
		TemplateID:  9001,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   13,
		StackCount:  1,
	}
	itemRepo.Put(flyer2)
	ctx.Connection.SetFlying(true)

	fromSID := flyer2.CalculateSID()
	toSID := (&domainitem.Item{SlotType: domainitem.SlotTypeBag, SlotIndex: 1}).CalculateSID()
	if _, err := h.MoveItem(ctx, []interface{}{float64(fromSID), float64(toSID)}); err != nil {
		t.Fatalf("MoveItem drag-and-drop unequip returned error: %v", err)
	}
	if ctx.Connection.IsFlying() {
		t.Fatalf("MoveItem unequip of flyer must clear IsFlying")
	}
}

func TestFix115_R4_ItemTransportAndTrackClearFlight(t *testing.T) {
	h, _, _, ctx, char, target, targetConn := newFix115ItemFlightBench(t)

	ctx.Connection.SetFlying(true)
	if err := h.performTransport(ctx, char.ID, 10, false, 1); err != nil {
		t.Fatalf("performTransport returned error: %v", err)
	}
	if ctx.Connection.IsFlying() {
		t.Fatalf("performTransport to non-flyable map 10 must clear IsFlying")
	}

	ctx.Connection.SetSceneInfo(32, char.ID)
	ctx.Connection.SetFlying(true)
	if err := h.trackToTarget(ctx, char.ID, target, targetConn); err != nil {
		t.Fatalf("trackToTarget returned error: %v", err)
	}
	if ctx.Connection.IsFlying() {
		t.Fatalf("trackToTarget to non-flyable map 10 must clear IsFlying")
	}
}
