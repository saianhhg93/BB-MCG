// Red-first FIX_115 Track C tests for adminhttp send_item and update_item validation, wings, expiry, material colors, and live notices.
package adminhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/zap"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
)

type countingItemProvider struct {
	nextID      int64
	items       []*domainitem.Item
	createCount int
	updateCount int
	updateStack int
	deleteCount int
}

func (p *countingItemProvider) Create(_ context.Context, it *domainitem.Item) error {
	p.createCount++
	p.nextID++
	it.ID = p.nextID
	cp := *it
	p.items = append(p.items, &cp)
	return nil
}

func (p *countingItemProvider) Update(_ context.Context, it *domainitem.Item) error {
	p.updateCount++
	for i := range p.items {
		if p.items[i].ID == it.ID {
			cp := *it
			p.items[i] = &cp
			return nil
		}
	}
	return nil
}

func (p *countingItemProvider) Delete(context.Context, int64) error {
	p.deleteCount++
	return nil
}

func (p *countingItemProvider) UpdateStack(_ context.Context, id int64, stackCount int) error {
	p.updateStack++
	for i := range p.items {
		if p.items[i].ID == id {
			p.items[i].StackCount = stackCount
			return nil
		}
	}
	return nil
}

func (p *countingItemProvider) FindByCharacterID(context.Context, int64) ([]*domainitem.Item, error) {
	return p.items, nil
}

func (p *countingItemProvider) FindByCharacterAndSlotType(context.Context, int64, domainitem.SlotType) ([]*domainitem.Item, error) {
	return p.items, nil
}

func (p *countingItemProvider) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	for _, it := range p.items {
		if it.ID == id {
			cp := *it
			return &cp, nil
		}
	}
	return nil, context.DeadlineExceeded
}

func newFix115TestServer(conn *rtmp.Connection) (*Server, *countingItemProvider) {
	char := domainchar.NewCharacter(uuid.New(), "HeroTest", 80, 0)
	char.ID = 101
	charRepo := &expiryTestCharProvider{char: char}
	itemRepo := &countingItemProvider{}
	tplProv := &expiryTestTemplateProvider{
		equips: map[int]*models.EquiptTemplateTemplate{
			1001: {ID: 1001, Name: "Thánh Kiếm", Kind: 1, Position: 3, ReqLevel: 50, StackMax: 1, HoleNum: 3, BindPropNum: 10, ColorCode: 3},
			1002: {ID: 1002, Name: "Chiến Giáp", Kind: 3, Position: 4, ReqLevel: 50, StackMax: 1, HoleNum: 3, BindPropNum: 10, ColorCode: 3, ActivePropType: 3, ActivePropNum: 5},
			1003: {ID: 1003, Name: "Thần Khí", Kind: 8, Position: 15, ReqLevel: 50, StackMax: 1, ColorCode: 4},
			3001: {ID: 3001, Name: "Cánh Thiên Thần", Kind: 13, Position: 22, ReqLevel: 50, StackMax: 1, ColorCode: 4, MainProp1: 4, MainPropNum1: 100, MainProp2: 1, MainPropNum2: 200, Prop1: 6, PropNum1: 50, Prop2: 7, PropNum2: 20, BindPropNum: 6},
			4001: {ID: 4001, Name: "Thời Trang Hè", Kind: 11, Position: 21, ReqLevel: 1, StackMax: 10, ColorCode: 1},
		},
		items: map[int]*models.ItemTemplateTemplate{
			5001: {ID: 5001, Name: "Huyền Thiết", Kind: 6, Type: 601, StackMax: 99, ColorCode: 0},
			5002: {ID: 5002, Name: "Bảo Thạch Công", Kind: 5, Type: 503, StackMax: 99, ColorCode: 1},
			5003: {ID: 5003, Name: "Bình Máu", Kind: 5, Type: 501, StackMax: 99, ColorCode: 0},
		},
	}

	srv := &Server{
		config:            config.AdminHTTPConfig{Secret: "test-secret"},
		environment:       "development",
		logger:            zap.NewNop(),
		sessionProvider:   &expiryTestSessionProvider{conn: conn},
		characterProvider: charRepo,
		itemProvider:      itemRepo,
		itemFinder:        itemRepo,
		templateProvider:  tplProv,
	}
	return srv, itemRepo
}

