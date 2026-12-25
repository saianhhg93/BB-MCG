// FIX_63(B) callback tests: skillGemSet and skillGemRemove push exactly one onUPP and one onInitViewProp
// with updated passive stats on success, and zero stat pushes on failure.
package skillgem

import (
	"context"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appclasspassive "mcgame-server/internal/application/classpassive"
	appitem "mcgame-server/internal/application/item"
	appskillgem "mcgame-server/internal/application/skillgem"
	appstoneseal "mcgame-server/internal/application/stoneseal"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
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

func TestFIX63B_SkillGemSetAndRemovePushUPPAndInitViewProp(t *testing.T) {
	ctxBg := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {`{"id":300,"kind":1,"type":100,"position":3,"name":"Vũ Khí"}`},
		"TBL_ITEM_TEMPLATE":   {`{"id":9991,"name":"Sách Kỹ Năng - Cường Thể 10","type":505,"kind":1,"skillId":1725,"reqClass":"|1|","stackMax":10}`},
		"TBL_SKILL":           {`{"id":1725,"name":"Cường Thể","code_name":"SKILL111041","level":10,"kind":2,"type":11,"use_env":1,"req_class":"|1|","buff_id":46}`},
		"TBL_BUFF":            {`{"id":46,"percent_flag":1,"prop1":1,"prop_num1":29,"prop2":15,"prop_num2":10,"prop3":16,"prop_num3":10}`},
	})

	char := &domainchar.Character{ID: 1, Name: "Mage", ClassID: 4, Level: 100, Stamina: 50, Strength: 50, BagSlotNum: 50}
	char.RecalculateStats()
	baseMaxHP := char.MaxHP
	char.CurrentHP = baseMaxHP

	chars := memrepo.NewCharacters(char)
	dur := 100
	equipItem := &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 300, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 3, StackCount: 1, Durability: &dur}
	bookItem := &domainitem.Item{ID: 2, CharacterID: 1, TemplateID: 9991, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	items := memrepo.NewItems(equipItem, bookItem)

	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	features := memrepo.NewFeatures()
	_ = features.UpsertCharacterFeatureState(ctxBg, &domainfeature.CharacterFeatureState{
		CharacterID: 1,
		FeatureKey:  domainfeature.FeatureStoneSeal,
		State: map[string]interface{}{
			"stone": map[string]interface{}{
				"3": map[string]interface{}{
					"lvl": 5,
					"data": map[string]interface{}{
						"s1": 1, "s2": 1, "s3": 1, "s4": 1, "s5": 1,
						"s6": 1, "s7": 1, "s8": 1, "s9": 1, "s10": 1,
					},
				},
			},
		},
	})
	stoneSealSvc := appstoneseal.NewService(features, chars, itemSvc, zap.NewNop())
	gemSvc := appskillgem.NewService(features, chars, itemSvc, stoneSealSvc, gd, zap.NewNop())
	itemSvc.AddCharacterBonusProvider(appclasspassive.NewService(nil, gemSvc, gd, zap.NewNop()))

	charSvc := appchar.NewService(chars, zap.NewNop())
	h := NewHandler(gemSvc, zap.NewNop())
	h.SetPushDeps(charSvc, itemSvc)

	writer := newCaptureWriter()
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(writer)
	conn.SetCharacter("1")
	conn.SetSceneInfo(1, 1)
	rpcCtx := &rtmp.RPCContext{Context: ctxBg, Connection: conn, CharacterID: "1"}

	resFail, _ := h.SkillGemSet(rpcCtx, []interface{}{float64(99), float64(2), false})
	if resFail.(map[string]interface{})["flag"] != false {
		t.Fatalf("expected invalid slot failure, got %v", resFail)
	}
	if sent := writer.drain(); len(sent["onUPP"]) != 0 || len(sent["onInitViewProp"]) != 0 {
		t.Fatalf("failed SkillGemSet must not push stats, got %v", sent)
	}

	resSet, _ := h.SkillGemSet(rpcCtx, []interface{}{float64(3), float64(2), false})
	if resSet.(map[string]interface{})["flag"] != true {
		t.Fatalf("expected SkillGemSet success, got %v", resSet)
	}
	sentSet := writer.drain()
	if len(sentSet["onUPP"]) != 1 || len(sentSet["onInitViewProp"]) != 1 {
		t.Fatalf("SkillGemSet: got %d onUPP and %d onInitViewProp, want 1/1", len(sentSet["onUPP"]), len(sentSet["onInitViewProp"]))
	}
	wantHP := baseMaxHP + baseMaxHP*29/100
	if upp := sentSet["onUPP"][0][0].(map[string]interface{}); upp["finalHp"] != wantHP || upp["finalReduceHurt1"] != 10 {
		t.Fatalf("SkillGemSet onUPP = hp:%v rh1:%v, want %d/10", upp["finalHp"], upp["finalReduceHurt1"], wantHP)
	}

	resRem, _ := h.SkillGemRemove(rpcCtx, []interface{}{float64(3)})
	if resRem.(map[string]interface{})["flag"] != true {
		t.Fatalf("expected SkillGemRemove success, got %v", resRem)
	}
	sentRem := writer.drain()
	if len(sentRem["onUPP"]) != 1 || len(sentRem["onInitViewProp"]) != 1 {
		t.Fatalf("SkillGemRemove: got %d onUPP and %d onInitViewProp, want 1/1", len(sentRem["onUPP"]), len(sentRem["onInitViewProp"]))
	}
	if upp := sentRem["onUPP"][0][0].(map[string]interface{}); upp["finalHp"] != baseMaxHP || upp["finalReduceHurt1"] != 0 {
		t.Fatalf("SkillGemRemove onUPP = hp:%v rh1:%v, want %d/0", upp["finalHp"], upp["finalReduceHurt1"], baseMaxHP)
	}
}
