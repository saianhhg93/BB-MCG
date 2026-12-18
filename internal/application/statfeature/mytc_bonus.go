// MYTC (Ma Ấn Đồ Giám) stat bonus provider aggregating data_tbl_mytc_detail by classID and activated page level.
package statfeature

import (
	"context"
	"strconv"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

func (s *Service) applyMYTCBonus(ctx context.Context, charID int64, bonuses *domainchar.EquipmentStatBonuses, phase6State map[string]interface{}) {
	if bonuses == nil || len(phase6State) == 0 || s.gameDataManager == nil {
		return
	}
	mytc := stateValueAsMap(phase6State, "mytc")
	tc := stateValueAsMap(mytc, "tc")
	if len(tc) == 0 {
		return
	}
	details := s.gameDataManager.ListMytcDetails()
	if len(details) == 0 {
		return
	}

	classID := 1
	if s.charRepo != nil && charID > 0 {
		if ch, err := s.charRepo.FindByID(ctx, charID); err == nil && ch != nil && ch.ClassID >= 1 && ch.ClassID <= 6 {
			classID = ch.ClassID
		}
	}

	byTidLev := make(map[int]map[int]*models.MytcDetailTemplate)
	for _, d := range details {
		if d == nil {
			continue
		}
		tid := int(d.Tid)
		lev := int(d.Lev)
		if byTidLev[tid] == nil {
			byTidLev[tid] = make(map[int]*models.MytcDetailTemplate)
		}
		byTidLev[tid][lev] = d
	}

	for rawTid, rawLev := range tc {
		tid, err := strconvAtoi(rawTid)
		if err != nil || tid <= 0 {
			continue
		}
		lev, ok := intValue(rawLev)
		if !ok || lev <= 0 {
			continue
		}
		row := byTidLev[tid][lev]
		if row == nil {
			continue
		}
		propStr := mytcClassPropString(row, classID)
		applyMYTCPropString(bonuses, propStr)
	}
}

func mytcClassPropString(d *models.MytcDetailTemplate, classID int) string {
	switch classID {
	case 2:
		return d.C2
	case 3:
		return d.C3
	case 4:
		return d.C4
	case 5:
		return d.C5
	case 6:
		return d.C6
	default:
		return d.C1
	}
}

func applyMYTCPropString(bonuses *domainchar.EquipmentStatBonuses, propStr string) {
	if bonuses == nil || propStr == "" {
		return
	}
	for _, token := range strings.Split(propStr, "|") {
		token = strings.TrimSpace(token)
		if token == "" {
			continue
		}
		parts := strings.SplitN(token, ":", 2)
		if len(parts) != 2 {
			continue
		}
		propID, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		val, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err1 != nil || err2 != nil || propID <= 0 || val == 0 {
			continue
		}
		applyCharacterPropBonus(bonuses, propID, val)
	}
}
