// Regression tests verifying adminhttp send-item assigns ICT Unix ms expiry for timed items and preserves permanent items.
package adminhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"
)

type expiryTestCharProvider struct {
	char *domainchar.Character
}

func (p *expiryTestCharProvider) FindByID(context.Context, int64) (*domainchar.Character, error) {
	cp := *p.char
	return &cp, nil
}

func (p *expiryTestCharProvider) Update(_ context.Context, c *domainchar.Character) error {
	cp := *c
	p.char = &cp
	return nil
}

type expiryTestItemProvider struct {
	nextID int64
	items  []*domainitem.Item
}

func (p *expiryTestItemProvider) Create(_ context.Context, it *domainitem.Item) error {
	p.nextID++
	it.ID = p.nextID
	cp := *it
	p.items = append(p.items, &cp)
	return nil
}

func (p *expiryTestItemProvider) Update(context.Context, *domainitem.Item) error { return nil }
func (p *expiryTestItemProvider) Delete(context.Context, int64) error            { return nil }
func (p *expiryTestItemProvider) UpdateStack(context.Context, int64, int) error  { return nil }
func (p *expiryTestItemProvider) FindByCharacterID(context.Context, int64) ([]*domainitem.Item, error) {
	return p.items, nil
}
func (p *expiryTestItemProvider) FindByCharacterAndSlotType(context.Context, int64, domainitem.SlotType) ([]*domainitem.Item, error) {
	return p.items, nil
}

type expiryTestTemplateProvider struct {
	items  map[int]*models.ItemTemplateTemplate
	equips map[int]*models.EquiptTemplateTemplate
}

func (p *expiryTestTemplateProvider) GetItemTemplate(id int) *models.ItemTemplateTemplate {
	return p.items[id]
}

func (p *expiryTestTemplateProvider) GetEquipmentTemplate(id int) *models.EquiptTemplateTemplate {
	return p.equips[id]
}

func (p *expiryTestTemplateProvider) BuildClientItemDTO(it *domainitem.Item) map[string]interface{} {
	dto := it.ToDTO()
	if ms, ok := appitem.ParseInstanceExpiryMs(dto); ok {
		dto["t"] = strconv.FormatInt(ms, 10)
	}
	return dto
}

type expiryTestSessionProvider struct {
	conn *rtmp.Connection
}

func (p *expiryTestSessionProvider) GetOnlineSessionSnapshots() []rtmp.OnlineSessionSnapshot {
	return nil
}
func (p *expiryTestSessionProvider) GetConnectionByCharacterID(string) *rtmp.Connection {
	return p.conn
}
func (p *expiryTestSessionProvider) BroadcastToAll(string, interface{}) {}

type expiryCaptureTransport struct {
	cmds []struct {
		method string
		args   []interface{}
	}
}

func (t *expiryCaptureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.cmds = append(t.cmds, struct {
		method string
		args   []interface{}
	}{method: method, args: args})
	return nil
}
func (t *expiryCaptureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *expiryCaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *expiryCaptureTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *expiryCaptureTransport) Kind() string                                         { return "ws" }
func (t *expiryCaptureTransport) Close() error                                         { return nil }

