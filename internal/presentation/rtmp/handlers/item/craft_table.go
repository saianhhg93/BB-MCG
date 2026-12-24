// Craft table: one locked crafting step of one character. Materials go through the item ledger, money and gold are
// remembered, and any failure gives everything back. Gear is worked on as a clone and written once, as the last action,
// so a player can never lose materials without the result or keep the result without paying.
package item

import (
	"math/rand"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	gamedatamodels "mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	noticeCraftBagFull    = "Túi đồ không đủ chỗ trống!"
	noticeCraftNoMoney    = "Không đủ bạc!"
	noticeCraftNoGold     = "Không đủ tiền vàng!"
	noticeCraftWrongItems = "Vui lòng đặt chính xác trang bị và nguyên liệu!"
	noticeCraftNeedBound  = "Phải là trang bị đã khóa!"
	noticeCraftNeedPurple = "Phải là trang bị tím trở lên đã khóa!"
	noticeCraftSameLevel  = "Vui lòng đặt nguyên liệu cùng cấp!"
	noticeCraftOrangeGear = "Trang bị cam cần sử dụng nguyên liệu đều là cấp 5 hoặc đều là cấp 6"
	noticeCraftFailed     = "Không thể chế tạo, nguyên liệu đã được hoàn lại!"
)

var craftRoll = rand.Float64

type craftTable struct {
	h       *Handler
	ctx     *rtmp.RPCContext
	charID  int64
	char    *character.Character
	ledger  *appitem.Ledger
	money   int64
	gold    int64
	release func()
}

func (h *Handler) openCraftTable(ctx *rtmp.RPCContext) (*craftTable, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	release := h.lockCharacterItems(charID)
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		release()
		return nil, pkgerrors.ErrCharacterNotFound
	}
	return &craftTable{h: h, ctx: ctx, charID: charID, char: char, ledger: h.itemService.OpenLedger(charID), release: release}, nil
}

func (t *craftTable) gear(itemID int64) (*domainitem.Item, *gamedatamodels.EquiptTemplateTemplate) {
	it, err := t.h.itemService.GetItemByID(t.ctx.Context, t.charID, itemID)
	if err != nil || it == nil || !it.IsEquipment() {
		return nil, nil
	}
	tpl := t.h.itemService.GetEquipmentTemplate(it.TemplateID)
	if tpl == nil {
		return nil, nil
	}
	gear := it.Clone()
	if gear.Properties == nil {
		gear.Properties = make(map[string]interface{})
	}
	return gear, tpl
}

func (t *craftTable) material(ref craftMaterialRef) *domainitem.Item {
	it, err := t.h.getCraftMaterialItem(t.ctx, t.charID, ref)
	if err != nil || it == nil || it.IsEquipment() {
		return nil
	}
	if ref.tempBagFlag != (it.SlotType == domainitem.SlotTypeTempBag) {
		return nil
	}
	return it.Clone()
}

func (t *craftTable) take(itemID int64, count int) bool {
	if err := t.ledger.Take(t.ctx.Context, itemID, count); err != nil {
		t.cancel(noticeCraftWrongItems, err)
		return false
	}
	return true
}

func (t *craftTable) payMoney(cost int64) bool {
	if cost <= 0 {
		return true
	}
	if !charHasMoney(t.char, cost) {
		t.cancel(noticeCraftNoMoney, nil)
		return false
	}
	charDeductMoney(t.char, cost)
	if err := t.h.charService.Update(t.ctx.Context, t.char); err != nil {
		charDeductMoney(t.char, -cost)
		t.cancel(noticeCraftFailed, err)
		return false
	}
	t.money += cost
	return true
}

func (t *craftTable) payGold(cost int64) bool {
	if cost <= 0 {
		return true
	}
	if !charHasGold(t.char, cost) {
		t.cancel(noticeCraftNoGold, nil)
		return false
	}
	charDeductGold(t.char, cost)
	if err := t.h.charService.Update(t.ctx.Context, t.char); err != nil {
		charDeductGold(t.char, -cost)
		t.cancel(noticeCraftFailed, err)
		return false
	}
	t.gold += cost
	return true
}

