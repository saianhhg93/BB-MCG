// Synchronizes dress and weapon visuals for both Flash and H5 clients in the exact callback order they require.
package item

import (
	"time"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) pushDressState(ctx *rtmp.RPCContext, char *character.Character, offResCode int64) {
	if h == nil || h.itemService == nil || ctx == nil || ctx.Connection == nil || char == nil {
		return
	}

	if _, transformed := char.ActivePMTransformResCode(time.Now()); transformed {
		if resCode := h.itemService.ResolveCharacterResCode(ctx.Context, char); resCode > 0 {
			h.sendAppearanceCallbackToSelfAndScene(ctx, "onSetRes", map[string]interface{}{
				"id":  char.ID,
				"res": resCode,
			})
		}
		return
	}

	dressStar := 0
	weaponStar := 0
	if equipment, err := h.itemService.GetActiveEquipment(ctx.Context, char.ID); err == nil {
		for _, it := range equipment {
			if it == nil {
				continue
			}
			tpl := h.itemService.GetEquipmentTemplate(it.TemplateID)
			if tpl == nil {
				continue
			}
			switch int(tpl.Position) {
			case handlerEquipmentPositionDress:
				dressStar = it.StarLevel
			case handlerEquipmentPositionWeapon:
				weaponStar = it.StarLevel
			}
		}
	}

	rawAppearance := h.itemService.BuildCharacterAppearance(ctx.Context, char.ID, char.Gender)
	visibleAppearance := h.itemService.ApplyDressStateToAppearance(rawAppearance, char.Gender, char.DressInfo, false)
	dressHidden := appitem.DressHiddenFromCharacter(char)
	appearance := h.itemService.ApplyDressStateToAppearance(rawAppearance, char.Gender, char.DressInfo, dressHidden)

	if appearance.DressEquipped && !dressHidden && appearance.DressResCode > 0 {
		h.sendAppearanceCallbackToSelfAndScene(ctx, "onEquipOn", map[string]interface{}{
			"cid":       char.ID,
			"resCode":   appearance.DressResCode,
			"ee":        char.Ee,
			"ef":        char.Ef,
			"star":      dressStar,
			"dressFlag": true,
		})
		h.sendAppearanceCallbackToSelfAndScene(ctx, "onSetRes", map[string]interface{}{
			"id":  char.ID,
			"res": appearance.DressResCode,
		})
		return
	}

	offRes := offResCode
	if offRes <= 0 {
		offRes = visibleAppearance.DressResCode
	}
	if offRes > 0 {
		h.sendAppearanceCallbackToSelfAndScene(ctx, "onEquipOff", map[string]interface{}{
			"cid":       char.ID,
			"resCode":   offRes,
			"colorCode": 0,
			"dressFlag": true,
		})
	}
	if baseRes := h.itemService.ResolveCharacterResCode(ctx.Context, char); baseRes > 0 {
		h.sendAppearanceCallbackToSelfAndScene(ctx, "onSetRes", map[string]interface{}{
			"id":  char.ID,
			"res": baseRes,
		})
	}
	if rawAppearance.WeaponResCode > 0 {
		h.sendAppearanceCallbackToSelfAndScene(ctx, "onEquipOn", map[string]interface{}{
			"cid":       char.ID,
			"resCode":   rawAppearance.WeaponResCode,
			"ee":        char.Ee,
			"ef":        char.Ef,
			"star":      weaponStar,
			"dressFlag": false,
		})
	}
}
