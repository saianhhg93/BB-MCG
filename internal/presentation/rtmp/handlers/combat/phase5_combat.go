// Phase 5 combat, blood bag, and random PK RTMP handlers.
package combat

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	appbattle "mcgame-server/internal/application/battle"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/domain/guildwar"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"
)

type GiftCodeRedeemer interface {
	RedeemGiftCode(ctx context.Context, code string, charID int64) (bool, error)
	RedeemGiftCodeV2(ctx context.Context, code string, charID int64) (bool, int64, int64, int, int, error)
}

const (
	bloodBagMaxDays  = 365
	bloodBagPointCap = int64(10000000)
)

var bloodBagDayPrices = map[int]int{
	3:  30,
	7:  60,
	30: 200,
}

func (h *Handler) SetStatFeatureRepo(repo domainfeature.Repository) {
	h.featureRepo = repo
}

func (h *Handler) SetGiftCodeRepo(repo GiftCodeRedeemer) {
	h.giftCodeRepo = repo
}

func (h *Handler) BattleRoundReady(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx != nil && ctx.Connection != nil && ctx.Connection.GetBattleID() != "" && h.battleService != nil {
		h.battleService.OnRoundProcessed()
	}
	return nil, nil
}

func (h *Handler) BattleEscaped(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return nil, nil
	}
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || charID <= 0 {
		return nil, nil
	}
	battleID := ctx.Connection.GetBattleID()
	if battleID != "" && h.combatService != nil {
		if battle, bErr := h.combatService.GetBattle(battleID); bErr == nil && battle != nil {
			battle.SetPlayerFled()
			battle.RemoveWatcher(ctx.Connection)
		}
	}
	ctx.Connection.ClearBattle()
	_ = ctx.Connection.SendCallback("onSetCharState", map[string]interface{}{
		"cid":   strconv.FormatInt(charID, 10),
		"state": clientCharStateNormal,
	})
	return nil, nil
}

func (h *Handler) AutoBattleByRandom(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.combatService == nil || h.sceneManager == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 || ctx.Connection.GetBattleID() != "" {
		return nil, nil
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	if guildwar.Sealed(mapID) || treasurehunt.Sealed(mapID) {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể PK ngẫu nhiên trong đấu trường sự kiện.")
		return nil, nil
	}
	channelID := ctx.Connection.GetChannelID()
	peers := h.sceneManager.GetSceneConnections(channelID, mapID, ctx.ConnID)
	var targetConn *rtmp.Connection
	for _, p := range peers {
		if p != nil && p.GetCharacterID() > 0 && p.GetCharacterID() != charID && p.GetBattleID() == "" {
			targetConn = p
			break
		}
	}
	if targetConn == nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Hiện không có đối thủ khả dụng trong bản đồ.")
		return nil, nil
	}
	targetID := targetConn.GetCharacterID()
	battle, err := h.combatService.StartPVPBattle(ctx.Context, charID, targetID, mapID, channelID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể bắt đầu PK ngẫu nhiên.")
		return nil, nil
	}
	cList := battle.ToDTO()["cList"]
	h.dispatchRandomPVPBattle(ctx.Connection, battle, cList, charID, false)
	h.dispatchRandomPVPBattle(targetConn, battle, cList, targetID, true)
	return nil, nil
}

func (h *Handler) dispatchRandomPVPBattle(conn *rtmp.Connection, battle *combatdomain.Battle, cList interface{}, charID int64, guest bool) {
	if conn == nil || battle == nil {
		return
	}
	conn.SetBattleID(battle.ID)
	battle.AddWatcher(conn)
	sendBattleStartCallbacks(conn, strconv.FormatInt(charID, 10), battle.Participants, h.logger)
	_ = conn.SendCallback("onBattleStart", map[string]interface{}{
		"battleFieldId": battle.BattleFieldID,
		"cList":         cList,
		"guest":         guest,
		"sneakFlag":     0,
		"bossFlag":      false,
		"airBattle":     false,
		"battleType":    int(combatdomain.BattleTypePVP),
		"mapId":         battle.MapID,
	})
	if h.battleService != nil {
		h.battleService.SetTurnDeadlineWithDuration(battle.ID, strconv.FormatInt(charID, 10), appbattle.DefaultPVPTurnTimeout, conn)
	}
}

