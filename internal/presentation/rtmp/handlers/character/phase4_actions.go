// Phase 4 character actions: changeNameFree, changeColor, npcScriptSend, verifyAuthentication, submitAddict, onlineReport.
package character

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
)

const (
	dyeCharItemTID   = 2560
	dyePetItemTID    = 2561
	dyeItemQty       = 3
	dyeSilverCost    = int64(100000)
	renameMergeToken = "☆"
)

func (h *Handler) SetPetService(p *apppet.Service)               { h.petService = p }
func (h *Handler) SetCharacterRepository(r domainchar.Repository) { h.charRepo = r }
func (h *Handler) SetRTMPServer(s *rtmp.Server)                  { h.rtmpServer = s }
func (h *Handler) SetSceneManager(m *rtmp.SceneManager)          { h.sceneManager = m }
func (h *Handler) SetStatFeatureRepo(r domainfeature.Repository) { h.featureRepo = r }
func (h *Handler) SetPhase4ReportFunc(fn func(charID int64, kind string, payload json.RawMessage)) {
	h.reportFn = fn
}

func validateCharText(s string, maxLen int) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || len([]rune(trimmed)) > maxLen {
		return false
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func parseCharInt64(raw interface{}) (int64, bool) {
	switch v := raw.(type) {
	case int:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		return n, err == nil
	default:
		return 0, false
	}
}

func parseCharBool(raw interface{}) bool {
	switch v := raw.(type) {
	case bool:
		return v
	case int:
		return v != 0
	case float64:
		return v != 0
	case string:
		return v == "true" || v == "1"
	default:
		return false
	}
}

func deductCharSilverAuto(c *domainchar.Character, cost int64) bool {
	if c == nil || c.MoneyBind+c.Money < cost {
		return false
	}
	bindUse := cost
	if bindUse > c.MoneyBind {
		bindUse = c.MoneyBind
	}
	if bindUse > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, bindUse); err != nil {
			return false
		}
	}
	rem := cost - bindUse
	if rem > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoney, rem); err != nil {
			return false
		}
	}
	return true
}

func (h *Handler) consumeBagTIDQty(ctx *rtmp.RPCContext, charID int64, tid, qty int) bool {
	if h.itemService == nil {
		return false
	}
	items, err := h.itemService.GetAllItems(ctx.Context, charID)
	if err != nil {
		return false
	}
	total := 0
	for _, it := range items {
		if it != nil && it.SlotType == domainitem.SlotTypeBag && it.TemplateID == tid && it.StackCount > 0 {
			total += it.StackCount
		}
	}
	if total < qty {
		return false
	}
	left := qty
	for _, it := range items {
		if left <= 0 {
			break
		}
		if it != nil && it.SlotType == domainitem.SlotTypeBag && it.TemplateID == tid && it.StackCount > 0 {
			take := left
			if it.StackCount < take {
				take = it.StackCount
			}
			if _, _, err := h.itemService.ConsumeItemStackByID(ctx.Context, charID, it.ID, take); err != nil {
				return false
			}
			left -= take
		}
	}
	return true
}

func (h *Handler) ChangeNameFree(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || ctx.Connection.GetCharacterID() <= 0 || len(args) < 1 || h.charService == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	newName, ok := args[0].(string)
	if !ok || !validateCharText(newName, 30) || strings.Contains(newName, renameMergeToken) {
		return nil, nil
	}
	newName = strings.TrimSpace(newName)
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil || !strings.Contains(char.Name, renameMergeToken) {
		return nil, nil
	}
	if h.charRepo != nil {
		if existing, _ := h.charRepo.FindByName(ctx.Context, newName); existing != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Tên nhân vật đã được sử dụng.")
			return nil, nil
		}
	}
	char.Name = newName
	if err := h.charService.Update(ctx.Context, char); err != nil {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onChangeName", char.ID, newName)
	if h.sceneManager != nil {
		if roomID, _ := ctx.Connection.GetSceneInfo(); roomID > 0 {
			h.sceneManager.BroadcastToScene(ctx.Connection.GetChannelID(), roomID, ctx.ConnID, "onChangeName", char.ID, newName)
		}
	}
	return nil, nil
}

