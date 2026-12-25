// FIX_63(B) callback tests: using a skill book (type=505) or opening a skill award box (type=34)
// pushes exactly one onUPP and one onInitViewProp with updated passive stats; failures push neither.
package item

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	appclasspassive "mcgame-server/internal/application/classpassive"
	appskill "mcgame-server/internal/application/skill"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
)

type captureWriter struct {
	mu   sync.Mutex
	sent map[string][][]interface{}
}

func newCaptureWriter() *captureWriter {
	return &captureWriter{sent: map[string][][]interface{}{}}
}

func (c *captureWriter) WriteCommand(_ context.Context, method string, args []interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sent[method] = append(c.sent[method], args)
	return nil
}
func (c *captureWriter) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return c.WriteCommand(ctx, method, args)
}
func (c *captureWriter) WriteResult(context.Context, int64, interface{}) error { return nil }
func (c *captureWriter) WriteError(context.Context, int64, error) error        { return nil }
func (c *captureWriter) Kind() string                                          { return "rtmp" }
func (c *captureWriter) Close() error                                          { return nil }
func (c *captureWriter) drain() map[string][][]interface{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := c.sent
	c.sent = map[string][][]interface{}{}
	return out
}

func TestFIX63B_SkillBookAndAwardBoxPushUPPAndInitViewProp(t *testing.T) {
	char := &domainchar.Character{ID: 1, Name: "Hero", ClassID: 1, Level: 100, Stamina: 50, Strength: 50, Intelligence: 50}
	char.RecalculateStats()
	baseMaxHP := char.MaxHP
	char.CurrentHP = baseMaxHP

	book1 := &domainitem.Item{ID: 101, CharacterID: 1, TemplateID: 50001, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 2}
	box := &domainitem.Item{ID: 102, CharacterID: 1, TemplateID: 50002, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 2}

	handler, ctx := buildItemTestHandler(t, char, book1, box)
	writer := newCaptureWriter()
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(writer)
	conn.SetCharacter("1")
	ctx.Connection = conn

	_ = handler.gameData.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{
		itemSkillRawJSON(t, map[string]interface{}{"id": 50001, "name": "Sách Kỹ Năng - Cường Thể 10", "type": 505, "kind": 1, "skillId": 1725, "reqClass": "|1|", "reqLevel": 1, "stackMax": 10}),
		itemSkillRawJSON(t, map[string]interface{}{"id": 50002, "name": "Rương Cường Thể", "type": 509, "kind": 1, "stackMax": 10}),
	})
	_ = handler.gameData.GetCache().LoadTable(models.TableSkill, []json.RawMessage{
		itemSkillRawJSON(t, map[string]interface{}{"id": 1725, "name": "Cường Thể", "code_name": "SKILL111041", "level": 10, "kind": 2, "type": 11, "use_env": 1, "req_class": "|1|", "buff_id": 46}),
		itemSkillRawJSON(t, map[string]interface{}{"id": 1745, "name": "Động Sát", "code_name": "SKILL111061", "level": 10, "kind": 2, "type": 11, "use_env": 1, "req_class": "|1|", "buff_id": 26}),
	})
	_ = handler.gameData.GetCache().LoadTable(models.TableBuff, []json.RawMessage{
		itemSkillRawJSON(t, map[string]interface{}{"id": 46, "percent_flag": 1, "prop1": 1, "prop_num1": 29, "prop2": 15, "prop_num2": 10, "prop3": 16, "prop_num3": 10}),
		itemSkillRawJSON(t, map[string]interface{}{"id": 26, "percent_flag": 1, "prop1": 7, "prop_num1": 50, "prop2": 8, "prop_num2": 25}),
	})
	_ = handler.gameData.GetCache().LoadTable(models.TableItemAward, []json.RawMessage{
		itemSkillRawJSON(t, map[string]interface{}{"id": 1, "item_id": 50002, "award_id": 1745, "type": 34, "count": 1, "rate": 100, "payload": map[string]interface{}{"guaranteed": true}}),
	})
	handler.itemService.SetGameDataManager(handler.gameData)

	skillRepo := newItemSkillTestRepo()
	skillSvc := appskill.NewService(skillRepo, zaptest.NewLogger(t))
	skillSvc.SetCharacterRepository(&itemTestCharacterRepo{char: char})
	skillSvc.SetGameDataManager(handler.gameData)
	handler.SetSkillService(skillSvc)
	handler.itemService.SetSkillService(skillSvc)
	handler.itemService.AddCharacterBonusProvider(appclasspassive.NewService(skillSvc, nil, handler.gameData, zap.NewNop()))

	if _, err := handler.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(book1.ID)}); err != nil {
		t.Fatalf("UseItem(book1) error = %v", err)
	}
	sent := writer.drain()
	if len(sent["onUPP"]) != 1 || len(sent["onInitViewProp"]) != 1 {
		t.Fatalf("book1 learn: got %d onUPP and %d onInitViewProp, want 1/1", len(sent["onUPP"]), len(sent["onInitViewProp"]))
	}
	wantHP := baseMaxHP + baseMaxHP*29/100
	upp := sent["onUPP"][0][0].(map[string]interface{})
	if upp["finalHp"] != wantHP || upp["finalReduceHurt1"] != 10 || upp["finalReduceHurt2"] != 10 {
		t.Fatalf("book1 onUPP = hp:%v rh:%v/%v, want %d/10/10", upp["finalHp"], upp["finalReduceHurt1"], upp["finalReduceHurt2"], wantHP)
	}

	_, _ = handler.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(book1.ID)})
	sentFail := writer.drain()
	if len(sentFail["onUPP"]) != 0 || len(sentFail["onInitViewProp"]) != 0 {
		t.Fatalf("duplicate book learn must push 0 stats, got %d onUPP and %d onInitViewProp", len(sentFail["onUPP"]), len(sentFail["onInitViewProp"]))
	}

	if _, err := handler.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(box.ID)}); err != nil {
		t.Fatalf("UseItem(box) error = %v", err)
	}
	sentBox := writer.drain()
	if len(sentBox["onUPP"]) != 1 || len(sentBox["onInitViewProp"]) != 1 {
		t.Fatalf("awardType=34 box: got %d onUPP and %d onInitViewProp, want 1/1", len(sentBox["onUPP"]), len(sentBox["onInitViewProp"]))
	}
	wantMagicDef := char.MagicDefense + char.MagicDefense*50/100
	wantHit := char.Hit + 25
	boxUPP := sentBox["onUPP"][0][0].(map[string]interface{})
	if boxUPP["finalMDefence"] != wantMagicDef || boxUPP["finalHit"] != wantHit {
		t.Fatalf("awardType=34 box onUPP = mdef:%v hit:%v, want %d/%d", boxUPP["finalMDefence"], boxUPP["finalHit"], wantMagicDef, wantHit)
	}

	_, _ = handler.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(box.ID)})
	sentBoxDup := writer.drain()
	if len(sentBoxDup["onUPP"]) != 0 || len(sentBoxDup["onInitViewProp"]) != 0 {
		t.Fatalf("duplicate awardType=34 box must push 0 stats, got %d onUPP and %d onInitViewProp", len(sentBoxDup["onUPP"]), len(sentBoxDup["onInitViewProp"]))
	}
}