func postSendItemJSON(srv *Server, raw map[string]interface{}) *httptest.ResponseRecorder {
	body, _ := json.Marshal(raw)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/players/send-item", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.handlePlayerSendItem(rec, req)
	return rec
}

func postUpdateItemJSON(srv *Server, raw map[string]interface{}) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]interface{}{
		"action":   "update_item",
		"targetId": 101,
		"payload":  raw,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/admin/players/action", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.handlePlayerAction(rec, req)
	return rec
}

func TestFix115_RejectsInvalidOptionsWithoutDBWrites(t *testing.T) {
	cases := []struct {
		name string
		body map[string]interface{}
	}{
		{"strengthen50", map[string]interface{}{"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1, "options": map[string]interface{}{"strengthenLevel": 50}}},
		{"preName9", map[string]interface{}{"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1, "options": map[string]interface{}{"preNameType": 9}}},
		{"color99", map[string]interface{}{"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1, "options": map[string]interface{}{"color": 99}}},
		{"rawBadElement", map[string]interface{}{"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1, "options": map[string]interface{}{"rawProperties": map[string]interface{}{"element": 42}}}},
		{"rawBadFlag", map[string]interface{}{"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1, "options": map[string]interface{}{"rawProperties": map[string]interface{}{"flag": "{bad"}}}},
		{"rawBadSoul", map[string]interface{}{"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1, "options": map[string]interface{}{"rawProperties": map[string]interface{}{"activeProp": 77, "activePropNum": 900}}}},
		{"rawUpgrade50", map[string]interface{}{"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1, "options": map[string]interface{}{"rawProperties": map[string]interface{}{"upgradeNum": 50}}}},
		{"rawColor99", map[string]interface{}{"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1, "options": map[string]interface{}{"rawProperties": map[string]interface{}{"colorCode": 99}}}},
		{"rawPreName9", map[string]interface{}{"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1, "options": map[string]interface{}{"rawProperties": map[string]interface{}{"preNameType": 9}}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, repo := newFix115TestServer(nil)
			rec := postSendItemJSON(srv, tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: expected 400, got %d body=%s", tc.name, rec.Code, rec.Body.String())
			}
			if repo.createCount != 0 || repo.updateStack != 0 {
				t.Fatalf("%s: expected 0 DB writes, got create=%d updateStack=%d", tc.name, repo.createCount, repo.updateStack)
			}
		})
	}
}

func TestFix115_WingHoleRules(t *testing.T) {
	srv, _ := newFix115TestServer(nil)
	okOrange := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 3001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"color": 4, "holeNum": 55},
	})
	if okOrange.Code != http.StatusOK {
		t.Fatalf("orange wing holeNum=55 should succeed, got %d body=%s", okOrange.Code, okOrange.Body.String())
	}

	for _, tc := range []struct {
		name  string
		color int
		hole  int
	}{
		{"orange56", 4, 56},
		{"orange20", 4, 20},
		{"purple44", 3, 44},
	} {
		srv2, repo2 := newFix115TestServer(nil)
		rec := postSendItemJSON(srv2, map[string]interface{}{
			"playerId": 101, "itemId": 3001, "templateTableId": 19, "count": 1,
			"options": map[string]interface{}{"color": tc.color, "holeNum": tc.hole},
		})
		if rec.Code != http.StatusBadRequest || repo2.createCount != 0 {
			t.Fatalf("%s: expected 400 with 0 writes, got %d creates=%d body=%s", tc.name, rec.Code, repo2.createCount, rec.Body.String())
		}
	}
}

func TestFix115_MaterialColorPreservedInDTO(t *testing.T) {
	srv, repo := newFix115TestServer(nil)
	rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 5001, "templateTableId": 29, "count": 1,
		"options": map[string]interface{}{"color": 5},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	dto := repo.items[0].ToDTO()
	if dto["color"] != 5 {
		t.Fatalf("expected material DTO color=5, got %#v", dto["color"])
	}
}

func TestFix115_FashionWithCustomExpiryDoesNotStack(t *testing.T) {
	srv, repo := newFix115TestServer(nil)
	existing := domainitem.NewItem(101, 4001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
	existing.ID = 900
	existing.StackCount = 1
	existing.ColorCode = 1
	existing.Properties["t"] = "-1"
	repo.items = append(repo.items, existing)

	rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 4001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"color": 1, "expiresInMinutes": 60},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if repo.updateStack != 0 || repo.createCount != 1 {
		t.Fatalf("expected new stack without merging, got updateStack=%d create=%d", repo.updateStack, repo.createCount)
	}
}

func TestFix115_UpdateItemSyncsUpgradeNum(t *testing.T) {
	srv, repo := newFix115TestServer(nil)
	it := domainitem.NewItem(101, 1001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
	it.ID = 77
	it.ColorCode = 3
	it.StarLevel = 2
	it.Properties["upgradeNum"] = 2
	repo.items = append(repo.items, it)

	rec := postUpdateItemJSON(srv, map[string]interface{}{
		"instanceId": 77,
		"starLevel":  7,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	dto := repo.items[0].ToDTO()
	if dto["upgradeNum"] != 7 {
		t.Fatalf("expected DTO upgradeNum=7, got %#v", dto["upgradeNum"])
	}
}

func TestFix115_OnlinePushOrderAddCharactorSlotThenAddItem(t *testing.T) {
	tr := &expiryCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetCharacter("101")

	srv, _ := newFix115TestServer(conn)
	rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if len(tr.cmds) != 2 || tr.cmds[0].method != "onAddCharactorSlot" || tr.cmds[1].method != "onAddItem" {
		t.Fatalf("expected [onAddCharactorSlot, onAddItem], got %+v", tr.cmds)
	}
}

func TestFix115_WingLevel10Orange200Rolls(t *testing.T) {
	srv, repo := newFix115TestServer(nil)
	lvl := 10
	for i := 0; i < 200; i++ {
		repo.items = nil
		rec := postSendItemJSON(srv, map[string]interface{}{
			"playerId": 101, "itemId": 3001, "templateTableId": 19, "count": 1,
			"options": map[string]interface{}{"color": 4, "wingLevel": lvl},
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("roll %d failed: %d body=%s", i, rec.Code, rec.Body.String())
		}
		wing := repo.items[len(repo.items)-1]
		if wing.Properties["q"] != nil || wing.Properties["quality"] != nil {
			t.Fatalf("roll %d left quality keys on wing", i)
		}
		flagStr, _ := wing.Properties["flag"].(string)
		var flag map[string]interface{}
		if err := json.Unmarshal([]byte(flagStr), &flag); err != nil {
			t.Fatalf("roll %d invalid flag %q: %v", i, flagStr, err)
		}
		if flag["level"] != float64(10) || flag["curExp"] != float64(0) {
			t.Fatalf("roll %d unexpected wing flag: %v", i, flag)
		}
		for key, base := range map[string]int{"mainPropNum1": 100, "mainPropNum2": 200, "propNum1": 50, "propNum2": 20} {
			low, high := domainitem.WingStatRange(base, 4, 1.99)
			val, ok := wing.Properties[key].(int)
			if !ok || val < low || val > high {
				t.Fatalf("roll %d %s=%#v outside [%d,%d]", i, key, wing.Properties[key], low, high)
			}
		}
	}
}

func TestFix115_SoulStarExpiryAndLegacyCompatibility(t *testing.T) {
	srv, repo := newFix115TestServer(nil)

	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 1, "value": 4}}},
	}); rec.Code != http.StatusOK {
		t.Fatalf("weapon soul type 1 should pass, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 8, "value": 2}}},
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("weapon soul type 8 should fail, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1002, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 3, "value": 5}}},
	}); rec.Code != http.StatusOK {
		t.Fatalf("armor template soul type 3 should pass, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1002, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 7, "value": 8}}},
	}); rec.Code != http.StatusOK {
		t.Fatalf("armor soul type 7 value 8 should pass (max 8), got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1002, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 7, "value": 9}}},
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("armor soul type 7 value 9 should fail (max 8), got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 1, "value": 14}}},
	}); rec.Code != http.StatusOK {
		t.Fatalf("weapon soul type 1 value 14 should pass (max 14), got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1002, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 8, "value": 16}}},
	}); rec.Code != http.StatusOK {
		t.Fatalf("armor soul type 8 value 16 should pass (max 16), got %d %s", rec.Code, rec.Body.String())
	}
	tplProv := srv.templateProvider.(*expiryTestTemplateProvider)
	tplProv.equips[1004] = &models.EquiptTemplateTemplate{ID: 1004, Name: "Thuẫn", Kind: 1, Position: 7, Type: 200, ReqLevel: 50, StackMax: 1, ColorCode: 3, ActivePropType: 3, ActivePropNum: 2}
	tplProv.equips[1005] = &models.EquiptTemplateTemplate{ID: 1005, Name: "Chủy Thủ", Kind: 1, Position: 7, Type: 203, ReqLevel: 50, StackMax: 1, ColorCode: 3, ActivePropType: 1, ActivePropNum: 2}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1004, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 5, "value": 14}}},
	}); rec.Code != http.StatusOK {
		t.Fatalf("offhand shield pos=7 type=200 should allow defense soul 5=14, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1004, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 1, "value": 2}}},
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("offhand shield pos=7 type=200 should reject attack soul 1, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1004, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 3, "value": 2}}},
	}); rec.Code != http.StatusOK {
		t.Fatalf("offhand shield exact template default (3,2) should pass, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1005, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 1, "value": 14}}},
	}); rec.Code != http.StatusOK {
		t.Fatalf("offhand dagger pos=7 type=203 should allow attack soul 1=14, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1005, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"propLines": []map[string]interface{}{{"slot": "active", "type": 5, "value": 2}}},
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("offhand dagger pos=7 type=203 should reject defense soul 5, got %d %s", rec.Code, rec.Body.String())
	}

	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"strengthenLevel": 10},
	}); rec.Code != http.StatusOK {
		t.Fatalf("equip star 10 should pass, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"strengthenLevel": 11},
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("equip star 11 should fail, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1003, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"strengthenLevel": 20},
	}); rec.Code != http.StatusOK {
		t.Fatalf("artifact star 20 should pass, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1003, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"strengthenLevel": 21},
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("artifact star 21 should fail, got %d %s", rec.Code, rec.Body.String())
	}

	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 5003, "templateTableId": 29, "count": 1,
		"options": map[string]interface{}{"expiresInMinutes": 60},
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("stackable permanent table-29 item with expiresInMinutes=60 should fail, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"expiresInMinutes": -1},
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("negative expiresInMinutes should fail, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"expiresInMinutes": 5256001},
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("overflow expiresInMinutes should fail, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"expiresInMinutes": 60, "rawProperties": map[string]interface{}{"t": "-1"}},
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("expiresInMinutes + rawProperties.t should fail, got %d %s", rec.Code, rec.Body.String())
	}

	beforeLegacy := len(repo.items)
	if rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1, "createdBy": "admin-dashboard",
		"options": map[string]interface{}{"binded": true, "color": 4, "preNameType": 5},
	}); rec.Code != http.StatusOK {
		t.Fatalf("legacy payload should succeed, got %d %s", rec.Code, rec.Body.String())
	}
	legacy := repo.items[beforeLegacy]
	if !legacy.IsBound || legacy.ColorCode != 4 || legacy.Properties["color"] != 3 || legacy.Properties["preNameType"] != 5 || legacy.Properties["maker"] != "admin-dashboard" {
		t.Fatalf("unexpected legacy item state: bound=%v colorCode=%d props=%v", legacy.IsBound, legacy.ColorCode, legacy.Properties)
	}
}
