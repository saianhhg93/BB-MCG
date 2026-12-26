// FIX_76 on Flash and H5: the arguments as both clients send them, the answers they read and the pushes that keep the
// panel, the bag, the money and the owner's stats up to date without a relog.
package fairy

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/yutopp/go-amf0"
	appfairy "mcgame-server/internal/application/fairy"
	appitem "mcgame-server/internal/application/item"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domainfairy "mcgame-server/internal/domain/fairy"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix76Client struct {
	t        *testing.T
	kind     string
	wire     *fix57Wire
	conn     *rtmp.Connection
	rpc      *rtmp.RPCDispatcher
	features *memrepo.Features
	items    *memrepo.Items
	chars    *memrepo.Characters
}

func newFix76Client(t *testing.T, kind string) *fix76Client {
	tables := memrepo.FairyTables(t)
	tables["TBL_ITEM_TEMPLATE"] = []string{
		`{"id":7,"type":601,"stackMax":999}`, `{"id":3390,"type":501,"stackMax":99999}`, `{"id":3583,"type":501,"stackMax":99}`,
		`{"id":3577,"type":521,"reqLevel":11,"stackMax":99}`,
	}
	data := memrepo.GameData(t, tables)
	c := &fix76Client{
		t: t, kind: kind, wire: &fix57Wire{kind: kind}, features: memrepo.NewFeatures(), items: memrepo.NewItems(), rpc: rtmp.NewRPCDispatcher(zap.NewNop()),
		chars: memrepo.NewCharacters(&domainchar.Character{ID: 10, Name: "hero", Level: 80, Gold: 5000, Money: 500000, Strength: 100}),
	}
	stats := appstatfeature.NewService(c.features, zap.NewNop())
	stats.SetGameDataManager(data)
	itemSvc := appitem.NewService(c.items, zap.NewNop())
	itemSvc.SetGameDataManager(data)
	itemSvc.SetCharacterBonusProvider(stats)
	svc := appfairy.NewService(c.features, c.chars, itemSvc, data, zap.NewNop())
	svc.SetSkillData(data)
	h := NewHandler(svc, zap.NewNop())
	h.SetItemService(itemSvc)
	h.SetCharacterService(c.chars)
	h.RegisterHandlers(c.rpc)
	c.conn = rtmp.NewConnection(1, nil, nil, zap.NewNop())
	c.conn.SetProtocol(kind)
	c.conn.SetTransport(c.wire)
	c.conn.SetCharacter("10")
	row := map[string]interface{}{"id": 1, "tid": 11, "exp": 0, "gexp": domainfairy.GrowExp[10], "doh": 5000, "state": 0, "ste": 50.0, "steG": 9.0}
	if err := c.features.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{CharacterID: 10, FeatureKey: "fairy", State: map[string]interface{}{"fairy": map[string]interface{}{"1": row}}}); err != nil {
		t.Fatal(err)
	}
	for id, stack := range map[int64][2]int{501: {7, 5}, 502: {3390, 1}, 503: {3390, 100}, 504: {3577, 1}, 505: {3583, 1}} {
		c.items.Put(&domainitem.Item{ID: id, CharacterID: 10, TemplateID: stack[0], ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id - 500), StackCount: stack[1]})
	}
	return c
}

func (c *fix76Client) list(ids ...float64) interface{} {
	if c.kind == "ws" {
		out := make([]interface{}, len(ids))
		for i, id := range ids {
			out[i] = id
		}
		return out
	}
	out := amf0.ECMAArray{}
	for i, id := range ids {
		out[fmt.Sprint(i)] = id
	}
	return out
}

func (c *fix76Client) call(rpc string, args ...interface{}) (map[string]interface{}, []string) {
	c.t.Helper()
	c.wire.take()
	answer, err := c.rpc.Dispatch(c.conn, rpc, args)
	if err != nil {
		c.t.Fatal(err)
	}
	result, _ := answer.(map[string]interface{})
	return result, c.wire.take()
}

func (c *fix76Client) pushed(step string, got []string, want ...string) {
	c.t.Helper()
	for _, prefix := range want {
		found := false
		for _, push := range got {
			found = found || strings.HasPrefix(push, "["+prefix)
		}
		if !found {
			c.t.Errorf("%s %s: no push %q in %.900v", c.kind, step, prefix, got)
		}
	}
}

