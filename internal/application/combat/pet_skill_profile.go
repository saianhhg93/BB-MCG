// Builds the battle profile of a pet's active skill from its row in data_tbl_skill and the buffs it points to.
//
// The tables give the type, targets, costs, buff, chance and rounds. Damage, healing and other amounts exist only in
// the Vietnamese description, so they are read from there. A description without an amount uses rankMultiplier: 10%
// per skill level and 50% per enhancement (∮/◆ is the first, ㄨ/★ the second), so an enhanced skill is never weaker.
//
// Only skills whose req_class holds |100| (pets) get a profile, and only pets run it: monsters share these rows and
// keep their old behaviour.
package combat

import (
	"regexp"
	"strings"

	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

const (
	petClassTag        = "|100|"
	gamedataTypeRage   = 23
	gamedataTypeRevive = 24
	gamedataTargetAny  = 11
	gamedataTargetAlly = 13
	gamedataTargetFoe  = 15
	gamedataRandomBuff = -2
	maxPetMultiplier   = 6.0
	sacrificeHPCost    = 0.9
	swallowHealPct     = 10
	unstatedExecutePct = 20
	unstatedRestorePct = 30
)

func enhancementTier(name string) int {
	switch {
	case strings.ContainsAny(name, "ㄨ★"):
		return 2
	case strings.ContainsAny(name, "∮◆"):
		return 1
	default:
		return 0
	}
}

func rankMultiplier(tpl *gamedatamodels.SkillTemplate) float64 {
	return 1 + 0.1*max(tpl.Level-1, 0) + 0.5*float64(enhancementTier(tpl.Name))
}

func isPetSkill(tpl *gamedatamodels.SkillTemplate) bool {
	return tpl != nil && int(tpl.Kind) != 2 && strings.Contains(tpl.ReqClass, petClassTag)
}

func buildPetSkillProfile(manager *gamedata.Manager, tpl *gamedatamodels.SkillTemplate) *combat.PetSkillProfile {
	text := cleanSkillText(tpl.Description)
	profile := &combat.PetSkillProfile{
		Class:      petSkillClass(tpl, text),
		MPCost:     tpl.UseMP,
		HPCost:     tpl.UseHP,
		Multiplier: rankMultiplier(tpl),
		BuffRate:   tpl.BuffRate,
		BuffRounds: max(int(tpl.BuffRound), 1),
		NoBoss:     strings.Contains(text, "boss") && hasAny(text, "vô hiệu", "không phải boss", "không có tác dụng"),
		DispelAll:  hasAny(text, "tất cả buff", "trạng thái khống chế", "tịnh hóa"),
	}
	if profile.BuffRate <= 0 {
		profile.BuffRate = 100
	}
	if hasAny(text, "hi sinh bản thân") && profile.HPCost <= 0 {
		profile.HPCost = sacrificeHPCost
	}
	profile.Buffs, profile.PickOneBuff = petSkillBuffs(manager, tpl, text)
	switch profile.Class {
	case combat.PetSkillDamage:
		readDamage(profile, tpl, text)
	case combat.PetSkillHeal:
		readHealing(profile, text)
	case combat.PetSkillCleanse:
		profile.CleanseChance = 100
		if strings.Contains(text, "nuốt") {
			profile.SelfHealMaxPct = swallowHealPct
		}
	case combat.PetSkillRevive:
		profile.HealTargetMaxPct = max(firstAmount(reHealHP, text), 20)
	}
	if profile.CleanseChance == 0 {
		profile.CleanseChance = firstAmount(reCleanse, text)
	}
	if profile.DispelAll && profile.CleanseChance == 0 {
		profile.CleanseChance = 100
	}
	profile.DispelChance = profile.CleanseChance
	if profile.Class == combat.PetSkillSupport && profile.CleanseChance == 0 && !anyBuffWorks(profile.Buffs) && text != "" {
		profile.Buffs = describedBuff(tpl)
	}
	readSelfStun(profile, text)
	return profile
}

func anyBuffWorks(buffs []*combat.BuffSpec) bool {
	for _, buff := range buffs {
		if buff.Harmful || buff.Helpful() {
			return true
		}
	}
	return false
}

func petSkillClass(tpl *gamedatamodels.SkillTemplate, text string) combat.PetSkillClass {
	kind, target := int(tpl.Type), int(tpl.TargetType)
	switch {
	case kind == gamedataTypeRevive || strings.Contains(strings.ReplaceAll(text, "phục hồi sinh", ""), "hồi sinh"):
		return combat.PetSkillRevive
	case kind == gamedataTypeMagicHeal || kind == gamedataTypeFuncRecover:
		return combat.PetSkillHeal
	case kind == gamedataTypeStateDel:
		return combat.PetSkillCleanse
	case kind == gamedataTypeStateAdd && strings.Contains(text, "sát thương cố định"):
		return combat.PetSkillDamage
	case target == 1 || target == 2 || target == 3 || target >= 8 && target <= 10 || target == gamedataTargetAlly:
		return combat.PetSkillSupport
	case kind <= gamedataTypeMagicBullet || kind == gamedataTypeFuncHurt || kind == gamedataTypeRage:
		return combat.PetSkillDamage
	default:
		return combat.PetSkillSupport
	}
}

func readSelfStun(p *combat.PetSkillProfile, text string) {
	switch {
	case p.MaxMarks > 0, strings.Contains(text, "không thể tiêu diệt kẻ thù thì bản thân"):
		p.SelfStun = combat.SelfStunUnlessKill
	case hasAny(text, "bị mất 1 lượt", "nghỉ ngơi trong 1 lượt", "sau đó bị tê liệt", "tấn công sẽ không thể di chuyển", "bản thân cũng bị tê liệt"):
		p.SelfStun = combat.SelfStunAlways
	}
}

func readDamage(p *combat.PetSkillProfile, tpl *gamedatamodels.SkillTemplate, text string) {
	readMultiplier(p, text)
	p.Fixed = strings.Contains(text, "sát thương cố định")
	p.TargetDefensePct = firstAmount(reTargetDefense, text)
	readHPDamage(p, text)
	if chance, share := secondAmount(reSelfMaxHP, text); share > 0 {
		p.BonusChance, p.SelfMaxHPPct = chance, share
	}
	if chance, share := secondAmount(reTrueDamage, text); share > 0 {
		p.BonusChance, p.BonusAttackMult = chance, p.Multiplier*share/100
	}
	p.ExecuteChance = firstAmount(reExecute, text)
	p.ExecuteWounded = strings.Contains(text, "có lượng hp không đầy")
	if hasAny(text, "trực tiếp giết", "trực tiếp tiêu diệt", "giết chết 1", "giết ngay", "trảm sát", "hạ gục ngay", "tất sát", "即死") && p.ExecuteChance == 0 || strings.HasPrefix(text, "1 đòn chí mạng") {
		p.ExecuteChance = 100
		if hasAny(text, "tỉ lệ trực tiếp") {
			p.ExecuteChance = unstatedExecutePct
		}
	}
	if lethal := firstAmount(reLethal, text); lethal > 0 {
		p.BonusChance, p.TargetCurHPPct = lethal, 100
	}
	readRecovery(p, text)
	p.RepeatChance = firstAmount(reRepeat, text)
	p.MaxMarks = int(firstAmount(reMaxMarks, text))
	p.BuffOnCaster = len(p.Buffs) > 0 && p.Buffs[0].Helpful() && int(tpl.Type) != gamedataTypeStateAdd
}

func readHPDamage(p *combat.PetSkillProfile, text string) {
	if low, high := secondAmount(reWoundRange, text); high > 0 {
		p.TargetMaxHPPct = (low + high) / 2
	} else if len(p.Buffs) == 0 || !strings.Contains(text, "mỗi lượt") && !strings.Contains(text, "trong mỗi") {
		p.TargetMaxHPPct = firstAmount(reTargetMaxHP, text)
	}
	if !strings.Contains(text, "mỗi lượt") {
		p.TargetCurHPPct = firstAmount(reTargetCurHP, text)
	}
	p.TargetMinDamage = int(firstAmount(reMinDamage, text))
	if share := firstAmount(reSelfTotalHP, text); share > 0 {
		p.SelfMaxHPPct = share
	} else if hasAny(text, "phụ thuộc vào hp của bản thân", "tùy thuộc vào hp bản thân") {
		p.SelfMaxHPPct = p.HPCost * 100
	}
}

func readRecovery(p *combat.PetSkillProfile, text string) {
	p.DrainMPPct = firstAmount(reDrainMP, text)
	if p.KillHealLostPct = firstAmount(reKillHeal, text); p.KillHealLostPct > 0 {
		return
	}
	p.LifestealPct = firstAmount(reLifesteal, text)
	if drained := firstAmount(reDrainHP, text); drained > 0 {
		p.LifestealPct = 100
		if p.TargetCurHPPct == 0 {
			p.TargetMaxHPPct = drained
		}
	} else if p.LifestealPct == 0 && hasAny(text, "hút 1 lượng lớn hp", "hút máu") {
		p.LifestealPct = 50
	}
	if p.LifestealPct == 0 {
		p.SelfHealMaxPct = firstAmount(reSelfHeal, text)
	}
}

func readMultiplier(p *combat.PetSkillProfile, text string) {
	for _, step := range reLowHP.FindAllStringSubmatch(text, -1) {
		p.LowHP = append(p.LowHP, combat.HPMultiplier{BelowPct: parseAmount(step[1]), Multiplier: parseAmount(step[2]) / 100})
	}
	if len(p.LowHP) > 0 {
		if other := firstAmount(reOtherHP, text); other > 0 {
			p.Multiplier = other / 100
		}
		return
	}
	found := 0.0
	for _, re := range []*regexp.Regexp{rePctDamage, rePctDealt, reCJKDamage} {
		if found == 0 {
			found = damageAmount(re, text) / 100
		}
	}
	if found > 0 && found < 0.05 {
		found *= 100
	}
	if times := firstAmount(reTimesDamage, text); times > 0 && !strings.Contains(text, "không được lớn hơn") && !strings.Contains(text, "tối đa là") {
		found = times
	}
	if giant := firstAmount(reGiantStrike, text); giant > 0 {
		found, p.MultiplierChance = giant, 50
	}
	if firstAmount(reLifesteal, text) > 0 && strings.HasPrefix(text, "pet dạng sinh tồn") {
		found = 0
	}
	if found <= 0 {
		return
	}
	p.Multiplier = min(max(found, 0.1), maxPetMultiplier)
	if chance := firstAmount(reMultChance, text); chance > 0 && p.MultiplierChance == 0 {
		p.MultiplierChance = chance
	}
}

func readHealing(p *combat.PetSkillProfile, text string) {
	p.HealCasterMPPct = firstAmount(reCasterMPHeal, text)
	power := firstAmount(reHealPower, text)
	flat := firstAmount(reFlatHealBoth, text)
	restored := firstAmount(reRestoreMP, text)
	switch {
	case p.HealCasterMPPct > 0:
	case power > 10:
		p.Multiplier = power / 100
	case power > 0:
		p.Multiplier = power
	case flat > 0:
		p.HealFlat, p.RestoreMPFlat = flat, flat
	case restored > 0:
		p.RestoreMPPct = restored
	case hasAny(text, "toàn bộ mp", "tất cả mp", "hồi đầy mp"):
		p.RestoreMPPct = 100
	case strings.Contains(text, "hồi phục hp và mp"):
		p.HealTargetMaxPct, p.RestoreMPPct = unstatedRestorePct, unstatedRestorePct
	case strings.HasPrefix(text, "hồi phục mp"):
		p.RestoreMPPct = unstatedRestorePct
	case strings.Contains(text, "toàn bộ sinh mệnh"):
		p.HealTargetMaxPct = 100
	default:
		p.HealTargetMaxPct = firstAmount(reHealHP, text)
	}
}
