// Open-sourced by BaoLT

// getDecoSuitProp handler — returns decoration suit set-bonus properties.
// Args: [suitId:int, linkSuitId:int, linkId:int]
// Reply: {actName, suitIdObj, suitProp, actArr, actFlag, linkProp, actLinkSuitFlag, actLinkSuitName}
// actArr lists the activated appearances of the suit: both clients light those lines, and their stats count.
// actFlag and actLinkSuitFlag stay false: no table defines a suit or link bonus, so none is granted.
package dress

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) GetDecoSuitProp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 3 {
		return nil, nil
	}
	suitID, ok := toInt64(args[0])
	if !ok || suitID <= 0 {
		return nil, nil
	}
	linkSuitID, _ := toInt64(args[1])
	linkID, _ := toInt64(args[2])

	result := h.service.GetDecoSuitProp(int(suitID), int(linkSuitID), int(linkID))
	if result == nil {
		return nil, nil
	}

	if charID, ok := h.characterID(ctx); ok && h.decoHoleService != nil {
		if state, err := h.decoHoleService.GetDecoHoleState(ctx.Context, charID); err == nil {
			result.ActArr = state.ActivatedShows(result.SuitIdObj)
		}
	}

	reply := map[string]interface{}{
		"actName":         result.ActName,
		"suitIdObj":       result.SuitIdObj,
		"suitProp":        result.SuitProp,
		"actArr":          result.ActArr,
		"actFlag":         result.ActFlag,
		"linkProp":        result.LinkProp,
		"actLinkSuitFlag": result.ActLinkSuitFlag,
		"actLinkSuitName": result.ActLinkSuitName,
	}
	if result.LinkFlag {
		reply["linkFlag"] = result.LinkFlag
	}
	return reply, nil
}