func (h *Handler) BloodBagInfo(_ *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return map[string]interface{}{
		"prices": map[string]interface{}{
			"3":  bloodBagDayPrices[3],
			"7":  bloodBagDayPrices[7],
			"30": bloodBagDayPrices[30],
		},
		"maxDays": bloodBagMaxDays,
	}, nil
}

func (h *Handler) loadBloodBagState(ctx context.Context, charID int64) map[string]interface{} {
	state := map[string]interface{}{"1": int64(0), "2": int64(0), "3": int64(0), "4": int64(0)}
	if h.featureRepo == nil || charID <= 0 {
		return state
	}
	list, err := h.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return state
	}
	for _, st := range list {
		if st != nil && st.FeatureKey == domainfeature.FeatureBloodBag {
			for i := 1; i <= 4; i++ {
				state[strconv.Itoa(i)] = appstatfeature.ReadBloodBagSlot(st.State, i)
			}
			break
		}
	}
	return state
}

func (h *Handler) saveBloodBagState(ctx context.Context, charID int64, state map[string]interface{}) {
	if h.featureRepo == nil || charID <= 0 {
		return
	}
	_ = h.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureBloodBag,
		State:       state,
	})
}

func (h *Handler) BuyBloodBag(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.charService == nil || len(args) < 1 {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	req, ok := args[0].(map[string]interface{})
	if charID <= 0 || !ok || req == nil {
		return nil, nil
	}
	bt, okBT := parsePhase5Int(req["bt"])
	if !okBT || bt < 1 || bt > 4 {
		return nil, nil
	}
	days, hasDays := parsePhase5Int(req["days"])
	bn, hasBN := parsePhase5Int64(req["bn"])

	state := h.loadBloodBagState(ctx.Context, charID)
	slotKey := strconv.Itoa(bt)
	held := appstatfeature.ReadBloodBagSlot(state, bt)
	nowMs := time.Now().UnixMilli()

	var goldCost int
	var newVal int64
	if hasDays && days > 0 {
		price, validDay := bloodBagDayPrices[days]
		if !validDay {
			return nil, nil
		}
		goldCost = price
		leftMs := int64(0)
		if held >= appstatfeature.BloodBagExpiryThreshold && held > nowMs {
			leftMs = held - nowMs
		}
		addMs := int64(days) * 86400000
		if leftMs+addMs > int64(bloodBagMaxDays)*86400000 {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Thời hạn túi máu đã đạt tối đa 365 ngày.")
			return nil, nil
		}
		newVal = nowMs + leftMs + addMs
	} else if hasBN && bn > 0 {
		baseHeld := held
		if baseHeld >= appstatfeature.BloodBagExpiryThreshold {
			baseHeld = 0
		}
		if baseHeld+bn > bloodBagPointCap {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Điểm túi máu vượt quá giới hạn tối đa.")
			return nil, nil
		}
		goldCost = int(math.Ceil(float64(bn) / 5000.0))
		if goldCost < 1 {
			goldCost = 1
		}
		newVal = baseHeld + bn
	} else {
		return nil, nil
	}

	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return nil, nil
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, int64(goldCost)); err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Vàng không đủ để mua túi máu.")
		return nil, nil
	}
	if err := h.charService.Save(ctx.Context, char); err != nil {
		return nil, nil
	}
	state[slotKey] = newVal
	h.saveBloodBagState(ctx.Context, charID, state)
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"ep":   appstatfeature.EncodeBloodBagEP(state),
		"gold": char.Gold,
	})
	return nil, nil
}

func parsePhase5Int(raw interface{}) (int, bool) {
	n, ok := parsePhase5Int64(raw)
	return int(n), ok
}

func parsePhase5Int64(raw interface{}) (int64, bool) {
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
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n, err == nil
	default:
		return 0, false
	}
}