func TestBuildAdminSendItemInstance_ExpiryHandling(t *testing.T) {
	beforeMs := gametime.Now().UnixMilli()

	timedItemTpl := &adminSendItemTemplate{
		ItemID:          1515,
		Name:            "Tiêu Diêu Phù (7 ngày)",
		TemplateTableID: 29,
		ItemType:        domainitem.ItemTypeConsumable,
		MaxStack:        1,
		TemplateT:       10080,
	}
	inst := buildAdminSendItemInstance(1, 0, 1, timedItemTpl, nil, false, 0, "GM")
	ms, ok := appitem.ParseInstanceExpiryMs(inst.Properties)
	if !ok || ms < beforeMs+int64(6*24*time.Hour/time.Millisecond) || ms > beforeMs+int64(8*24*time.Hour/time.Millisecond) {
		t.Fatalf("expected ~7d future Unix ms, got t=%#v parsed=%d ok=%v", inst.Properties["t"], ms, ok)
	}

	overrideBadOpts := &adminSendItemOptions{
		RawProperties: map[string]interface{}{"t": 10080},
	}
	instBadOverride := buildAdminSendItemInstance(1, 0, 1, timedItemTpl, overrideBadOpts, false, 0, "GM")
	msBad, okBad := appitem.ParseInstanceExpiryMs(instBadOverride.Properties)
	if !okBad || msBad < beforeMs+int64(6*24*time.Hour/time.Millisecond) {
		t.Fatalf("raw minute duration 10080 must be replaced with future Unix ms, got t=%#v", instBadOverride.Properties["t"])
	}

	overrideZeroOpts := &adminSendItemOptions{
		RawProperties: map[string]interface{}{"t": 0},
	}
	instZeroOverride := buildAdminSendItemInstance(1, 0, 1, timedItemTpl, overrideZeroOpts, false, 0, "GM")
	msZero, okZero := appitem.ParseInstanceExpiryMs(instZeroOverride.Properties)
	if !okZero || msZero < beforeMs+int64(6*24*time.Hour/time.Millisecond) {
		t.Fatalf("zero raw t for timed item must be replaced with future Unix ms, got t=%#v", instZeroOverride.Properties["t"])
	}

	timedEquipTpl := &adminSendItemTemplate{
		ItemID:          9901,
		TemplateTableID: 19,
		ItemType:        domainitem.ItemTypeEquipment,
		Kind:            2,
		MaxStack:        1,
		TemplateT:       1440,
	}
	eq := buildAdminSendItemInstance(1, 0, 1, timedEquipTpl, overrideBadOpts, false, 2, "GM")
	eqMs, eqOK := appitem.ParseInstanceExpiryMs(eq.Properties)
	if !eqOK || eqMs < beforeMs+int64(23*time.Hour/time.Millisecond) {
		t.Fatalf("timed equipment must have ~1d future Unix ms, got t=%#v", eq.Properties["t"])
	}

	absTpl := &adminSendItemTemplate{
		ItemID:          9902,
		TemplateTableID: 29,
		ItemType:        domainitem.ItemTypeConsumable,
		MaxStack:        1,
		TemplateT:       202612312359,
	}
	absInst := buildAdminSendItemInstance(1, 0, 1, absTpl, nil, false, 0, "GM")
	wantAbs := time.Date(2026, 12, 31, 23, 59, 0, 0, gametime.ICT).UnixMilli()
	if got := absInst.Properties["t"]; got != strconv.FormatInt(wantAbs, 10) {
		t.Fatalf("expected ICT absolute expiry %d, got %#v", wantAbs, got)
	}

	for _, permT := range []int64{-1, 0} {
		permTpl := &adminSendItemTemplate{
			ItemID:          1036,
			TemplateTableID: 29,
			ItemType:        domainitem.ItemTypeConsumable,
			MaxStack:        99999,
			TemplateT:       permT,
		}
		permInst := buildAdminSendItemInstance(1, 0, 5, permTpl, nil, false, 0, "GM")
		if permInst.Properties["t"] != "-1" {
			t.Fatalf("permanent item (TemplateT=%d) expected t=-1, got %#v", permT, permInst.Properties["t"])
		}
	}
}

func TestHandlePlayerSendItem_LivePushTimedAndPermanent(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "AdminTarget", 50, 0)
	char.ID = 55
	charRepo := &expiryTestCharProvider{char: char}
	itemRepo := &expiryTestItemProvider{}
	tplProv := &expiryTestTemplateProvider{
		items: map[int]*models.ItemTemplateTemplate{
			1515: {ID: 1515, Name: "Tiêu Diêu Phù (7 ngày)", T: 10080, StackMax: 1},
			1036: {ID: 1036, Name: "Tiêu Diêu Phù", T: -1, StackMax: 99999},
		},
	}

	tr := &expiryCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetCharacter("55")

	srv := &Server{
		config:            config.AdminHTTPConfig{Secret: "test-secret"},
		environment:       "development",
		logger:            zap.NewNop(),
		sessionProvider:   &expiryTestSessionProvider{conn: conn},
		characterProvider: charRepo,
		itemProvider:      itemRepo,
		templateProvider:  tplProv,
	}

	send := func(itemID int, count int) {
		t.Helper()
		body, _ := json.Marshal(adminSendItemRequest{
			PlayerID:        55,
			ItemID:          itemID,
			TemplateTableID: 29,
			Count:           count,
			CreatedBy:       "GM",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/admin/players/send-item", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		srv.handlePlayerSendItem(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("send item %d status=%d body=%s", itemID, rec.Code, rec.Body.String())
		}
	}

	beforeMs := gametime.Now().UnixMilli()
	send(1515, 1)
	if len(itemRepo.items) != 1 {
		t.Fatalf("expected 1 created item, got %d", len(itemRepo.items))
	}
	ms, ok := appitem.ParseInstanceExpiryMs(itemRepo.items[0].Properties)
	if !ok || ms < beforeMs+int64(6*24*time.Hour/time.Millisecond) {
		t.Fatalf("created 1515 missing valid Unix ms expiry: %#v", itemRepo.items[0].Properties["t"])
	}
	if len(tr.cmds) != 2 || tr.cmds[0].method != "onAddCharactorSlot" || tr.cmds[1].method != "onAddItem" {
		t.Fatalf("expected onAddCharactorSlot followed by onAddItem push, got %+v", tr.cmds)
	}
	dto, _ := tr.cmds[0].args[0].(map[string]interface{})
	if dtoMs, dtoOK := appitem.ParseInstanceExpiryMs(dto); !dtoOK || dtoMs != ms {
		t.Fatalf("pushed DTO expiry mismatch: got %#v want %d", dto["t"], ms)
	}

	tr.cmds = nil
	send(1036, 3)
	if len(itemRepo.items) != 2 || itemRepo.items[1].Properties["t"] != "-1" {
		t.Fatalf("permanent 1036 expected t=-1, got %#v", itemRepo.items[1].Properties["t"])
	}
}