func (h *Handler) ChangeColor(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || ctx.Connection.GetCharacterID() <= 0 || len(args) < 1 || h.charService == nil {
		return nil, nil
	}
	req, ok := args[0].(map[string]interface{})
	if !ok || req == nil {
		return nil, nil
	}
	colorVal, okCol := parseCharInt64(req["colorCode"])
	if !okCol || colorVal < -100 || colorVal > 150 {
		return nil, nil
	}
	isPet := parseCharBool(req["isPet"])
	petID, _ := parseCharInt64(req["id"])
	charID := ctx.Connection.GetCharacterID()

	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil || !deductCharSilverAuto(char, dyeSilverCost) {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cần 100.000 bạc và 3 thuốc nhuộm.")
		return nil, nil
	}

	if isPet {
		if h.petService == nil || petID <= 0 {
			return nil, nil
		}
		p, pErr := h.petService.GetPetDetail(ctx.Context, charID, petID)
		if pErr != nil || p == nil || p.CharacterID != charID || p.BindState() != 1 {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Thú cưng phải được khóa trước khi nhuộm màu.")
			return nil, nil
		}
		if !h.consumeBagTIDQty(ctx, charID, dyePetItemTID, dyeItemQty) {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cần 3 Thuốc Nhuộm Thú Cưng.")
			return nil, nil
		}
		if err := h.charService.Update(ctx.Context, char); err != nil {
			return nil, nil
		}
		if p.Property == nil {
			p.Property = make(map[string]interface{})
		}
		p.Property["color"] = int(colorVal)
		_ = h.petService.Save(ctx.Context, p)
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind, "money": char.Money})
		_ = ctx.Connection.SendCallback("onChangePetColor", map[string]interface{}{"pid": p.ID, "color": int(colorVal)})
		if domainpet.PetState(p.ClientState()) == domainpet.PetStateFollowing {
			followPayload := map[string]interface{}{"cid": charID, "color": int(colorVal)}
			_ = ctx.Connection.SendCallback("onChangeFollowPetColor", followPayload)
			if h.sceneManager != nil {
				if roomID, _ := ctx.Connection.GetSceneInfo(); roomID > 0 {
					h.sceneManager.BroadcastToScene(ctx.Connection.GetChannelID(), roomID, ctx.ConnID, "onChangeFollowPetColor", followPayload)
				}
			}
		}
		return nil, nil
	}

	if !h.consumeBagTIDQty(ctx, charID, dyeCharItemTID, dyeItemQty) {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cần 3 Thuốc Nhuộm Nhân Vật.")
		return nil, nil
	}
	if err := h.charService.Update(ctx.Context, char); err != nil {
		return nil, nil
	}
	if h.featureRepo != nil {
		_ = h.featureRepo.UpsertCharacterFeatureState(ctx.Context, &domainfeature.CharacterFeatureState{
			CharacterID: charID,
			FeatureKey:  domainfeature.FeatureCharColor,
			State:       map[string]interface{}{"color": int(colorVal)},
		})
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind, "money": char.Money})
	charPayload := map[string]interface{}{"id": charID, "color": int(colorVal)}
	_ = ctx.Connection.SendCallback("onChangeCharColor", charPayload)
	if h.sceneManager != nil {
		if roomID, _ := ctx.Connection.GetSceneInfo(); roomID > 0 {
			h.sceneManager.BroadcastToScene(ctx.Connection.GetChannelID(), roomID, ctx.ConnID, "onChangeCharColor", charPayload)
		}
	}
	return nil, nil
}

func (h *Handler) NpcScriptSend(_ *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return true, nil
}

func (h *Handler) VerifyAuthentication(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx != nil && len(args) >= 2 && h.reportFn != nil {
		code, _ := args[0].(string)
		if len(code) <= 8 {
			raw, _ := json.Marshal(map[string]interface{}{"code": code})
			h.reportFn(ctx.Connection.GetCharacterID(), "captcha", raw)
		}
	}
	return nil, nil
}

func (h *Handler) SubmitAddict(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx != nil && ctx.Connection != nil && ctx.Connection.GetCharacterID() > 0 && h.reportFn != nil {
		var payload interface{}
		if len(args) >= 1 {
			payload = args[0]
		}
		raw, _ := json.Marshal(payload)
		h.reportFn(ctx.Connection.GetCharacterID(), "addict", raw)
	}
	return []interface{}{}, nil
}

func (h *Handler) OnlineReport(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || ctx.Connection.GetCharacterID() <= 0 || h.charService == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if char, err := h.charService.GetByID(ctx.Context, charID); err == nil && char != nil {
		char.LastActive = time.Now()
		char.TotalOnline += 600
		_ = h.charService.Update(ctx.Context, char)
	}
	return nil, nil
}
