// Turns a row of data_tbl_buff into the BuffSpec the battle runs. The state column decides control effects and the prop
// columns decide numbers; rows without props state their numbers in the description only.
package combat

import (
	"regexp"
	"strings"

	"mcgame-server/internal/application/combat/effectmap"
	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

const (
	buffStateTaunt     = 110
	flashMissingBuffLo = 3441
	flashMissingBuffHi = 3999
	unstatedHealPct    = 5
	unstatedHarmPct    = 10
	shieldHitCount     = 3
	guardOwnerSharePct = 50
	unstatedGuardPct   = 30
	rankedBase         = 30
	rankedPerLevel     = 10
	rankedPerTier      = 5
)

var (
	reTickPct        = regexp.MustCompile(`(giảm|mất|gây|hồi phục|phục hồi|khôi phục|hồi)[^%\d]*?` + amount + `\s*% ?([^,.;]*)`)
	reTickFlat       = regexp.MustCompile(`(giảm|mất|hồi phục|phục hồi|hồi) ` + amount + ` (?:điểm )?(hp|mp|ma pháp)`)
	reTickMagic      = regexp.MustCompile(`gây ` + amount + ` (?:lần )?sát thương (?:ma pháp|độc)`)
	reTickAttack     = regexp.MustCompile(`mỗi lượt bằng ` + amount + ` x công mp`)
	reSpirit         = regexp.MustCompile(amount + `\s*% điểm thần`)
	reCleansePerTurn = regexp.MustCompile(`tỉ lệ thành công ` + amount + `\s*%`)
	reReflect        = regexp.MustCompile(`(?:phản|chuyển)`)
)

var randomBuffWords = []struct {
	word string
	id   int
}{
	{"choáng váng", 14}, {"trúng độc", 151}, {"suy nhược", 172}, {"hôn mê", 16}, {"trầm mặc", 2783}, {"thạch hóa", 299},
}

func petSkillBuffs(manager *gamedata.Manager, tpl *gamedatamodels.SkillTemplate, text string) ([]*combat.BuffSpec, bool) {
	if manager == nil {
		return nil, false
	}
	var specs []*combat.BuffSpec
	add := func(id int) {
		if row := manager.GetBuff(id); row != nil && id > 0 {
			specs = append(specs, buildBuffSpec(row, int(tpl.Level)))
		}
	}
	if int(tpl.BuffID) == gamedataRandomBuff {
		for _, option := range randomBuffWords {
			if strings.Contains(text, option.word) {
				add(option.id)
			}
		}
		return specs, true
	}
	if strings.Contains(text, "nhận buff châu quang bảo khí") {
		add(80097 + min(max(int(tpl.Level), 1), 3))
		return specs, false
	}
	add(int(tpl.BuffID))
	if shared := firstAmount(reSharedHeal, text); shared > 0 {
		for _, spec := range specs {
			spec.TickMaxHPPct = shared
		}
	}
	if hot := firstAmount(reMagicHot, text); hot > 0 && len(specs) > 0 {
		specs[0].TickMagicMult = hot / 100
	}
	if int(tpl.Type) == gamedataTypeDefender && len(specs) == 0 {
		specs = append(specs, guardOwnerSpec(tpl))
	}
	if chance := cleansePerTurn(text); chance > 0 && len(specs) > 0 {
		specs[0].CleansePerTurn, specs[0].Harmful = chance, false
	}
	return specs, false
}

func describedBuff(tpl *gamedatamodels.SkillTemplate) []*combat.BuffSpec {
	spec := buildBuffSpec(&gamedatamodels.BuffTemplate{Name: tpl.Name, Description: tpl.Description}, int(tpl.Level))
	spec.ID, spec.HasIcon = -int(tpl.ID), false
	if hasAny(cleanSkillText(tpl.Description), "miễn sát thương vật lý", "hấp thụ tấn công vật lí") {
		spec.CutPct, spec.Props, spec.Harmful = unstatedGuardPct, nil, false
	}
	if !spec.Harmful && !spec.Helpful() {
		return nil
	}
	return []*combat.BuffSpec{spec}
}

func cleansePerTurn(text string) float64 {
	if !hasAny(text, "mỗi lượt giải trừ", "mỗi lượt tự động giải trừ") {
		return 0
	}
	if chance := firstAmount(reCleansePerTurn, text); chance > 0 {
		return chance
	}
	return 100
}

func buildBuffSpec(row *gamedatamodels.BuffTemplate, level int) *combat.BuffSpec {
	text := cleanSkillText(row.Description)
	spec := &combat.BuffSpec{
		ID: int(row.ID), Name: strings.TrimSpace(row.Name), Percent: int(row.PercentFlag) == 1,
		HasIcon: clientsKnowBuff(int(row.ID)),
	}
	readBuffState(spec, row, text)
	ids := []float64{row.Prop1, row.Prop2, row.Prop3, row.Prop4, row.Prop5, row.Prop6}
	values := []float64{row.PropNum1, row.PropNum2, row.PropNum3, row.PropNum4, row.PropNum5, row.PropNum6}
	control := spec.Status != combat.StatusNormal
	for i, id := range ids {
		if id > 0 && values[i] != 0 && !control {
			spec.Props = append(spec.Props, combat.BuffProp{ID: int(id), Value: values[i]})
		}
	}
	readBuffTicks(spec, text)
	readBuffGuards(spec, row, text)
	if !control && len(spec.Props) == 0 && !spec.Taunt && !spec.Mark && !spec.HasTick() && !spec.HasGuard() {
		spec.Props, spec.Percent = rankedProps(propsFromText(text), text, level, enhancementTier(spec.Name)), true
	}
	if strings.Contains(text, "1 lượng hp nhất định") && spec.Status == combat.StatusNormal && strings.Contains(text, "phòng") || strings.HasSuffix(strings.Trim(strings.ToLower(row.Name), "ㄨ∮★◆ "), "tự nhiên thuẫn") {
		readNatureShield(spec, text, level)
	}
	spec.Harmful = harmfulBuff(spec)
	spec.TickEffID = effectmap.TickEffect(spec.ID, int(spec.Status))
	return spec
}

func clientsKnowBuff(id int) bool {
	return id > 0 && (id < flashMissingBuffLo || id > flashMissingBuffHi)
}

func readBuffState(spec *combat.BuffSpec, row *gamedatamodels.BuffTemplate, text string) {
	switch int(row.State) {
	case 10:
		spec.Status = combat.StatusDizzy
	case 20:
		spec.Status = combat.StatusConfusion
	case 30:
		spec.Status = combat.StatusSleep
	case 40:
		spec.Status = combat.StatusPoison
	case 70, 100:
		spec.Status = combat.StatusStone
	case 80:
		spec.Status = combat.StatusSilence
	case 90:
		spec.Status = combat.StatusRebellion
	case buffStateTaunt:
		spec.Taunt = true
	}
	if spec.Status == combat.StatusNormal && strings.Contains(text, "không thể thi triển kỹ năng") && !strings.Contains(text, "khi tấn công") {
		spec.Status = combat.StatusSilence
	}
	if spec.Status == combat.StatusNormal && !strings.HasPrefix(text, "khi tấn công") && hasAny(text, "trúng độc", "sát thương độc") {
		spec.Status = combat.StatusPoison
	}
	spec.NoHeal = strings.Contains(text, "trị liệu đều bị vô hiệu")
	spec.Mark = strings.Contains(strings.ToLower(row.Name), "khắc ấn linh hồn")
	spec.CleansePerTurn = cleansePerTurn(text)
}

func readsAsTick(text string) bool {
	return hasAny(text, "hp", "mp", "sinh mệnh", "điểm ma pháp")
}

func readBuffTicks(spec *combat.BuffSpec, text string) {
	if attack := firstAmount(reTickAttack, text); attack > 0 || strings.Contains(text, "mỗi lượt bằng công mp") {
		spec.TickMagicMult = -max(attack, 1)
		return
	}
	if spirit := firstAmount(reSpirit, text); spirit > 0 {
		spec.TickSpiritMult = -spirit / 100
		return
	}
	if magic := firstAmount(reTickMagic, text); magic > 0 {
		spec.TickMagicMult = -magic
		return
	}
	if !hasAny(text, "mỗi lượt", "liên tục", "sau mỗi", "sau khi đánh") && spec.Status != combat.StatusPoison {
		return
	}
	if match := reTickFlat.FindStringSubmatch(text); match != nil {
		value := tickSign(match[1]) * parseAmount(match[2])
		if match[3] == "hp" {
			spec.TickHP = value
		} else {
			spec.TickMP = value
		}
		return
	}
	if match := reTickPct.FindStringSubmatch(text); match != nil && readsAsTick(match[3]) {
		value, unit := tickSign(match[1])*parseAmount(match[2]), match[3]
		current := hasAny(unit, "hiện tại", "hiện có", "trước mắt", "đang có")
		switch {
		case hasAny(unit, "mp", "giới hạn ma pháp") && current:
			spec.TickCurMPPct = value
		case hasAny(unit, "mp", "giới hạn ma pháp"):
			spec.TickMaxMPPct = value
		case current:
			spec.TickCurHPPct = value
		default:
			spec.TickMaxHPPct = value
		}
		return
	}
	if strings.Contains(text, "tổng sát thương gần nhất") {
		spec.TickMagicMult = -firstAmount(regexp.MustCompile(amount+`\s*%`), text) / 100
	} else if spec.Status == combat.StatusPoison {
		spec.TickMaxHPPct = -unstatedHarmPct
	}
}

func tickSign(verb string) float64 {
	if hasAny(verb, "phục", "hồi") {
		return 1
	}
	return -1
}

func readBuffGuards(spec *combat.BuffSpec, row *gamedatamodels.BuffTemplate, text string) {
	power := row.EffectNum
	if power <= 0 || power > 10000 {
		power = 0
	}
	magic := strings.Contains(text, "ma pháp") || strings.Contains(text, "pháp thuật")
	physical := hasAny(text, "vật lý", "sát thương vl")
	switch {
	case strings.Contains(text, "vô địch"):
		spec.CutPct = 100
	case strings.Contains(text, "chia sẻ sát thương"):
		spec.SharePct = max(power, 50)
	case hasAny(text, "hào quang ngăn chặn", "triệt tiêu 3 lần", "thương tổn của 3 lần"):
		spec.ShieldHits, spec.ShieldMPPct = shieldHitCount, power
	case strings.Contains(text, "phục hồi lượng"), strings.Contains(text, "hp phục hồi lượng"):
		spec.MagicHealMPPct = power
	case hasAny(text, "hấp thu tất cả", "hút hết tất cả"):
		spec.AbsorbMagic, spec.AbsorbPhysical = magic, physical
	case strings.Contains(text, "miễn dịch một lượng sát thương"), strings.Contains(text, "miễn giảm 1 phần sát thương"):
		spec.CutPct = min(max(power, 20), 75)
		spec.ReflectPhysical, spec.ReflectMagic = spec.CutPct, spec.CutPct
	case strings.Contains(text, "sát thương cuối khi bị tấn công"):
		spec.CutPct = power
	case reReflect.MatchString(text) && hasAny(text, "phản xạ", "phản xa", "phản hồi", "phản đòn"):
		share := max(min(power, 200), 0)
		if stated := firstAmount(rePctDamage, text); stated > 0 {
			share = stated
		}
		if share == 0 {
			share = 100
		}
		if physical || !magic {
			spec.ReflectPhysical = share
		}
		if magic || !physical {
			spec.ReflectMagic = share
		}
	}
}

func readNatureShield(spec *combat.BuffSpec, text string, level int) {
	tier := enhancementTier(spec.Name)
	spec.TickMaxHPPct = float64(unstatedHealPct + 2*tier)
	defense := firstAmount(regexp.MustCompile(`tăng (\d{3,})`), text)
	if defense == 0 {
		defense = float64(1000*max(level, 1) + 1000*tier)
	}
	spec.Percent = false
	spec.Props = []combat.BuffProp{{ID: 6, Value: defense}}
	if tier == 2 {
		spec.Props = append(spec.Props, combat.BuffProp{ID: 7, Value: defense})
	}
}

func harmfulBuff(spec *combat.BuffSpec) bool {
	if spec.Status != combat.StatusNormal || spec.Taunt || spec.NoHeal || spec.Mark {
		return true
	}
	total := 0.0
	for _, prop := range spec.Props {
		total += prop.Value
	}
	if total != 0 {
		return total < 0
	}
	return spec.TickHP+spec.TickMaxHPPct+spec.TickCurHPPct+spec.TickAttackMult+spec.TickMagicMult+spec.TickSpiritMult+spec.TickMP+spec.TickMaxMPPct+spec.TickCurMPPct < 0
}

func guardOwnerSpec(tpl *gamedatamodels.SkillTemplate) *combat.BuffSpec {
	return &combat.BuffSpec{
		ID: -int(tpl.ID), Name: strings.TrimSpace(tpl.Name), SharePct: guardOwnerSharePct + 10*float64(enhancementTier(tpl.Name)),
	}
}