func TestFIX76_EveryPanelActionOnBothClients(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		c := newFix76Client(t, kind)
		roster, _ := c.call("initCharFairy")
		if entry := roster["1"].(map[string]interface{}); entry["exp"] != int64(1) || entry["flag"].(map[string]interface{})["gnum"] != 20 {
			t.Fatalf("%s roster %v", kind, entry)
		}
		if _, got := c.call("addFairyExp", 1.0, c.list(502, 503), 1.0); len(got) != 2 {
			t.Errorf("%s: a resting fairy changes no stats: %v", kind, got)
		}
		_, got := c.call("changeFairyState", 1.0, 1.0)
		c.pushed("guard", got, "onUpdateFairy 1 binded 1", "onUpdateFairy 1 state 1", "onFairyOn", "onUPP", "onInitViewProp")

		answer, got := c.call("addFairyExp", 1.0, c.list(503), 1.0)
		if answer["f"] != true || answer["num"] != 1 || answer["en"] != 8 || c.items.Total(3390) != 99 {
			t.Errorf("%s exp: %v", kind, answer)
		}
		c.pushed("exp", got, "onUpdateFairy 1 exp 451", "onUpChaSlotStackNum", "onUPP", "onInitViewProp")

		answer, got = c.call("fairyRaise", 1.0, 501.0, 1.0)
		if answer["f"] != true || answer["num"] != 4 {
			t.Errorf("%s satiety: %v", kind, answer)
		}
		c.pushed("satiety", got, "onUpdateFairy 1 doh 5100", "onUpChaSlotStackNum", "onUPP")
		if answer, _ = c.call("fairyRaise", 1.0, 503.0, 1.0); answer["f"] != false || answer["code"] != "item" {
			t.Errorf("%s wrong food: %v", kind, answer)
		}

		answer, got = c.call("fairyGrowUp", 1.0, 1.0)
		if answer["f"] != true || answer["gnum"] != 19 {
			t.Errorf("%s growth: %v", kind, answer)
		}
		c.pushed("growth", got, "onMinusMoney 10 gold 39 4961", "onUpdateFairy 1 gexp ", "onUPP", "onInitViewProp")
		_, got = c.call("fairyGrowUp", 1.0, 0.0)
		c.pushed("silver", got, "onMinusMoney 10 money 100000 400000")

		answer, got = c.call("onSkill", 1.0, 504.0)
		if answer["flag"] != true || answer["sindex"] != "s1" {
			t.Errorf("%s learn: %v", kind, answer)
		}
		c.pushed("learn", got, "onDelCharactorSlot", "onUPP")
		answer, got = c.call("upFairySkill", 1.0, 1.0)
		if answer["flag"] != true {
			t.Errorf("%s raise skill: %v", kind, answer)
		}
		c.pushed("raise skill", got, "onDelCharactorSlot", "onUPP")
		if answer, _ = c.call("onSkill", 1.0, 999.0); answer["flag"] != false || answer["sindex"] != 1 {
			t.Errorf("%s learn refused: %v", kind, answer)
		}
		if answer, _ = c.call("upFairySkill", 1.0, 1.0); answer["flag"] != false || answer["sindex"] != 2 {
			t.Errorf("%s raise refused: %v", kind, answer)
		}

		answer, got = c.call("setFairyResList", 5.0)
		if answer["actFairyList"] != "5" {
			t.Errorf("%s look: %v", kind, answer)
		}
		c.pushed("look", got, "onMinusMoney 10 gold 550 4411")
		answer, got = c.call("setFairyResList", 8.0)
		if answer["actFairyList"] != "5" || c.chars.Get(10).Gold != 4411 {
			t.Errorf("%s refused look loses the list: %v", kind, answer)
		}
		c.pushed("refused look", got, "onSystemMidMsg")
		if answer, got = c.call("setFairyRes", 5.0, 2.0); answer["tid"] != 5 {
			t.Errorf("%s wear: %v", kind, answer)
		}
		c.pushed("wear", got, "onFairyOn map[cid:10 fairy:map[resCode:2060100300005]]")
		_, got = c.call("setFairyRes", 5.0, 1.0)
		c.pushed("own model", got, "onFairyOn map[cid:10 fairy:map[resCode:2060100300011]]")

		_, got = c.call("changeFairyState", 1.0, 0.0)
		c.pushed("rest", got, "onUpdateFairy 1 state 0", "onFairyOff 10", "onUPP", "onInitViewProp")
	}
}

func TestFIX76_BattleOrderIsReadFromBothClients(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		c := newFix76Client(t, kind)
		c.call("onSkill", 1.0, 504.0)
		roster, _ := c.call("initCharFairy")
		skill := roster["1"].(map[string]interface{})["skillFlag"].(map[string]interface{})["s1"].(int)
		c.call("fairySkillConfigChange", 1.0, map[string]interface{}{"0": map[string]interface{}{"c0": -1.0, "c1": float64(skill)}, "1": amf0.ECMAArray{"c4": float64(skill)}, "select": 1.0})
		roster, _ = c.call("initCharFairy")
		config := roster["1"].(map[string]interface{})["skillConfig"].(map[string]interface{})
		text := fmt.Sprint(config["1"])
		if fmt.Sprint(config["select"]) != "1" || !strings.Contains(text, "c4:") {
			t.Errorf("%s: %v", kind, config)
		}
	}
}
