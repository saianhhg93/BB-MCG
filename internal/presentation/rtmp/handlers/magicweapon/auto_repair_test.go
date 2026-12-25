// Unit tests for magicWeaponAutoRepair RTMP handler durability restoration and stone consumption.
package magicweapon

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appmw "mcgame-server/internal/application/magicweapon"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mwTestNetConn struct{}

func (c *mwTestNetConn) Read([]byte) (int, error)    { return 0, nil }
func (c *mwTestNetConn) Write(b []byte) (int, error) { return len(b), nil }
func (c *mwTestNetConn) Close() error                { return nil }
func (c *mwTestNetConn) LocalAddr() net.Addr         { return nil }
func (c *mwTestNetConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 1935}
}
func (c *mwTestNetConn) SetDeadline(time.Time) error      { return nil }
func (c *mwTestNetConn) SetReadDeadline(time.Time) error  { return nil }
func (c *mwTestNetConn) SetWriteDeadline(time.Time) error { return nil }

type mwTestItemRepo struct {
	items map[int64]*domainitem.Item
}

func (r *mwTestItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	return r.items[id], nil
}
func (r *mwTestItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == charID {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *mwTestItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *mwTestItemRepo) FindBySlot(context.Context, int64, domainitem.SlotType, int) (*domainitem.Item, error) {
	return nil, nil
}
func (r *mwTestItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *mwTestItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *mwTestItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *mwTestItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *mwTestItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *mwTestItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *mwTestItemRepo) UpdateStack(_ context.Context, id int64, stack int) error {
	it, ok := r.items[id]
	if !ok {
		return pkgerrors.ErrItemNotFound
	}
	it.StackCount = stack
	return nil
}
func (r *mwTestItemRepo) FindFirstEmptySlot(context.Context, int64, domainitem.SlotType, int) (int, error) {
	return 0, nil
}
func (r *mwTestItemRepo) CountBySlotType(context.Context, int64, domainitem.SlotType) (int, error) {
	return 0, nil
}

type mwTestCharRepo struct {
	char *domainchar.Character
}

func (r *mwTestCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	cp := *r.char
	return &cp, nil
}
func (r *mwTestCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *mwTestCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *mwTestCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *mwTestCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *mwTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	cp := *c
	r.char = &cp
	return nil
}
func (r *mwTestCharRepo) Delete(context.Context, int64) error                { return nil }
func (r *mwTestCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *mwTestCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *mwTestCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *mwTestCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

func TestMagicWeaponAutoRepair(t *testing.T) {
	ctx := context.Background()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	_ = mgr.GetCache().LoadTable("TBL_EQUIPT_TEMPLATE", []json.RawMessage{
		json.RawMessage(`{"id":8001,"name":"TestMW","kind":8,"position":13,"req_level":50}`),
	})
	_ = mgr.GetCache().LoadTable("TBL_ITEM_TEMPLATE", []json.RawMessage{
		json.RawMessage(`{"id":2330,"name":"RepairStone","kind":5}`),
	})

	dur := 40
	maxDur := 100
	itemRepo := &mwTestItemRepo{
		items: map[int64]*domainitem.Item{
			1001: {
				ID:            1001,
				CharacterID:   5,
				TemplateID:    8001,
				ItemType:      domainitem.ItemTypeEquipment,
				SlotType:      domainitem.SlotTypeBag,
				SlotIndex:     0,
				StackCount:    1,
				Durability:    &dur,
				MaxDurability: &maxDur,
				Properties:    map[string]interface{}{},
			},
			1002: {
				ID:          1002,
				CharacterID: 5,
				TemplateID:  domainmw.StoneRepair,
				ItemType:    domainitem.ItemTypeMaterial,
				SlotType:    domainitem.SlotTypeBag,
				SlotIndex:   1,
				StackCount:  3,
			},
		},
	}

	char := domainchar.NewCharacter(uuid.New(), "mw", 50, 0)
	char.ID = 5
	charRepo := &mwTestCharRepo{char: char}

	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	charSvc := appchar.NewService(charRepo, zap.NewNop())
	mwSvc := appmw.NewService(itemSvc, mgr, zap.NewNop())

	h := NewHandler(mwSvc, itemSvc, charSvc, mgr, zap.NewNop())
	rpcCtx := &rtmp.RPCContext{
		ConnID:      1,
		CharacterID: "5",
		Context:     ctx,
		Connection:  rtmp.NewConnection(1, &mwTestNetConn{}, nil, zap.NewNop()),
	}

	res, err := h.MagicWeaponAutoRepair(rpcCtx, []interface{}{float64(1001), float64(1002)})
	if err != nil || res != nil {
		t.Fatalf("MagicWeaponAutoRepair = (%v, %v), want (nil, nil)", res, err)
	}
	if *itemRepo.items[1001].Durability != 100 {
		t.Fatalf("Durability after auto repair = %d, want 100", *itemRepo.items[1001].Durability)
	}
	if itemRepo.items[1002].StackCount != 2 {
		t.Fatalf("RepairStone stack after auto repair = %d, want 2", itemRepo.items[1002].StackCount)
	}
}
