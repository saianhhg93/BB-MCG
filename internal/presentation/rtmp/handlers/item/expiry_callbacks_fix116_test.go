// Callback-sequence tests for FIX_116 Part C expiry sweep (G3).
package item

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type sweepCaptureCmd struct {
	method string
	args   []interface{}
}

type sweepCaptureTransport struct {
	cmds []sweepCaptureCmd
}

func (t *sweepCaptureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.cmds = append(t.cmds, sweepCaptureCmd{method: method, args: args})
	return nil
}
func (t *sweepCaptureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *sweepCaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *sweepCaptureTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *sweepCaptureTransport) Kind() string                                          { return "ws" }
func (t *sweepCaptureTransport) Close() error                                          { return nil }

func (t *sweepCaptureTransport) methods() []string {
	out := make([]string, len(t.cmds))
	for i, c := range t.cmds {
		out[i] = c.method
	}
	return out
}

func (t *sweepCaptureTransport) findIndex(method string, start int) int {
	for i := start; i < len(t.cmds); i++ {
		if t.cmds[i].method == method {
			return i
		}
	}
	return -1
}

type sweepPetRepo struct {
	pets []*domainpet.Pet
}

func (r *sweepPetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	for i, cur := range r.pets {
		if cur.ID == p.ID {
			cp := *p
			r.pets[i] = &cp
			return nil
		}
	}
	cp := *p
	r.pets = append(r.pets, &cp)
	return nil
}
func (r *sweepPetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	for _, p := range r.pets {
		if p.ID == id {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}
func (r *sweepPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	var out []*domainpet.Pet
	for _, p := range r.pets {
		if p.CharacterID == charID {
			cp := *p
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *sweepPetRepo) FindFollowingPet(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (r *sweepPetRepo) Delete(context.Context, int64) error                  { return nil }
func (r *sweepPetRepo) Count(context.Context, int64) (int, error)            { return len(r.pets), nil }
func (r *sweepPetRepo) UpdateFollowState(context.Context, int64, bool) error { return nil }
func (r *sweepPetRepo) ClearFollowing(context.Context, int64) error          { return nil }

type deleteFailItemRepo struct {
	*memrepo.Items
	failIDs map[int64]bool
}

func (r *deleteFailItemRepo) Delete(ctx context.Context, id int64) error {
	if r.failIDs[id] {
		return errors.New("db delete failed")
	}
	return r.Items.Delete(ctx, id)
}

func newG3Fixture(t *testing.T, now time.Time) (*domainchar.Character, *memrepo.Items, *appitem.Service, *Handler, *rtmp.Connection, *sweepCaptureTransport, *gamedata.Manager) {
	t.Helper()
	itemRepo := memrepo.NewItems()
	char := domainchar.NewCharacter(uuid.New(), "SweepHero", 1, 0)
	char.ID = 1
	char.BagSlotNum = 1
	charRepo := &sweepCharRepo{c: char}
	charSvc := appchar.NewService(charRepo, zap.NewNop())

	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{
		json.RawMessage(`{"id":9001,"name":"Vũ Khí Hết Hạn","kind":1,"position":1,"stack_max":1,"color_code":2,"t":60}`),
		json.RawMessage(`{"id":9101,"name":"Giáp Pet Hết Hạn","kind":1,"position":1,"stack_max":1,"color_code":2,"t":60}`),
	}); err != nil {
		t.Fatalf("load equipt: %v", err)
	}

	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetNowFunc(func() time.Time { return now })

	h := NewHandler(itemSvc, nil, charSvc, nil, gd, zap.NewNop())
	tr := &sweepCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetCharacter("1")
	conn.SetSceneInfo(1, 1)
	return char, itemRepo, itemSvc, h, conn, tr, gd
}

func assertSubsequenceOrder(t *testing.T, tr *sweepCaptureTransport, want []string) []int {
	t.Helper()
	idxs := make([]int, len(want))
	cursor := 0
	for i, method := range want {
		idx := tr.findIndex(method, cursor)
		if idx < 0 {
			t.Fatalf("missing callback %q after index %d; got %v", method, cursor, tr.methods())
		}
		idxs[i] = idx
		cursor = idx + 1
	}
	return idxs
}

func TestFix116R1G3CharGearExpiryCallbacks(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	_, itemRepo, _, h, conn, tr, _ := newG3Fixture(t, now)

	weapon := domainitem.NewItem(1, 9001, domainitem.ItemTypeEquipment, domainitem.SlotTypeEquipped, 0)
	weapon.Properties = map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()}
	if err := itemRepo.Create(context.Background(), weapon); err != nil {
		t.Fatal(err)
	}
	expectedSID := weapon.CalculateSID()

	sweeper := NewExpirySweeper(nil, h, zap.NewNop())
	sweeper.SweepCharacter(context.Background(), conn, 1)

	if itemRepo.Get(weapon.ID) != nil {
		t.Fatalf("expected expired character weapon deleted")
	}
	if tr.findIndex("onMoveItem", 0) >= 0 {
		t.Fatalf("must not emit onMoveItem for expired gear; got %v", tr.methods())
	}

	wantOrder := []string{
		"onDelCharactorSlot",
		"onUPP",
		"onInitViewProp",
		"onEquipActiveList",
		"stoneSealOnEquipChange",
		"onSystemMidMsg",
	}
	idxs := assertSubsequenceOrder(t, tr, wantOrder)

	delArgs := tr.cmds[idxs[0]].args
	if len(delArgs) < 2 || delArgs[0] != float64(weapon.ID) || delArgs[1] != float64(expectedSID) {
		t.Fatalf("unexpected onDelCharactorSlot args: %#v (want id=%d sid=%d)", delArgs, weapon.ID, expectedSID)
	}
	msgArgs := tr.cmds[idxs[len(idxs)-1]].args
	if len(msgArgs) < 1 || !strings.Contains(msgArgs[0].(string), "Vũ Khí Hết Hạn") {
		t.Fatalf("unexpected onSystemMidMsg args: %#v", msgArgs)
	}

	tr.cmds = nil
	sweeper.SweepCharacter(context.Background(), conn, 1)
	if len(tr.cmds) != 0 {
		t.Fatalf("second sweep must send zero callbacks, got %v", tr.methods())
	}
}

func TestFix116R1G3PetGearExpiryCallbacks(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	_, itemRepo, _, h, conn, tr, gd := newG3Fixture(t, now)

	petItem := domainitem.NewItem(1, 9101, domainitem.ItemTypeEquipment, domainitem.SlotTypePetEquipped, 0)
	petItem.Properties = map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()}
	if err := itemRepo.Create(context.Background(), petItem); err != nil {
		t.Fatal(err)
	}
	expectedSID := petItem.CalculateSID()

	pet := &domainpet.Pet{
		ID:          77,
		CharacterID: 1,
		Name:        "Linh Thú",
		Level:       10,
		Property:    map[string]interface{}{},
	}
	pet.SetEquipmentItemID(1, petItem.ID)
	petRepo := &sweepPetRepo{pets: []*domainpet.Pet{pet}}
	petSvc := apppet.NewService(petRepo, zap.NewNop())
	petSvc.SetItemRepository(itemRepo)
	petSvc.SetGameDataManager(gd)
	petSvc.SetNowFunc(func() time.Time { return now })

	sweeper := NewExpirySweeper(nil, h, zap.NewNop())
	sweeper.SetPetPurger(petSvc)
	sweeper.SweepCharacter(context.Background(), conn, 1)

	if itemRepo.Get(petItem.ID) != nil {
		t.Fatalf("expected expired pet gear deleted")
	}
	updatedPet, _ := petRepo.FindByID(context.Background(), 77)
	if updatedPet == nil || updatedPet.EquipmentItemID(1) != 0 {
		t.Fatalf("expected pet equ1 cleared to 0, got %+v", updatedPet)
	}
	if tr.findIndex("onMoveItem", 0) >= 0 {
		t.Fatalf("must not emit onMoveItem for expired pet gear; got %v", tr.methods())
	}

	wantOrder := []string{
		"onDelCharactorSlot",
		"onUpdatePet",
		"onRefreshPetProp",
		"onPetEquipOff",
		"onSystemMidMsg",
	}
	idxs := assertSubsequenceOrder(t, tr, wantOrder)

	delArgs := tr.cmds[idxs[0]].args
	if len(delArgs) < 2 || delArgs[0] != float64(petItem.ID) || delArgs[1] != float64(expectedSID) {
		t.Fatalf("unexpected pet onDelCharactorSlot args: %#v (want id=%d sid=%d)", delArgs, petItem.ID, expectedSID)
	}
	updArgs := tr.cmds[idxs[1]].args
	if len(updArgs) < 3 || updArgs[0] != float64(77) || updArgs[1] != "equ1" || updArgs[2] != float64(0) {
		t.Fatalf("unexpected onUpdatePet args: %#v", updArgs)
	}
	msgArgs := tr.cmds[idxs[len(idxs)-1]].args
	if len(msgArgs) < 1 || !strings.Contains(msgArgs[0].(string), "Giáp Pet Hết Hạn") {
		t.Fatalf("unexpected pet onSystemMidMsg args: %#v", msgArgs)
	}

	tr.cmds = nil
	sweeper.SweepCharacter(context.Background(), conn, 1)
	if len(tr.cmds) != 0 {
		t.Fatalf("second pet sweep must send zero callbacks, got %v", tr.methods())
	}
}

func TestFix116R1G3DeleteErrorSendsNoCallbacks(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	baseRepo := memrepo.NewItems()
	failRepo := &deleteFailItemRepo{Items: baseRepo, failIDs: map[int64]bool{}}

	char := domainchar.NewCharacter(uuid.New(), "FailDelHero", 1, 0)
	char.ID = 1
	char.BagSlotNum = 1
	charRepo := &sweepCharRepo{c: char}
	charSvc := appchar.NewService(charRepo, zap.NewNop())

	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{
		json.RawMessage(`{"id":9001,"name":"Vũ Khí Hết Hạn","kind":1,"position":1,"stack_max":1,"color_code":2,"t":60}`),
		json.RawMessage(`{"id":9101,"name":"Giáp Pet Hết Hạn","kind":1,"position":1,"stack_max":1,"color_code":2,"t":60}`),
	}); err != nil {
		t.Fatalf("load equipt: %v", err)
	}

	itemSvc := appitem.NewService(failRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetNowFunc(func() time.Time { return now })

	weapon := domainitem.NewItem(1, 9001, domainitem.ItemTypeEquipment, domainitem.SlotTypeEquipped, 0)
	weapon.Properties = map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()}
	if err := baseRepo.Create(context.Background(), weapon); err != nil {
		t.Fatal(err)
	}
	petItem := domainitem.NewItem(1, 9101, domainitem.ItemTypeEquipment, domainitem.SlotTypePetEquipped, 0)
	petItem.Properties = map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()}
	if err := baseRepo.Create(context.Background(), petItem); err != nil {
		t.Fatal(err)
	}
	failRepo.failIDs[weapon.ID] = true
	failRepo.failIDs[petItem.ID] = true

	pet := &domainpet.Pet{ID: 88, CharacterID: 1, Name: "Pet Giữ Đồ", Level: 10, Property: map[string]interface{}{}}
	pet.SetEquipmentItemID(1, petItem.ID)
	petRepo := &sweepPetRepo{pets: []*domainpet.Pet{pet}}
	petSvc := apppet.NewService(petRepo, zap.NewNop())
	petSvc.SetItemRepository(failRepo)
	petSvc.SetGameDataManager(gd)
	petSvc.SetNowFunc(func() time.Time { return now })

	h := NewHandler(itemSvc, nil, charSvc, nil, gd, zap.NewNop())
	tr := &sweepCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetCharacter("1")
	conn.SetSceneInfo(1, 1)

	sweeper := NewExpirySweeper(nil, h, zap.NewNop())
	sweeper.SetPetPurger(petSvc)
	sweeper.SweepCharacter(context.Background(), conn, 1)

	if len(tr.cmds) != 0 {
		t.Fatalf("delete error must emit zero callbacks, got %v", tr.methods())
	}
	if baseRepo.Get(weapon.ID) == nil || baseRepo.Get(petItem.ID) == nil {
		t.Fatalf("items must remain when Delete returns error")
	}
	updatedPet, _ := petRepo.FindByID(context.Background(), 88)
	if updatedPet == nil || updatedPet.EquipmentItemID(1) != petItem.ID {
		t.Fatalf("pet equ1 must remain when Delete returns error")
	}
}
