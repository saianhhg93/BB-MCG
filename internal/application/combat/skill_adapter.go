// Open-sourced by BaoLT

// GamedataSkillAdapter bridges the gamedata skill templates to the combat domain SkillGetter interface.
// Maps models.SkillTemplate fields to SkillInfo used by TurnProcessor.
// Falls back to hardcoded DefaultSkillTemplates for basic skills (1001-1005).
package combat

import (
	"regexp"
	"strconv"
	"strings"

	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

const (
	gamedataTypeClose       = 1
	gamedataTypeRemote      = 2
	gamedataTypeMagic       = 3
	gamedataTypeMagicBullet = 4
	gamedataTypeMagicHeal   = 5
	gamedataTypeStateAdd    = 6
	gamedataTypeStateDel    = 7
	gamedataTypeFuncHurt    = 8
	gamedataTypeFuncRecover = 9
	gamedataTypeDefender    = 10

	defaultObservedImpactEffect = 2080130010008
)

var (
	reDamageTimesPrefix = regexp.MustCompile(`(?i)(?:gây(?:\s+ra)?|sát thương)\s*[x×]\s*(\d+(?:\.\d+)?)`)
	reDamagePctBefore   = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*%\s*(?:sát thương|lực tấn công)`)
	reDamagePctAfter    = regexp.MustCompile(`(?i)(?:gây(?:\s+ra)?(?:\s+sát thương)?)\s*(\d+(?:\.\d+)?)\s*%`)
	reDamagePctIs       = regexp.MustCompile(`(?i)(?:là|bằng)\s*(\d+(?:\.\d+)?)\s*%`)
)

type GamedataSkillAdapter struct {
	manager *gamedata.Manager
}

func NewGamedataSkillAdapter(manager *gamedata.Manager) *GamedataSkillAdapter {
	return &GamedataSkillAdapter{manager: manager}
}

func (a *GamedataSkillAdapter) GetSkillInfo(skillID int) *combat.SkillInfo {
	if a.manager == nil {
		return a.fallbackSkillInfo(skillID)
	}

	tpl := a.manager.GetSkill(skillID)
	if tpl == nil {
		return a.fallbackSkillInfo(skillID)
	}

	info := buildSkillInfoFromGamedata(tpl)
	info.BuffEffect = resolveBuffStatusEffect(a.manager, int(tpl.BuffID), tpl.Name, tpl.Description)
	if a.manager.GetBuff(info.BuffID) != nil && clientsKnowBuff(info.BuffID) {
		info.BuffIconID = info.BuffID
	}
	attachArtifactProfile(a.manager, info, tpl)
	attachPetProfile(a.manager, info, tpl)
	attachClassProfile(a.manager, info, tpl)
	info.TurnProc = petTurnProc(a.manager, tpl)
	return info
}

func buildSkillInfoFromGamedata(tpl *gamedatamodels.SkillTemplate) *combat.SkillInfo {
	skillEffID := int(tpl.SkillEffID)
	if skillEffID == 0 {
		skillEffID = resolveSkillEffectID(int(tpl.Type))
	}
	st := &skill.SkillTemplate{
		ID:            int(tpl.ID),
		Name:          tpl.Name,
		SkillType:     mapSkillType(int(tpl.Type)),
		TargetType:    mapTargetType(int(tpl.TargetType)),
		AttackCount:   resolveAttackCount(tpl.AttackNum),
		FrontEffID:    int(tpl.FrontEffID),
		AttackEffID:   int(tpl.AttackEffID),
		SkillEffID:    skillEffID,
		BulletID:      int(tpl.BulletID),
		BaseDamage:    0,
		Multiplier:    resolveDescriptionMultiplier(tpl.Description),
		MPCost:        int(tpl.UseMP),
		SPCost:        int(tpl.UseSP),
		Cooldown:      0,
		Range:         mapSkillRange(int(tpl.Type)),
		RequiredLevel: int(tpl.ReqLevel),
		Description:   tpl.Description,
	}

	if st.Multiplier <= 0 {
		st.Multiplier = 1.0
	}

	return &combat.SkillInfo{
		Template:     st,
		Kind:         int(tpl.Kind),
		CombatTarget: mapCombatTargetType(int(tpl.TargetType)),
		AreaType:     mapAreaType(int(tpl.AreaAttack)),
		AreaSize:     resolveAreaSize(int(tpl.TargetNum)),
		BuffID:       int(tpl.BuffID),
		BuffEffect:   resolveBuffStatusEffect(nil, int(tpl.BuffID), tpl.Name, tpl.Description),
		BuffRate:     tpl.BuffRate / 100.0,
		BuffDuration: int(tpl.BuffRound),
	}
}

func resolveBuffStatusEffect(mgr *gamedata.Manager, buffID int, skillName, skillDesc string) combat.StatusEffectType {
	var textParts []string
	if mgr != nil && buffID > 0 {
		if b := mgr.GetBuff(buffID); b != nil {
			textParts = append(textParts, b.Name, b.Description)
		}
	}
	textParts = append(textParts, skillName, skillDesc)
	combined := strings.ToLower(strings.Join(textParts, " "))

	switch {
	case strings.Contains(combined, "choáng") || strings.Contains(combined, "ngất") || strings.Contains(combined, "dizzy"):
		return combat.StatusDizzy
	case strings.Contains(combined, "hỗn loạn") || strings.Contains(combined, "mê hoặc") || strings.Contains(combined, "confus"):
		return combat.StatusConfusion
	case strings.Contains(combined, "ngủ") || strings.Contains(combined, "sleep"):
		return combat.StatusSleep
	case strings.Contains(combined, "độc") || strings.Contains(combined, "poison"):
		return combat.StatusPoison
	case strings.Contains(combined, "thiêu đốt") || strings.Contains(combined, "bỏng") || strings.Contains(combined, "fire"):
		return combat.StatusFire
	case strings.Contains(combined, "đóng băng") || strings.Contains(combined, "hàn băng") || strings.Contains(combined, "ice"):
		return combat.StatusIce
	case strings.Contains(combined, "chói") || strings.Contains(combined, "sét") || strings.Contains(combined, "light"):
		return combat.StatusLight
	case strings.Contains(combined, "câm lặng") || strings.Contains(combined, "phong ấn") || strings.Contains(combined, "silence"):
		return combat.StatusSilence
	case strings.Contains(combined, "phản loạn") || strings.Contains(combined, "cuồng nộ") || strings.Contains(combined, "rebellion"):
		return combat.StatusRebellion
	case strings.Contains(combined, "hóa đá") || strings.Contains(combined, "stone"):
		return combat.StatusStone
	case strings.Contains(combined, "phòng ngự") || strings.Contains(combined, "giáp") || strings.Contains(combined, "hộ thuẫn") || strings.Contains(combined, "tăng") || strings.Contains(combined, "buff"):
		return combat.StatusDefence
	}

	switch buffID {
	case 1:
		return combat.StatusDizzy
	case 2:
		return combat.StatusConfusion
	case 3:
		return combat.StatusSleep
	case 4:
		return combat.StatusPoison
	case 5:
		return combat.StatusFire
	case 6:
		return combat.StatusIce
	case 7:
		return combat.StatusLight
	case 8:
		return combat.StatusSilence
	case 9:
		return combat.StatusRebellion
	case 10:
		return combat.StatusStone
	default:
		return combat.StatusNormal
	}
}

func (a *GamedataSkillAdapter) GetCreatureSkillIDs(creatureTemplateID int) []int {
	if a.manager == nil || creatureTemplateID <= 0 {
		return nil
	}
	entries := a.manager.GetCreatureSkills(creatureTemplateID)
	if len(entries) == 0 {
		return nil
	}
	ids := make([]int, 0, len(entries))
	for _, entry := range entries {
		skillID := int(entry.Sid)
		if skillID <= 0 {
			continue
		}
		if tpl := a.manager.GetSkill(skillID); tpl != nil && int(tpl.Kind) == 2 {
			continue
		}
		ids = append(ids, skillID)
	}
	return ids
}

func (a *GamedataSkillAdapter) fallbackSkillInfo(skillID int) *combat.SkillInfo {
	tpl := skill.GetSkillTemplate(skillID)
	if tpl == nil {
		return nil
	}
	return &combat.SkillInfo{
		Template:     tpl,
		CombatTarget: combat.TargetEnemy,
		AreaType:     combat.AreaNone,
		AreaSize:     1,
	}
}

func mapSkillType(gamedataType int) skill.SkillType {
	switch gamedataType {
	case gamedataTypeClose, gamedataTypeRemote:
		return skill.SkillTypePhysical
	case gamedataTypeMagic, gamedataTypeMagicBullet:
		return skill.SkillTypeMagic
	case gamedataTypeMagicHeal, gamedataTypeFuncRecover:
		return skill.SkillTypeHeal
	case gamedataTypeStateAdd:
		return skill.SkillTypeBuff
	case gamedataTypeStateDel:
		return skill.SkillTypeDebuff
	case gamedataTypeFuncHurt:
		return skill.SkillTypePhysical
	case gamedataTypeDefender:
		return skill.SkillTypeBuff
	default:
		return skill.SkillTypePhysical
	}
}

func mapTargetType(gamedataTarget int) skill.TargetType {
	switch gamedataTarget {
	case 1:
		return skill.TargetTypeSelf
	case 2, 3:
		return skill.TargetTypeSelf
	case 4, 5, 6, 7:
		return skill.TargetTypeSingle
	case 8, 9, 10:
		return skill.TargetTypeAlly
	case 11:
		return skill.TargetTypeAOE
	case 12:
		return skill.TargetTypeSingle
	default:
		return skill.TargetTypeSingle
	}
}

func mapCombatTargetType(gamedataTarget int) combat.TargetType {
	switch gamedataTarget {
	case 1:
		return combat.TargetSelf
	case 2:
		return combat.TargetSelfPlayer
	case 3:
		return combat.TargetSelfPet
	case 4:
		return combat.TargetEnemy
	case 5:
		return combat.TargetEnemyPlayer
	case 6:
		return combat.TargetEnemyCreature
	case 7:
		return combat.TargetEnemyNoBoss
	case 8:
		return combat.TargetTeam
	case 9:
		return combat.TargetTeamPlayer
	case 10:
		return combat.TargetTeamPet
	case 11:
		return combat.TargetAll
	case 12:
		return combat.TargetPlayer
	case 13:
		return combat.TargetTeam
	case 14, 15:
		return combat.TargetSelf
	default:
		return combat.TargetEnemy
	}
}

func mapAreaType(areaAttack int) combat.AreaType {
	switch areaAttack {
	case 1:
		return combat.AreaVertical
	case 2:
		return combat.AreaHorizontal
	case 3:
		return combat.AreaCross
	case 4:
		return combat.AreaRandom
	default:
		return combat.AreaNone
	}
}

func resolveAreaSize(targetNum int) int {
	if targetNum <= 0 {
		return 1
	}
	return targetNum
}

func resolveBaseDamage(expSkill float64) int {
	if expSkill <= 0 {
		return 0
	}
	return int(expSkill)
}

func resolveMultiplier(dexSkill float64) float64 {
	if dexSkill <= 0 {
		return 0
	}
	if dexSkill > 10 {
		return dexSkill / 100.0
	}
	return dexSkill
}

func resolveDescriptionMultiplier(description string) float64 {
	desc := strings.TrimSpace(description)
	if desc == "" {
		return 1.0
	}
	clampMult := func(v float64) float64 {
		if v < 0.25 {
			return 0.25
		}
		if v > 5.0 {
			return 5.0
		}
		return v
	}
	if m := reDamagePctBefore.FindStringSubmatch(desc); len(m) == 2 {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil && v > 0 {
			return clampMult(v / 100.0)
		}
	}
	if m := reDamagePctAfter.FindStringSubmatch(desc); len(m) == 2 {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil && v > 0 {
			return clampMult(v / 100.0)
		}
	}
	if m := reDamagePctIs.FindStringSubmatch(desc); len(m) == 2 {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil && v > 0 {
			return clampMult(v / 100.0)
		}
	}
	if m := reDamageTimesPrefix.FindStringSubmatch(desc); len(m) == 2 {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil && v > 0 {
			return clampMult(v)
		}
	}
	return 1.0
}

func resolveAttackCount(attackNum float64) int {
	if attackNum < 1 {
		return 1
	}
	return int(attackNum)
}

func resolveSkillEffectID(gamedataType int) int {
	switch gamedataType {
	case gamedataTypeClose,
		gamedataTypeRemote,
		gamedataTypeMagic,
		gamedataTypeMagicBullet,
		gamedataTypeFuncHurt:
		return defaultObservedImpactEffect
	default:
		return 0
	}
}

func mapSkillRange(gamedataType int) int {
	switch gamedataType {
	case gamedataTypeClose:
		return 1
	case gamedataTypeRemote,
		gamedataTypeMagic,
		gamedataTypeMagicBullet,
		gamedataTypeMagicHeal,
		gamedataTypeStateAdd,
		gamedataTypeStateDel,
		gamedataTypeFuncHurt,
		gamedataTypeFuncRecover,
		gamedataTypeDefender:
		return 2
	default:
		return 0
	}
}
