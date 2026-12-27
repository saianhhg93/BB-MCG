// Open-sourced by BaoLT

package magicweapon

import (
	"math"
	"strconv"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appmw "mcgame-server/internal/application/magicweapon"
	appskill "mcgame-server/internal/application/skill"
	domainauth "mcgame-server/internal/domain/auth"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type Handler struct {
	mwService    *appmw.Service
	itemService  *appitem.Service
	charService  *appchar.Service
	skillService *appskill.Service
	accountRepo  domainauth.AccountRepository
	gameData     *gamedata.Manager
	logger       *zap.Logger
}

func NewHandler(mwService *appmw.Service, itemService *appitem.Service, charService *appchar.Service, gameData *gamedata.Manager, logger *zap.Logger) *Handler {
	return &Handler{
		mwService:   mwService,
		itemService: itemService,
		charService: charService,
		gameData:    gameData,
		logger:      logger,
	}
}

func (h *Handler) SetSkillService(s *appskill.Service) {
	h.skillService = s
}

func (h *Handler) SetAccountRepository(repo domainauth.AccountRepository) {
	h.accountRepo = repo
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("mWeaponUpgrade", h.MWeaponUpgrade)
	dispatcher.Register("getSpiritRequire", h.GetSpiritRequire)
	dispatcher.Register("magicWeaponRepair", h.MagicWeaponRepair)
	dispatcher.Register("magicWeaponAllRepair", h.MagicWeaponAllRepair)
	dispatcher.Register("magicWeaponAutoRepair", h.MagicWeaponAutoRepair)
	dispatcher.Register("getMWSkills", h.GetMWSkills)
	dispatcher.Register("magicWeaponResetSkill", h.MagicWeaponResetSkill)
	dispatcher.Register("magicWeaponStage", h.MagicWeaponStage)
	dispatcher.Register("magicWeaponResetProp", h.MagicWeaponResetProp)
	dispatcher.Register("applyMWResetProp", h.ApplyMWResetProp)
	dispatcher.Register("queryMWResetPropMax", h.QueryMWResetPropMax)
	dispatcher.Register("magicWeaponResolve", h.MagicWeaponResolve)
	dispatcher.Register("MWTrans", h.MWTrans)
	dispatcher.Register("showMWInfo", h.ShowMWInfo)
	dispatcher.Register("succinctMW", h.SucinctMW)
	dispatcher.Register("onSureSuccinctMW", h.OnSureSuccinctMW)
	dispatcher.Register("succinctMWByVip", h.SucinctMWByVip)
	dispatcher.Register("activateMWPro", h.ActivateMWPro)
}

func parseFlexibleInt64(arg interface{}) (int64, bool) {
	if arg == nil {
		return 0, false
	}
	switch v := arg.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false
		}
		return int64(v), true
	case float32:
		return int64(v), true
	case int:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

func (h *Handler) characterID(ctx *rtmp.RPCContext) (int64, bool) {
	id, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func (h *Handler) itemDTO(it *domainitem.Item) map[string]interface{} {
	if it == nil {
		return map[string]interface{}{}
	}
	if h.itemService != nil {
		return h.itemService.BuildClientItemDTO(it)
	}
	return it.ToDTO()
}

func (h *Handler) refreshStats(ctx *rtmp.RPCContext, char *character.Character) {
	if char == nil || h.itemService == nil {
		return
	}
	utils.SendStatRefreshUPP(ctx, h.itemService, char)
}

func (h *Handler) refuse(ctx *rtmp.RPCContext, method string, out *appmw.Outcome, err error) {
	if out != nil {
		h.push(ctx, out)
	}
	text := appitem.RefusalText(err, "")
	if text == "" {
		h.logger.Warn("Divine artifact step cancelled", zap.String("method", method), zap.String("char_id", ctx.CharacterID), zap.Error(err))
		text = "Thao tác thất bại, vật phẩm đã được hoàn lại!"
	}
	h.notify(ctx, text)
}

func (h *Handler) notify(ctx *rtmp.RPCContext, text string) {
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", text)
	}
}

func (h *Handler) push(ctx *rtmp.RPCContext, out *appmw.Outcome) {
	if ctx.Connection == nil || out == nil {
		return
	}
	charID, _ := h.characterID(ctx)
	if out.Ledger != nil {
		if changes := utils.SendLedger(ctx.Connection, out.Ledger, h.itemDTO); changes.TempBag {
			char, _ := h.charService.GetByID(ctx.Context, charID)
			utils.SendTempBag(ctx, h.itemService, char)
		}
	}
	if len(out.Wallet) > 0 {
		_ = ctx.Connection.SendCallback("onUPP", out.Wallet)
	}
	if out.Gear != nil {
		_ = ctx.Connection.SendCallback("onAddCharactorSlot", h.itemDTO(out.Gear))
	}
	if out.SkillsChanged {
		h.pushMWSkillUpdate(ctx, charID)
	}
	_, hasSpirit := out.Wallet["spirituality"]
	if out.Worn || hasSpirit {
		if char, err := h.charService.GetByID(ctx.Context, charID); err == nil && char != nil {
			if out.Worn {
				h.refreshStats(ctx, char)
			}
			if hasSpirit {
				utils.SendInitViewProp(ctx, h.itemService, char)
			}
		}
	}
}

func (h *Handler) idArgs(ctx *rtmp.RPCContext, args []interface{}, count int) (int64, []int64, bool) {
	charID, ok := h.characterID(ctx)
	if !ok || len(args) < count {
		return 0, nil, false
	}
	ids := make([]int64, count)
	for i := range ids {
		if ids[i], ok = parseFlexibleInt64(args[i]); !ok {
			return 0, nil, false
		}
	}
	return charID, ids, true
}

func (h *Handler) passwordOK(ctx *rtmp.RPCContext, arg interface{}) bool {
	hash, _ := arg.(string)
	if hash == "" {
		return false
	}
	if h.accountRepo == nil || ctx.AccountID == "" {
		return true
	}
	if err := utils.VerifySecondaryPassword(ctx.Context, h.accountRepo, ctx.AccountID, hash); err != nil {
		utils.NotifySecondaryPasswordFailure(ctx.Connection)
		return false
	}
	utils.CacheSecondaryPassword(ctx.Connection, hash)
	return true
}

func (h *Handler) pushMWSkillUpdate(ctx *rtmp.RPCContext, charID int64) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	skills := []map[string]interface{}{}
	if h.skillService != nil {
		built, err := h.skillService.GetSkillsForCallback(ctx.Context, charID)
		if err == nil {
			skills = built
		}
	}
	ctx.Connection.SendCallback("onMWeaponSkillUpdate", skills, true)
}
