// Auction synthetic instance resolver for gdc, getDataPackageClient, and getItemInst_f.
package gamedata

import (
	"context"
	"encoding/json"

	domainauction "mcgame-server/internal/domain/auction"
	domainitem "mcgame-server/internal/domain/item"
	gamedatastore "mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
)

type auctionItemViewer interface {
	GetActiveAuctionItem(ctx context.Context, auctionID int64) (*domainitem.Item, error)
}

func (h *Handler) SetAuctionItemViewer(viewer auctionItemViewer) {
	h.auctions = viewer
}

func (h *Handler) resolveAuctionInstanceRecord(ctx *rtmp.RPCContext, rpcCtx context.Context, repo gamedatastore.Repository, tableType int, recordID int) (map[string]interface{}, bool) {
	if !isInstanceTable(tableType) {
		return nil, false
	}
	auctionID, ok := domainauction.DecodeSyntheticItemID(int64(recordID))
	if !ok {
		return nil, false
	}
	if h.auctions == nil || h.itemService == nil {
		return nil, true
	}
	callCtx := rpcCtx
	if ctx != nil && ctx.Context != nil {
		callCtx = ctx.Context
	}
	it, err := h.auctions.GetActiveAuctionItem(callCtx, auctionID)
	if err != nil || it == nil {
		return nil, true
	}
	if tableType == 18 && it.ItemType != domainitem.ItemTypeEquipment {
		return nil, true
	}
	if tableType == 28 && it.ItemType == domainitem.ItemTypeEquipment {
		return nil, true
	}
	dto := h.itemService.BuildClientItemDTO(it)
	payload, err := json.Marshal(dto)
	if err != nil {
		return nil, true
	}
	recordData, err := normalizeJSONRecord(payload)
	if err != nil {
		return nil, true
	}
	enrichInstanceRecordData(rpcCtx, repo, tableType, recordData, false)
	stripAuctionForbiddenFields(recordData)
	recordData["id"] = recordID
	recordData["itemId"] = recordID
	return recordData, true
}

func stripAuctionForbiddenFields(recordData map[string]interface{}) {
	for k := range recordData {
		if domainitem.IsInternalTransferMetaKey(k) {
			delete(recordData, k)
		}
	}
	delete(recordData, "wants")
	delete(recordData, "sellerId")
	delete(recordData, "bidderId")
	delete(recordData, "wn")
	delete(recordData, "pn")
}
