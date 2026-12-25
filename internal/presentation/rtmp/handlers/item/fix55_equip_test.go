// FIX_55: putting on or taking off gear and artifacts pushes the shining set and the artifact skills to both clients.
package item

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"testing"

	appmw "mcgame-server/internal/application/magicweapon"
	appskill "mcgame-server/internal/application/skill"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix55Wire struct {
	fix51Wire
	argsMu sync.Mutex
	last   map[string][]interface{}
	props  map[string]interface{}
}

func (w *fix55Wire) WriteCommand(ctx context.Context, method string, args []interface{}) error {
	w.argsMu.Lock()
	defer w.argsMu.Unlock()
	w.last[method] = args
	if method == "onUPP" {
		body, _ := args[0].(map[string]interface{})
		if props, ok := body["property"].(map[string]interface{}); ok {
			w.props = props
		}
	}
	return w.fix51Wire.WriteCommand(ctx, method, args)
}

func (w *fix55Wire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}

func TestFIX55_EquipPushesSetsAndArtifactSkills(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		char := &domainchar.Character{ID: 1, Name: "hero", Level: 80, BagSlotNum: 210, CurrentHP: 100}
		items := memrepo.NewItems()
		for slot := 0; slot < 12; slot++ {
			items.Put(&domainitem.Item{ID: int64(slot + 1), CharacterID: 1, TemplateID: 5001 + slot, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped,
				SlotIndex: slot, StackCount: 1, StarLevel: 10, ColorCode: 5, Properties: map[string]interface{}{"maker": "Thợ", "q": 25}})
		}
		items.Put(&domainitem.Item{ID: 30, CharacterID: 1, TemplateID: 1418, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 5, StackCount: 1,
			Properties: map[string]interface{}{"t1": 4918}})
		h, ctx := buildItemTestHandlerWithRepo(t, char, items)
		load := func(table string, rows ...string) {
			raw := make([]json.RawMessage, len(rows))
			for i, row := range rows {
				raw[i] = json.RawMessage(row)
			}
			if err := h.gameData.GetCache().LoadTable(table, raw); err != nil {
				t.Fatal(err)
			}
		}
		load(models.TableEquiptTemplate, `{"id":1418,"kind":8,"type":801,"position":16,"color":0,"artifactSkill":"7-11","stackMax":1}`, `{"id":5012,"kind":1,"position":12,"stackMax":1}`)
		load("TBL_SKILL", `{"id":4918,"kind":2,"level":1,"use_env":5,"buff_id":1649}`)
		load("TBL_BUFF", `{"id":1649,"kind":3,"percent_flag":1,"prop1":1,"prop_num1":7}`)
		skillRepo := memrepo.NewSkills(1)
		skills := appskill.NewService(skillRepo, zap.NewNop())
		skills.SetGameDataManager(h.gameData)
		granter := appmw.NewSkillGranter(h.itemService, skills, h.gameData, zap.NewNop())
		h.itemService.AddCharacterBonusProvider(granter)
		h.SetMWSkillGranter(granter)
		h.SetMWSkillUpdatePusher(func(ctx context.Context, conn *infrartmp.Connection, charID int64) {
			list, _ := skills.GetSkillsForCallback(ctx, charID)
			_ = conn.SendCallback("onMWeaponSkillUpdate", list, true)
		})
		wire := &fix55Wire{fix51Wire: fix51Wire{kind: kind, sent: map[string]int{}}, last: map[string][]interface{}{}}
		conn := infrartmp.NewConnection(1, &itemStubNetConn{}, nil, zap.NewNop())
		conn.SetTransport(wire)
		conn.SetProtocol(kind)
		ctx.Connection = conn
		hp := func() int { return wire.props["finalHp"].(int) }

		if _, err := h.EquipOff(ctx, []interface{}{float64(12)}); err != nil {
			t.Fatal(err)
		}
		bare := hp()
		if wire.props["starType"] != 0 || wire.props["makerActive"] != false {
			t.Fatalf("%s: eleven pieces keep a set: %v %v", kind, wire.props["starType"], wire.props["makerActive"])
		}
		if _, err := h.EquipOn(ctx, []interface{}{float64(12), float64(11)}); err != nil {
			t.Fatal(err)
		}
		if wire.props["starType"] != 10 || wire.props["qualityType"] != 20 || hp() != bare+bare*70/100 {
			t.Fatalf("%s: star %v quality %v hp %v from %v", kind, wire.props["starType"], wire.props["qualityType"], hp(), bare)
		}
		if _, err := h.EquipOn(ctx, []interface{}{float64(30), float64(15)}); err != nil {
			t.Fatal(err)
		}
		pushed, _ := wire.last["onMWeaponSkillUpdate"][0].([]map[string]interface{})
		if !slices.Equal(skillRepo.IDs(1), []int{4918}) || len(pushed) != 1 || hp() != bare+bare*77/100 {
			t.Fatalf("%s: skills %v pushed %v hp %v", kind, skillRepo.IDs(1), pushed, hp())
		}
		if _, err := h.EquipOff(ctx, []interface{}{float64(16)}); err != nil {
			t.Fatal(err)
		}
		pushed, _ = wire.last["onMWeaponSkillUpdate"][0].([]map[string]interface{})
		if len(skillRepo.IDs(1)) != 0 || len(pushed) != 0 || hp() != bare+bare*70/100 {
			t.Fatalf("%s: after removal skills %v pushed %v hp %v", kind, skillRepo.IDs(1), pushed, hp())
		}
	}
}
