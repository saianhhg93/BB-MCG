// Class quest specialty herb NPCs (1681-1686 -> items 3260-3265, FIX_84 C).
package npc

import (
	"errors"
	"sync"

	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"
)

var classHerbNPCItems = map[int]int{
	1681: 3260,
	1682: 3261,
	1683: 3262,
	1684: 3263,
	1685: 3264,
	1686: 3265,
}

func (h *Handler) lockClassHerb(characterID int64) func() {
	v, _ := h.classHerbLocks.LoadOrStore(characterID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (h *Handler) tryHandleClassHerbNPCClick(ctx *rtmp.RPCContext, characterID int64, npcID int) (bool, error) {
	herbItemID, ok := classHerbNPCItems[npcID]
	if !ok {
		return false, nil
	}
	if ctx == nil || ctx.Connection == nil || h.questService == nil || h.itemService == nil {
		return true, nil
	}

	unlock := h.lockClassHerb(characterID)
	activeQuests, err := h.questService.GetActiveQuests(ctx.Context, characterID)
	if err != nil {
		unlock()
		return true, err
	}

	needed := false
	for _, qp := range activeQuests {
		if qp == nil || !appquest.IsClassHerbQuest(qp.QuestID) {
			continue
		}
		for i := range qp.Objectives {
			obj := &qp.Objectives[i]
			if obj.Target != herbItemID {
				continue
			}
			held, cErr := h.itemService.CountCarriedItemsByTemplate(ctx.Context, characterID, obj.Target, obj.ItemTableType, appquest.CollectObjectiveColorFilter(obj))
			if cErr != nil {
				unlock()
				return true, cErr
			}
			if held < obj.Required {
				needed = true
				break
			}
		}
		if needed {
			break
		}
	}

	if !needed {
		unlock()
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn chưa cần dược liệu này.")
		return true, nil
	}

	ledger := h.itemService.OpenLedger(characterID)
	grant := appitem.BagGrant{
		TemplateID: herbItemID,
		ItemType:   domainitem.ItemTypeConsumable,
		Count:      1,
		IsBound:    true,
	}
	if err := ledger.Room(ctx.Context, grant); err != nil {
		unlock()
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Túi đồ đã đầy, không thể nhận thêm dược liệu.")
			return true, nil
		}
		return true, err
	}
	added, err := ledger.Give(ctx.Context, grant)
	if err != nil {
		_ = ledger.Undo(ctx.Context)
		unlock()
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Túi đồ đã đầy, không thể nhận thêm dược liệu.")
			return true, nil
		}
		return true, err
	}
	rtmputils.SendLedger(ctx.Connection, ledger, h.itemService.BuildClientItemDTO)

	itemName := h.getItemTemplateName(herbItemID)
	itemKind := 0
	if tpl := h.getItemTemplate(herbItemID); tpl != nil {
		itemKind = int(tpl.Kind)
	}
	colorCode := 0
	if added != nil {
		colorCode = added.ColorCode
	}
	_ = ctx.Connection.SendCallback("onAddItem", map[string]interface{}{
		"i":  herbItemID,
		"q":  1,
		"s":  "",
		"c":  colorCode,
		"t":  29,
		"n":  itemName,
		"tt": itemKind,
	})
	unlock()

	if h.questNotify != nil {
		h.questNotify.PushCollectQuestNpcStates(ctx, characterID)
	}
	return true, nil
}
