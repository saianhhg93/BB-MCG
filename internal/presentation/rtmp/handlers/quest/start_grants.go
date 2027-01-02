// Quest accept-time item grants, quest-bag pre-check, failure notice, and NPC click backfill for stuck players.
package quest

import (
	"context"
	"errors"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	msgQuestBagFullAccept = "Túi nhiệm vụ đã đầy, hãy dọn trống trước khi nhận nhiệm vụ."
	msgQuestBagFullRetry  = "Túi nhiệm vụ đã đầy, hãy dọn trống rồi bấm lại NPC giao nhiệm vụ để nhận vật phẩm."
)

type questStartItemGrant struct {
	templateID int
	amount     int
}

var questStartItemGrants = map[int][]questStartItemGrant{
	125: {
		{templateID: 587, amount: 1},
		{templateID: 588, amount: 1},
		{templateID: 589, amount: 1},
		{templateID: 590, amount: 1},
		{templateID: 591, amount: 1},
	},
	160:  {{templateID: 335, amount: 1}},
	162:  {{templateID: 515, amount: 1}},
	164:  {{templateID: 517, amount: 1}},
	1263: {{templateID: 971, amount: 1}},
	1802: {{templateID: 180, amount: 8}},
	1835: {{templateID: 1445, amount: 1}},
	3349: {
		{templateID: 1748, amount: 1},
		{templateID: 1746, amount: 1},
		{templateID: 1744, amount: 1},
	},
	3710: {
		{templateID: 1909, amount: 1},
		{templateID: 1905, amount: 1},
	},
	4608: {
		{templateID: 2099, amount: 1},
		{templateID: 2106, amount: 1},
	},
	4671: {{templateID: 2263, amount: 1}},
	7667: {{templateID: 4843, amount: 1}},
}

func (h *Handler) resolveQuestStartGrants(questID int) []questStartItemGrant {
	if h.gameDataManager != nil {
		if tpl := h.gameDataManager.GetQuest(questID); tpl != nil && tpl.StartGrantItem != nil && *tpl.StartGrantItem > 0 {
			qty := 1
			if tpl.StartGrantQty != nil && *tpl.StartGrantQty > 0 {
				qty = *tpl.StartGrantQty
			}
			return []questStartItemGrant{{templateID: *tpl.StartGrantItem, amount: qty}}
		}
	}
	if grants, ok := questStartItemGrants[questID]; ok {
		return grants
	}
	return nil
}

func (h *Handler) questRequiredItemAmount(questID int, templateID int) (int, bool) {
	if h.gameDataManager == nil {
		return 0, false
	}
	reqs := h.gameDataManager.GetQuestRequire(questID)
	total := 0
	found := false
	for _, req := range reqs {
		if req == nil {
			continue
		}
		if int(req.Kind) == domainquest.RequireKindItem && int(req.Type) == domainitem.TableItemTemplate && int(req.ItemID) == templateID {
			num := int(req.Num)
			if num <= 0 {
				num = 1
			}
			total += num
			found = true
		}
	}
	return total, found
}

func (h *Handler) pendingQuestStartGrants(ctx context.Context, characterID int64, questID int) ([]questStartItemGrant, error) {
	grants := h.resolveQuestStartGrants(questID)
	if len(grants) == 0 {
		return nil, nil
	}
	pending := make([]questStartItemGrant, 0, len(grants))
	for _, grant := range grants {
		if grant.amount <= 0 {
			continue
		}
		if _, isReq := h.questRequiredItemAmount(questID, grant.templateID); isReq {
			held, err := h.itemService.CountCarriedItemsByTemplate(ctx, characterID, grant.templateID, domainitem.TableItemTemplate, -1)
			if err != nil {
				return nil, err
			}
			if held >= grant.amount {
				continue
			}
			pending = append(pending, questStartItemGrant{templateID: grant.templateID, amount: grant.amount - held})
			continue
		}
		if consumers := h.keyItemConsumers(grant.templateID); len(consumers) > 0 {
			missing, err := h.missingKeyItems(ctx, characterID, grant, consumers)
			if err != nil {
				return nil, err
			}
			if missing > 0 {
				pending = append(pending, questStartItemGrant{templateID: grant.templateID, amount: missing})
			}
			continue
		}
		pending = append(pending, grant)
	}
	return pending, nil
}

func (h *Handler) validateQuestStartGrantBagRoom(ctx context.Context, characterID int64, questID int) (string, bool) {
	if h.itemService == nil {
		return "", true
	}
	pending, err := h.pendingQuestStartGrants(ctx, characterID, questID)
	if err != nil || len(pending) == 0 {
		return "", true
	}
	bagGrants := make([]appitem.BagGrant, 0, len(pending))
	for _, grant := range pending {
		bagGrants = append(bagGrants, appitem.BagGrant{
			TemplateID: grant.templateID,
			ItemType:   domainitem.ItemTypeQuest,
			Count:      grant.amount,
			IsBound:    false,
		})
	}
	if err := h.itemService.EnsureSlotRoom(ctx, characterID, domainitem.SlotTypeQuestBag, bagGrants...); errors.Is(err, pkgerrors.ErrInventoryFull) {
		return msgQuestBagFullAccept, false
	}
	return "", true
}

