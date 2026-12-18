// Open-sourced by BaoLT

// Live session synchronization when character feature states are updated from the admin dashboard.
package adminhttp

import (
	"context"
	"strconv"
	"strings"

	appmonsterheart "mcgame-server/internal/application/monsterheart"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (s *Server) syncFeatureStateToLiveSession(
	ctx context.Context,
	char *character.Character,
	featureKey string,
	state map[string]interface{},
) (deliveryMode string, statusMessage string) {
	if s.sessionProvider == nil || char == nil {
		return "database_only", "Đã lưu trạng thái tính năng vào PostgreSQL. Người chơi không trực tuyến nên sẽ áp dụng khi đăng nhập lại."
	}

	conn := s.sessionProvider.GetConnectionByCharacterID(strconv.FormatInt(char.ID, 10))
	if conn == nil {
		return "database_only", "Đã lưu trạng thái tính năng vào PostgreSQL. Người chơi ngoại tuyến sẽ nhận dữ liệu mới khi đăng nhập lại."
	}

	switch featureKey {
	case statfeature.FeatureMonsterHeart:
		wire := appmonsterheart.DecodeState(state).Encode()
		_ = conn.SendCallback("updateMonsterHeartPanel", wire)
	case statfeature.FeatureRune:
		_ = conn.SendCallback("onRuneBagUpdate", buildAdminRuneWire(state))
	case statfeature.FeatureRuneChip:
		bag, _ := state["bag"].(map[string]interface{})
		if bag == nil {
			bag = map[string]interface{}{}
		}
		_ = conn.SendCallback("updateRuneChipBag", bag)
	case statfeature.FeatureDecoHole:
		positions, _ := state["positions"].(map[string]interface{})
		if positions == nil {
			positions = map[string]interface{}{}
		}
		_ = conn.SendCallback("onInitDecoratePanel", map[string]interface{}{
			"cid":       char.ID,
			"positions": positions,
		})
	case statfeature.FeatureExplorerMedal:
		level, score, charge := parseExplorerMedalInfo(state)
		_ = conn.SendCallback("updateEMPanel", []interface{}{level, map[string]interface{}{}, score, charge})
	case statfeature.FeatureMysteryTreasure:
		bag, _ := state["bag"].(map[string]interface{})
		if bag == nil {
			bag = map[string]interface{}{}
		}
		_ = conn.SendCallback("updateMysTreBag", bag)
	case statfeature.FeatureMagicArray:
		_ = conn.SendCallback("onGetAstrologicData", buildAdminAstrologyWire(state))
	case statfeature.FeaturePetPVE:
		pMap, _ := state["p"].(map[string]interface{})
		if pMap == nil {
			pMap = map[string]interface{}{}
		}
		kpMap := map[string]interface{}{"kp": state["kp"], "mlv": state["mlv"]}
		_ = conn.SendCallback("onUpdatePPVEPanel", kpMap, state, pMap, false)
	}

	if s.statRefresher != nil && featureAffectsDerivedStats(featureKey) {
		freshChar := char
		if s.characterProvider != nil {
			if loaded, err := s.characterProvider.FindByID(ctx, char.ID); err == nil && loaded != nil {
				freshChar = loaded
			}
		}
		s.statRefresher.ApplyCharacterElementState(ctx, freshChar)
		s.statRefresher.ApplyCharacterMakerSetState(ctx, freshChar)
		bonuses := s.statRefresher.AggregateEquipmentStats(ctx, freshChar.ID)
		_ = conn.SendCallback("onInitViewProp", character.BuildViewPropertiesWithEquipment(freshChar, bonuses))
		_ = conn.SendCallback("onUPP", character.BuildStatRefreshUPPPayloadWithEquipment(freshChar, bonuses))
	}

	return "live_session", "Đã lưu vào PostgreSQL và đồng bộ trực tiếp tới phiên đang online."
}

func featureAffectsDerivedStats(featureKey string) bool {
	switch featureKey {
	case statfeature.FeatureMonsterHeart, statfeature.FeatureExplorerMedal, statfeature.FeatureMagicArray:
		return true
	default:
		return false
	}
}

func buildAdminRuneWire(state map[string]interface{}) map[string]interface{} {
	chaBag, _ := state["chaBag"].(map[string]interface{})
	if chaBag == nil {
		chaBag = map[string]interface{}{}
	}
	petBag, _ := state["petBag"].(map[string]interface{})
	if petBag == nil {
		petBag = map[string]interface{}{}
	}
	return map[string]interface{}{
		"chaBag":    chaBag,
		"petBag":    petBag,
		"upLvlHole": state["upLvlHole"],
	}
}

func parseExplorerMedalInfo(state map[string]interface{}) (level, score, charge int) {
	info, _ := state["info"].(string)
	parts := strings.Split(info, "|")
	if len(parts) > 0 {
		level, _ = strconv.Atoi(strings.TrimSpace(parts[0]))
	}
	if len(parts) > 1 {
		score, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
	}
	if len(parts) > 2 {
		charge, _ = strconv.Atoi(strings.TrimSpace(parts[2]))
	}
	return level, score, charge
}

func buildAdminAstrologyWire(state map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"pickCount":    state["pickCount"],
		"refreshCount": state["refreshCount"],
		"buyPickCount": state["buyPickCount"],
		"starsNow":     state["starsCollected"],
		"starsToPick":  state["starsToPick"],
		"formula":      state["formulasClaimed"],
	}
}

var _ = (*rtmp.Connection)(nil)
