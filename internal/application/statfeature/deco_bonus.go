// Stat bonuses of the Hồn Khí Vương Tộc panel (FeatureDecoHole) for the character and the fielded pet.
//
// Sources and who receives them:
//   - Enhancement level: TBL_DECO_HOLE row "hid" of the four positions, reach given by target_type.
//   - Activated appearances: TBL_DECO_SHOW rows listed in activeFlag.s, reach given by target_type.
//   - Socketed runes: TBL_DECO_RUNE, kind 1 is a character rune and kind 2 a pet rune.
//     Rune ids are r1..r16; activeFlag.r only marks the open holes with 1 and must never be read as rune id 1.
//
// target_type uses the TBL_BUFF convention: 1 character, 2 pet, 3 both. Every hole and appearance row is 3, so both
// get the full printed value. Rows without target_type count for the character only.
//
// Units follow DecoratePanel.updateDecoRuneProp: HP, attack, defence and speed are raw points, 8 9 13 14 31 32 58 61
// are stored times 10000, and 34 59 60 62 63 71 times 100. TipDecoShow prints a base stat with per=1 as raw/10000 %.
package statfeature

import (
	"encoding/json"
	"strconv"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
)

const (
	decoTargetCharacter = 1
	decoTargetPet       = 2
	decoTargetBoth      = 3
)

type decoPropKey struct {
	propID  int
	percent bool
}

type decoPropTotals map[decoPropKey]float64

func (t decoPropTotals) add(propID int, raw float64, per float64) {
	if propID <= 0 || raw == 0 {
		return
	}
	switch propID {
	case 8, 9, 13, 14, 31, 32, 58, 61:
		t[decoPropKey{propID: propID}] += raw / 10000
	case 34, 59, 60, 62, 63, 71:
		t[decoPropKey{propID: propID}] += raw / 100
	default:
		if int(per) == 1 {
			t[decoPropKey{propID: propID, percent: true}] += raw / 10000
			return
		}
		t[decoPropKey{propID: propID}] += raw
	}
}

func decoReaches(targetType float64, target int) bool {
	switch int(targetType) {
	case 0:
		return target == decoTargetCharacter
	case decoTargetBoth:
		return true
	default:
		return int(targetType) == target
	}
}

func (s *Service) applyDecoCharacterBonus(bonuses *domainchar.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil {
		return
	}
	for key, total := range s.collectDecoProps(state, decoTargetCharacter) {
		if key.percent {
			applyPercentCharacterPropBonus(bonuses, key.propID, total)
			continue
		}
		applyScaledFeaturePropBonus(bonuses, key.propID, total)
	}
}

func (s *Service) applyDecoPetBonus(bonuses *domainpet.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil {
		return
	}
	for key, total := range s.collectDecoProps(state, decoTargetPet) {
		if key.percent {
			bonuses.AddPercentFloat(key.propID, total)
			continue
		}
		applyNormalizedPetFeatureProp(bonuses, key.propID, total)
	}
}

func isFieldedPet(p *domainpet.Pet) bool {
	return p != nil && p.ClientState() == int(domainpet.PetStateBattle)
}

func (s *Service) collectDecoProps(state map[string]interface{}, target int) decoPropTotals {
	totals := decoPropTotals{}
	if len(state) == 0 || s.gameDataManager == nil {
		return totals
	}
	positions := stateValueAsMap(state, "positions")
	if len(positions) == 0 {
		positions = state
	}
	for position := 1; position <= 4; position++ {
		hole, ok := positions[strconv.Itoa(position)].(map[string]interface{})
		if !ok {
			continue
		}
		s.collectDecoHoleLevel(totals, hole, target)
		s.collectDecoShows(totals, hole, position, target)
		for _, runeID := range extractDecoHoleRuneIDs(hole) {
			if tpl := s.gameDataManager.GetDecoRune(runeID); tpl != nil && int(tpl.Kind) == target {
				totals.add(int(tpl.PropType), tpl.PropNum, tpl.Per)
			}
		}
	}
	return totals
}

func (s *Service) collectDecoHoleLevel(totals decoPropTotals, hole map[string]interface{}, target int) {
	hid, ok := intValue(hole["hid"])
	if !ok || hid <= 0 {
		return
	}
	tpl := s.gameDataManager.GetDecoHole(hid)
	if tpl == nil || !decoReaches(tpl.TargetType, target) {
		return
	}
	totals.add(int(tpl.PropType1), tpl.PropNum1, tpl.Per)
	totals.add(int(tpl.PropType2), tpl.PropNum2, tpl.Per)
	totals.add(int(tpl.PropType3), tpl.PropNum3, tpl.Per)
	totals.add(int(tpl.PropType4), tpl.PropNum4, tpl.Per)
}

func (s *Service) collectDecoShows(totals decoPropTotals, hole map[string]interface{}, position int, target int) {
	var doc struct {
		S map[string]interface{} `json:"s"`
	}
	if err := json.Unmarshal([]byte(decoActiveFlag(hole)), &doc); err != nil {
		return
	}
	for rawID, rawActive := range doc.S {
		showID, err := strconv.Atoi(rawID)
		active, ok := intValue(rawActive)
		if err != nil || !ok || active <= 0 {
			continue
		}
		tpl := s.gameDataManager.GetDecoShow(showID)
		if tpl == nil || int(tpl.Position) != position || !decoReaches(tpl.TargetType, target) {
			continue
		}
		totals.add(int(tpl.PropType1), tpl.PropNum1, tpl.Per)
		totals.add(int(tpl.PropType2), tpl.PropNum2, tpl.Per)
		totals.add(int(tpl.PropType3), tpl.PropNum3, tpl.Per)
		totals.add(int(tpl.PropType4), tpl.PropNum4, tpl.Per)
	}
}

func decoActiveFlag(hole map[string]interface{}) string {
	flag, _ := hole["activeFlag"].(string)
	if flag == "" {
		flag, _ = hole["active_flag"].(string)
	}
	return strings.TrimSpace(flag)
}

func extractDecoHoleRuneIDs(hole map[string]interface{}) []int {
	ids := make([]int, 0, 16)
	for i := 1; i <= 16; i++ {
		if runeID, ok := intValue(hole["r"+strconv.Itoa(i)]); ok && runeID > 0 {
			ids = append(ids, runeID)
		}
	}
	return ids
}
