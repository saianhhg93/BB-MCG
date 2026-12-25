// Open-sourced by BaoLT

package guild

import (
	"strconv"
	"strings"

	appguild "mcgame-server/internal/application/guild"
	domainguild "mcgame-server/internal/domain/guild"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"
)

func findExtendPosition(gd *gamedata.Manager, mapID, extID int) *models.ExtendPositionTemplate {
	if gd == nil || extID <= 0 {
		return nil
	}
	for _, pos := range gd.GetExtendPositionsByMapID(mapID) {
		if pos != nil && int(pos.ID) == extID {
			return pos
		}
	}
	return nil
}

func hasNextBuildingLevel(gd *gamedata.Manager, cur *models.BuildingTemplate) bool {
	if gd == nil || cur == nil {
		return false
	}
	if cur.PostBuilding > 0 && gd.GetBuilding(int(cur.PostBuilding)) != nil {
		return true
	}
	nextLevel := int(cur.Level) + 1
	for _, candidate := range gd.GetAllBuildings() {
		if candidate != nil && candidate.CodeName == cur.CodeName && int(candidate.Level) == nextLevel {
			return true
		}
	}
	return false
}

func validateBuildingRules(
	gd *gamedata.Manager,
	guildItem *domainguild.Guild,
	extID int,
	targetTpl *models.BuildingTemplate,
	mode int,
	activeCreates []*constructionState,
) error {
	if gd == nil || guildItem == nil || targetTpl == nil {
		return appguild.ErrInvalidBuildingState
	}
	if targetTpl.CodeName == "" || targetTpl.CodeName == "EXT_POINT" || int(targetTpl.Level) < 1 {
		return appguild.ErrInvalidBuildingState
	}

	switch mode {
	case constructionCreateMode:
		if guildItem.Buildings[extID] > 0 {
			return appguild.ErrInvalidBuildingState
		}
		if int(targetTpl.Level) != 1 {
			return appguild.ErrInvalidBuildingState
		}
		if limit := int(targetTpl.NumLimit); limit > 0 {
			count := 0
			for _, tid := range guildItem.Buildings {
				if tid <= 0 {
					continue
				}
				if bTpl := gd.GetBuilding(tid); bTpl != nil && bTpl.CodeName == targetTpl.CodeName {
					count++
				}
			}
			for _, st := range activeCreates {
				if st == nil || st.ExtendID == extID || st.Mode != constructionCreateMode {
					continue
				}
				if bTpl := gd.GetBuilding(st.TargetTID); bTpl != nil && bTpl.CodeName == targetTpl.CodeName {
					count++
				}
			}
			if count >= limit {
				return appguild.ErrInvalidBuildingState
			}
		}
	case constructionUpgradeMode:
		curTID := guildItem.Buildings[extID]
		if curTID <= 0 {
			return appguild.ErrInvalidBuildingState
		}
		curTpl := gd.GetBuilding(curTID)
		if curTpl == nil || curTpl.CodeName != targetTpl.CodeName || int(targetTpl.Level) != int(curTpl.Level)+1 {
			return appguild.ErrInvalidBuildingState
		}
	default:
		return appguild.ErrInvalidBuildingState
	}

	if err := checkPreBuildings(gd, guildItem.Buildings, targetTpl.PreBuilding); err != nil {
		return err
	}
	return nil
}

func checkPreBuildings(gd *gamedata.Manager, buildings map[int]int, preBuilding string) error {
	trimmed := strings.TrimSpace(preBuilding)
	if trimmed == "" {
		return nil
	}
	parts := strings.Split(trimmed, "|")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		reqTID, err := strconv.Atoi(part)
		if err != nil || reqTID <= 0 {
			continue
		}
		reqTpl := gd.GetBuilding(reqTID)
		if reqTpl == nil {
			return appguild.ErrInvalidBuildingState
		}
		satisfied := false
		for _, builtTID := range buildings {
			if builtTID <= 0 {
				continue
			}
			builtTpl := gd.GetBuilding(builtTID)
			if builtTpl != nil && builtTpl.CodeName == reqTpl.CodeName && int(builtTpl.Level) >= int(reqTpl.Level) {
				satisfied = true
				break
			}
		}
		if !satisfied {
			return appguild.ErrInvalidBuildingState
		}
	}
	return nil
}

func checkGuildBuildingResources(guildItem *domainguild.Guild, targetTpl *models.BuildingTemplate) error {
	if guildItem == nil || targetTpl == nil {
		return appguild.ErrInvalidBuildingState
	}
	if guildItem.Funds < int64(targetTpl.MoneyCost) || guildItem.Experience < int64(targetTpl.ExpCost) {
		return appguild.ErrInsufficientFunds
	}
	genHave, rareHave, spHave := countGuildMaterials(guildItem.Warehouse)
	if genHave < int(targetTpl.GenMCost) || rareHave < int(targetTpl.RareMCost) || spHave < int(targetTpl.SPMCost) {
		return appguild.ErrInsufficientMaterials
	}
	return nil
}

func countGuildMaterials(warehouse map[string]interface{}) (int, int, int) {
	genHave, rareHave, spHave := 0, 0, 0
	for _, raw := range warehouse {
		slot, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		stack := safeInt(slot["stackNum"])
		if stack <= 0 {
			continue
		}
		switch safeInt(slot["tid"]) {
		case guildMaterialNormalTemplate:
			genHave += stack
		case guildMaterialRareTemplate:
			rareHave += stack
		case guildMaterialSpecialTemplate:
			spHave += stack
		}
	}
	return genHave, rareHave, spHave
}

func extendPointDTO(pos *models.ExtendPositionTemplate) map[string]interface{} {
	return map[string]interface{}{
		"posX":      strconv.Itoa(int(pos.PosX)),
		"layer":     "0",
		"tid":       strconv.Itoa(int(pos.Tid)),
		"id":        strconv.Itoa(int(pos.ID)),
		"mid":       strconv.Itoa(int(pos.Mid)),
		"posY":      strconv.Itoa(int(pos.PosY)),
		"posDir":    strconv.Itoa(int(pos.PosDir)),
		"buildType": strconv.Itoa(int(pos.BuildType)),
	}
}

func guildBuildingDTO(guildItem *domainguild.Guild, pos *models.ExtendPositionTemplate, tid int, buildState string) map[string]interface{} {
	extID := int(pos.ID)
	return map[string]interface{}{
		"targetId":   nil,
		"posX":       strconv.Itoa(int(pos.PosX)),
		"layer":      "1",
		"tid":        strconv.Itoa(tid),
		"buildState": buildState,
		"posY":       strconv.Itoa(int(pos.PosY)),
		"posDir":     strconv.Itoa(int(pos.PosDir)),
		"permission": "",
		"cid":        nil,
		"time":       gametime.InICT(guildItem.CreatedAt).Format("2006-01-02 15:04:05"),
		"extendId":   strconv.Itoa(extID),
		"id":         strconv.Itoa(guildBuildingIDBase + extID),
		"mid":        strconv.Itoa(guildMapID),
		"gid":        strconv.FormatInt(guildItem.ID, 10),
	}
}