func (t *craftTable) give(grant appitem.BagGrant) (*domainitem.Item, bool) {
	if err := t.ledger.Room(t.ctx.Context, grant); err != nil {
		t.cancel(noticeCraftBagFull, nil)
		return nil, false
	}
	product, err := t.ledger.Give(t.ctx.Context, grant)
	if err != nil {
		t.cancel(noticeCraftFailed, err)
		return nil, false
	}
	return product, true
}

func (t *craftTable) save(gear *domainitem.Item) bool {
	if err := t.h.itemService.SaveEquipment(t.ctx.Context, t.charID, gear); err != nil {
		t.cancel(noticeCraftFailed, err)
		return false
	}
	return true
}

func (t *craftTable) cancel(notice string, cause error) {
	if cause != nil {
		t.h.logger.Warn("Craft step cancelled", zap.Int64("char_id", t.charID), zap.String("notice", notice), zap.Error(cause))
	}
	if err := t.ledger.Undo(t.ctx.Context); err != nil {
		t.h.logger.Error("Craft step could not return every material", zap.Int64("char_id", t.charID), zap.Error(err))
	}
	if t.money > 0 || t.gold > 0 {
		charDeductMoney(t.char, -t.money)
		charDeductGold(t.char, -t.gold)
		if err := t.h.charService.Update(t.ctx.Context, t.char); err != nil {
			t.h.logger.Error("Craft step could not refund", zap.Int64("char_id", t.charID), zap.Int64("money", t.money), zap.Int64("gold", t.gold), zap.Error(err))
		}
		t.money, t.gold = 0, 0
	}
	t.push()
	if notice != "" {
		t.h.notify(t.ctx, notice)
	}
}

func (t *craftTable) push() {
	changes := rtmputils.SendLedger(t.ctx.Connection, t.ledger, t.h.itemDTO)
	if changes.TempBag {
		rtmputils.SendTempBag(t.ctx, t.h.itemService, t.char)
	}
	if t.money > 0 {
		t.ctx.Connection.SendCallback("onUPP", charMoneyUpdatePayload(t.char))
	}
	if t.gold > 0 {
		t.ctx.Connection.SendCallback("onUPP", charGoldUpdatePayload(t.char))
	}
}

func (t *craftTable) finish(gear *domainitem.Item) {
	t.push()
	if gear == nil {
		return
	}
	t.ctx.Connection.SendCallback("onAddCharactorSlot", t.h.itemDTO(gear))
	t.h.refreshWornGear(t.ctx, t.charID, gear)
}

func (h *Handler) refreshWornGear(ctx *rtmp.RPCContext, charID int64, gear *domainitem.Item) {
	if gear.SlotType == domainitem.SlotTypePetEquipped {
		h.refreshPetGear(ctx, charID, gear.ID)
		return
	}
	if !gear.IsEquipped() {
		return
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	h.syncHPMPAfterEquipChange(ctx.Context, ctx.Connection, char)
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
	h.sendCharacterElementUpdate(ctx, char)
	ctx.Connection.SendCallback("onInitViewProp", h.getCharacterViewProps(ctx.Context, char))
	ctx.Connection.SendCallback("onEquipActiveList", h.itemService.BuildEquipActiveList(ctx.Context, charID))
	h.sendEquipAppearanceCallbacks(ctx, char, gear)
}

func (h *Handler) refreshPetGear(ctx *rtmp.RPCContext, charID, itemID int64) {
	if h.petService == nil {
		return
	}
	pets, err := h.petService.GetPetList(ctx.Context, charID)
	if err != nil {
		return
	}
	for _, pet := range pets {
		for slot := 1; pet != nil && slot <= domainpet.TotalPetEquipmentSlots; slot++ {
			if pet.EquipmentItemID(slot) == itemID {
				rtmputils.SendPetSkillSlots(ctx.Connection, pet, slot)
				rtmputils.SendPetPropRefresh(ctx.Connection, pet)
				return
			}
		}
	}
}
