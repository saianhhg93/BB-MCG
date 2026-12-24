// Refreshes the whole temporary bag; its rows have no per-slot callback in either client.
package utils

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
)

type TempBagSource interface {
	GetAllItems(ctx context.Context, charID int64) ([]*domainitem.Item, error)
	BuildTBagPayload(char *domainchar.Character, items []*domainitem.Item) map[string]interface{}
	BuildClientItemDTO(it *domainitem.Item) map[string]interface{}
}

func SendTempBag(ctx *rtmp.RPCContext, source TempBagSource, char *domainchar.Character) {
	if ctx == nil || ctx.Connection == nil || source == nil || char == nil {
		return
	}
	items, err := source.GetAllItems(ctx.Context, char.ID)
	if err != nil {
		return
	}
	_ = ctx.Connection.SendCallback("updateTempBags", source.BuildTBagPayload(char, items))
}
