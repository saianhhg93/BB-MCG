// Item reward callbacks keep Flash client state in sync after flexible box rewards.
package item

import (
	"strconv"

	appitem "mcgame-server/internal/application/item"
	appmystre "mcgame-server/internal/application/mysterytreasure"
	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const mountDressListAdd = 1

func (h *Handler) sendStructuredRewardCallbacks(ctx *rtmp.RPCContext, result map[string]interface{}, char *domainchar.Character) {
	if h == nil || ctx == nil || ctx.Connection == nil || result == nil || char == nil {
		return
	}

	if titles, ok := result["granted_titles"].([]appitem.GrantedTitleResult); ok {
		for _, title := range titles {
			if !title.Added {
				continue
			}
			rtmputils.SendTitleGrantedCallback(ctx.Connection, title.TitleID, title.Titles, title.SpecialTitles, title.IsSpecial)
		}
	}

	if buffs, ok := result["granted_buffs"].([]*domainbuff.Buff); ok && h.buffService != nil {
		for _, buff := range buffs {
			rtmputils.SendLongBuff(ctx.Connection, h.buffService, buff)
		}
	}

	if grants, ok := result["granted_currencies"].([]appitem.GrantedCurrencyResult); ok {
		for _, grant := range grants {
			if grant.ClientKey == "" || grant.Delta <= 0 {
				continue
			}
			_ = ctx.Connection.SendCallback(
				"onAddMoney",
				float64(char.ID),
				grant.ClientKey,
				float64(grant.Delta),
				grant.Total,
			)
			switch grant.ClientKey {
			case "expBattle":
				_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"expBattle": char.ExpBattle})
			case "spirituality":
				_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"spirituality": char.Spirituality})
			case "couragePoint":
				_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"couragePoint": char.CouragePoint})
			case "pvePoint":
				_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"pvePoint": char.PvePoint})
			case "stoneSealPoint":
				_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"stoneSealPoint": char.StoneSealPoint})
			}
		}
	}

	if skillIDs, ok := result["granted_skill_ids"].([]int); ok && len(skillIDs) > 0 && h.skillService != nil {
		skills, err := h.skillService.GetSkillsForCallback(ctx.Context, char.ID)
		if err != nil {
			if h.logger != nil {
				h.logger.Warn("Failed to refresh skill callbacks after item reward",
					zap.Uint32("conn_id", ctx.ConnID),
					zap.Int64("character_id", char.ID),
					zap.Error(err))
			}
		} else {
			_ = ctx.Connection.SendCallback("onSkillUpdate", skills)
			_ = ctx.Connection.SendCallback("onMWeaponSkillUpdate", skills, true)
		}
		for _, skillID := range skillIDs {
			_ = ctx.Connection.SendCallback("onUpdateLearnedSkill", strconv.Itoa(skillID))
		}
	}

	if medals, ok := result["granted_medals"].([]appitem.GrantedMedalResult); ok {
		for _, medal := range medals {
			_ = ctx.Connection.SendCallback("updateMedalInBag", map[string]interface{}{
				"i": medal.Slot,
				"t": medal.TemplateID,
				"n": medal.Count,
			})
		}
	}

	if fairies, ok := result["granted_fairies"].([]map[string]interface{}); ok {
		for _, fairyDTO := range fairies {
			_ = ctx.Connection.SendCallback("onAddFairy", fairyDTO)
		}
	}

	if mounts, ok := result["granted_mounts"].([]appitem.GrantedMountResult); ok {
		for _, mount := range mounts {
			_ = ctx.Connection.SendCallback("onUpdateDressList", mountDressListAdd, mount.DressID, float64(mount.ExpiryMs))
		}
	}

	if runes, ok := result["granted_runes"].(*appitem.GrantedRunesResult); ok && runes != nil {
		_ = ctx.Connection.SendCallback("onRuneBagUpdate", runes.Bag)
		for _, runeID := range runes.RuneIDs {
			_ = ctx.Connection.SendCallback("onAddDecoItem", map[string]interface{}{"t": 119, "id": runeID})
		}
	}

	if codex, ok := result["unlocked_mystery_codex"].(*appmystre.UnlockResult); ok && codex != nil {
		_ = ctx.Connection.SendCallback("updateMysTreBook", codex.MysBook)
	}

	refreshView, _ := result["refresh_character_view"].(bool)
	deferInit, _ := result["defer_init_view_prop"].(bool)
	if !deferInit && (refreshView || resultNeedsInitViewProp(result)) {
		rtmputils.RefreshAndPushCharacterStats(ctx, h.itemService, char)
	}
}

func resultNeedsInitViewProp(result map[string]interface{}) bool {
	if result == nil {
		return false
	}
	if result["unlocked_mystery_codex"] != nil {
		return true
	}
	if mounts, ok := result["granted_mounts"].([]appitem.GrantedMountResult); ok && len(mounts) > 0 {
		return true
	}
	if grants, ok := result["granted_currencies"].([]appitem.GrantedCurrencyResult); ok {
		for _, grant := range grants {
			if grant.ClientKey == "spirituality" && grant.Delta > 0 {
				return true
			}
		}
	}
	if refreshView, _ := result["refresh_character_view"].(bool); refreshView {
		if skillIDs, ok := result["granted_skill_ids"].([]int); ok && len(skillIDs) > 0 {
			return true
		}
	}
	return false
}
