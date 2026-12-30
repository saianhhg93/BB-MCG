// Keys and charms of Ảo Cảnh Tầm Bảo are used by the maze itself.
package item

import (
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
)

type MazeCharms interface {
	UseItem(ctx *rtmp.RPCContext, charID int64, it *domainitem.Item) (handled, used bool)
}

func (h *Handler) SetMazeCharms(charms MazeCharms) { h.mazeCharms = charms }

func (h *Handler) useMazeCharm(ctx *rtmp.RPCContext, characterID int64, it *domainitem.Item) (interface{}, bool) {
	if h.mazeCharms == nil {
		return nil, false
	}
	handled, used := h.mazeCharms.UseItem(ctx, characterID, it)
	if !handled {
		return nil, false
	}
	return map[string]interface{}{"success": used, "itemId": it.ID, "effects": []interface{}{}}, true
}
