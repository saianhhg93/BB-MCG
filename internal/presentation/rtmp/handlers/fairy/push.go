// Pushes that follow a fairy call: the changed numbers of the fairy, the used item stacks, the money spent and, when the
// guarding fairy changed, the owner's stats. The clients keep none of these up to date from the answer alone.
// onUpdateFairy carries its value as a string because the Flash callback is typed that way.
package fairy

import (
	"context"
	"strconv"

	appfairy "mcgame-server/internal/application/fairy"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainfairy "mcgame-server/internal/domain/fairy"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

type characterLoader interface {
	GetByID(ctx context.Context, characterID int64) (*domainchar.Character, error)
}

func (h *Handler) SetItemService(svc rtmputils.StatRefreshService) {
	h.itemService = svc
}

func (h *Handler) SetCharacterService(loader characterLoader) {
	h.chars = loader
}

func (h *Handler) pushFairyValue(ctx *rtmp.RPCContext, fairyID int64, key string, value int64) {
	h.push(ctx, "onUpdateFairy", fairyID, key, strconv.FormatInt(value, 10))
}

func (h *Handler) pushItems(ctx *rtmp.RPCContext, items []*domainitem.Item) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	changes := make([]appitem.InventoryChange, 0, len(items))
	for _, item := range items {
		if item != nil {
			changes = append(changes, appitem.InventoryChange{Item: item, Deleted: item.StackCount <= 0})
		}
	}
	rtmputils.SendInventoryChanges(ctx.Connection, changes)
}

func (h *Handler) pushSpent(ctx *rtmp.RPCContext, charID int64, key string, spent, left int64) {
	if spent > 0 {
		h.push(ctx, "onMinusMoney", float64(charID), key, float64(spent), float64(left))
	}
}

func (h *Handler) pushOwnerStats(ctx *rtmp.RPCContext, charID int64) {
	if ctx == nil || ctx.Connection == nil || h.chars == nil || h.itemService == nil {
		return
	}
	char, err := h.chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
	rtmputils.SendInitViewProp(ctx, h.itemService, char)
}

func (h *Handler) pushStatsIfGuarding(ctx *rtmp.RPCContext, charID int64, f *appfairy.Fairy) {
	if f != nil && f.State == domainfairy.StateGuard {
		h.pushOwnerStats(ctx, charID)
	}
}