func (h *Handler) grantQuestStartItems(ctx *rtmp.RPCContext, characterID int64, questID int) {
	if h.itemService == nil || ctx == nil {
		return
	}
	if len(h.resolveQuestStartGrants(questID)) == 0 {
		return
	}
	unlock := h.itemService.LockCharacter(characterID)
	pending, err := h.pendingQuestStartGrants(ctx.Context, characterID, questID)
	if err != nil {
		unlock()
		h.logger.Warn("Failed to resolve pending quest start items", zap.Int64("character_id", characterID), zap.Int("quest_id", questID), zap.Error(err))
		return
	}
	failed := false
	for _, grant := range pending {
		addedItem, addErr := h.itemService.AddItemToSlot(ctx.Context, characterID, grant.templateID, domainitem.ItemTypeQuest, grant.amount, false, domainitem.SlotTypeQuestBag)
		if addErr != nil {
			h.logger.Warn("Failed to add quest start item", zap.Int64("character_id", characterID), zap.Int("quest_id", questID), zap.Int("item_id", grant.templateID), zap.Error(addErr))
			failed = true
			continue
		}
		h.sendQuestStartItemCallbacks(ctx, grant, addedItem)
	}
	unlock()
	if failed && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msgQuestBagFullRetry)
	}
}

func (h *Handler) BackfillQuestStartItemsForNPC(ctx *rtmp.RPCContext, characterID int64, npcID int) {
	if ctx == nil || characterID <= 0 || npcID <= 0 || h.questService == nil || h.itemService == nil || h.gameDataManager == nil {
		return
	}
	eligible := h.eligibleBackfillQuestsForNPC(npcID)
	if len(eligible) == 0 {
		return
	}
	active, err := h.questService.FindActiveQuestsRaw(ctx.Context, characterID)
	if err != nil || !hasMatchingUnfinishedQuest(active, eligible) {
		return
	}

	unlock := h.itemService.LockCharacter(characterID)
	active, err = h.questService.FindActiveQuestsRaw(ctx.Context, characterID)
	if err != nil {
		unlock()
		return
	}
	failed := false
	grantedAny := false
	var followUpNPCs []int
	for _, qp := range active {
		if qp == nil || qp.Status != domainquest.QuestStatusActive || qp.IsComplete() || !eligible[qp.QuestID] {
			continue
		}
		for _, grant := range h.resolveQuestStartGrants(qp.QuestID) {
			missing, countErr := h.missingBackfillAmount(ctx.Context, characterID, qp.QuestID, grant)
			if countErr != nil || missing <= 0 {
				continue
			}
			addedItem, addErr := h.itemService.AddItemToSlot(ctx.Context, characterID, grant.templateID, domainitem.ItemTypeQuest, missing, false, domainitem.SlotTypeQuestBag)
			if addErr != nil {
				h.logger.Warn("Failed to backfill quest start item", zap.Int64("character_id", characterID), zap.Int("quest_id", qp.QuestID), zap.Int("item_id", grant.templateID), zap.Error(addErr))
				failed = true
				continue
			}
			h.sendQuestStartItemCallbacks(ctx, questStartItemGrant{templateID: grant.templateID, amount: missing}, addedItem)
			grantedAny = true
			followUpNPCs = append(followUpNPCs, h.keyItemConsumerNPCs(qp.QuestID)...)
		}
	}
	unlock()
	if failed && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msgQuestBagFullRetry)
	}
	if grantedAny && h.questNotify != nil {
		h.questNotify.PushCollectQuestNpcStates(ctx, characterID)
		if len(followUpNPCs) > 0 {
			h.questNotify.PushNpcQuestStates(ctx, characterID, followUpNPCs)
		}
	}
}

func (h *Handler) missingBackfillAmount(ctx context.Context, characterID int64, questID int, grant questStartItemGrant) (int, error) {
	reqQty, isReq := h.questRequiredItemAmount(questID, grant.templateID)
	if !isReq {
		consumers := h.keyItemConsumers(grant.templateID)
		if len(consumers) == 0 {
			return 0, nil
		}
		return h.missingKeyItems(ctx, characterID, grant, consumers)
	}
	held, err := h.itemService.CountCarriedItemsByTemplate(ctx, characterID, grant.templateID, domainitem.TableItemTemplate, -1)
	if err != nil {
		return 0, err
	}
	return max(min(grant.amount, reqQty)-held, 0), nil
}

func (h *Handler) eligibleBackfillQuestsForNPC(npcID int) map[int]bool {
	var eligible map[int]bool
	for _, tpl := range h.gameDataManager.GetAllQuests() {
		if tpl == nil || int(tpl.StartNPC) != npcID {
			continue
		}
		qid := int(tpl.ID)
		grants := h.resolveQuestStartGrants(qid)
		if len(grants) == 0 {
			continue
		}
		for _, grant := range grants {
			if _, isReq := h.questRequiredItemAmount(qid, grant.templateID); isReq || len(h.keyItemConsumers(grant.templateID)) > 0 {
				if eligible == nil {
					eligible = make(map[int]bool)
				}
				eligible[qid] = true
				break
			}
		}
	}
	return eligible
}

func hasMatchingUnfinishedQuest(active []*domainquest.QuestProgress, eligible map[int]bool) bool {
	for _, qp := range active {
		if qp != nil && qp.Status == domainquest.QuestStatusActive && !qp.IsComplete() && eligible[qp.QuestID] {
			return true
		}
	}
	return false
}

func (h *Handler) sendQuestStartItemCallbacks(ctx *rtmp.RPCContext, grant questStartItemGrant, addedItem *domainitem.Item) {
	if addedItem == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	itemName := "Item " + strconv.Itoa(grant.templateID)
	itemKind := 0
	if h.gameDataManager != nil {
		if itemTpl := h.gameDataManager.GetItem(grant.templateID); itemTpl != nil {
			itemName = itemTpl.Name
			itemKind = int(itemTpl.Kind)
		}
	}
	itemDTO := domainitem.BuildAddItemNotice(grant.templateID, grant.amount, grant.amount, addedItem.ColorCode, domainitem.TableItemInstance, itemName, itemKind)
	ctx.Connection.SendCallback("onAddItem", itemDTO)
	ctx.Connection.SendCallback("onAddCharactorSlot", addedItem.ToDTO())
}
