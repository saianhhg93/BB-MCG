package combat

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type skillCallbackSender interface {
	SendCallback(method string, args ...interface{}) error
}

type battleProgressCallbackSender interface {
	rtmputils.ExpCallbackSender
	skillCallbackSender
}

func sendBattleCharacterProgressWithRefresh(ctx context.Context, sender battleProgressCallbackSender, service rtmputils.StatRefreshService, char *domainchar.Character, expGained int64, leveledUp bool, skills []map[string]interface{}) {
	if sender == nil || char == nil {
		return
	}
	rtmputils.SendExpAndLevelUpWithRefresh(ctx, sender, service, char, expGained, leveledUp)
	if leveledUp {
		sendSkillCallbackUpdates(sender, skills)
	}
}

func sendBattleCharacterProgressCallbacks(sender battleProgressCallbackSender, char *domainchar.Character, expGained int64, leveledUp bool, bonuses *domainchar.EquipmentStatBonuses, skills []map[string]interface{}) {
	if sender == nil || char == nil {
		return
	}

	if bonuses != nil {
		rtmputils.SendExpAndLevelUpCallbacksWithEquipment(sender, char, expGained, leveledUp, bonuses)
	} else {
		rtmputils.SendExpAndLevelUpCallbacks(sender, char, expGained, leveledUp)
	}

	if leveledUp {
		sendSkillCallbackUpdates(sender, skills)
	}
}

func sendSkillCallbackUpdates(sender skillCallbackSender, skills []map[string]interface{}) {
	if sender == nil {
		return
	}
	if skills == nil {
		skills = []map[string]interface{}{}
	}
	_ = sender.SendCallback("onSkillUpdate", skills)
	_ = sender.SendCallback("onMWeaponSkillUpdate", skills, true)
}

func (h *Handler) sendSkillStateUpdate(ctx *rtmp.RPCContext, characterID int64) {
	if h == nil || h.skillService == nil || ctx == nil || ctx.Connection == nil {
		return
	}

	skills, err := h.skillService.GetSkillsForCallback(ctx.Context, characterID)
	if err != nil {
		if h.logger != nil {
			h.logger.Warn("Failed to build skill callback payload",
				zap.Uint32("conn_id", ctx.ConnID),
				zap.Int64("character_id", characterID),
				zap.Error(err))
		}
		skills = []map[string]interface{}{}
	}

	sendSkillCallbackUpdates(ctx.Connection, skills)
}

func (h *Handler) pushSkillCharacterRefresh(ctx *rtmp.RPCContext, characterID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.charService == nil {
		return
	}
	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil || char == nil {
		return
	}
	prevExpSkill := ctx.Connection.GetExpSkill()
	ctx.Connection.SetExpSkill(char.Experience)
	upp := map[string]interface{}{
		"money":         char.Money,
		"moneyBind":     char.MoneyBind,
		"gold":          char.Gold,
		"goldBind":      char.GoldBind,
		"guildContrib":  char.GuildContrib,
		"donateContrib": char.DonateContrib,
	}
	if char.MaxVigor > 0 {
		upp["maxVigor"] = char.MaxVigor
	}
	if prevExpSkill != char.Experience {
		upp["expSkill"] = char.Experience
	}
	_ = ctx.Connection.SendCallback("onUPP", upp)
	if h.itemService != nil {
		rtmputils.RefreshAndPushCharacterStats(ctx, h.itemService, char)
	}
}
