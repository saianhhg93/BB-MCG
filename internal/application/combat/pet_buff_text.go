// Reads the stat changes of buffs whose rows leave the prop columns empty.
//
// "Tăng N% x, giảm M% y" gives the numbers directly. Otherwise each clause gives a direction and an intensity word
// (cao, rất cao, cực cao, tối đa). The translated words do not rise with the level of enhanced buffs, so those take 30
// plus 10 per level and 5 per enhancement. "Sát thương nhận" is the damage the holder receives, so it lowers its reductions.
package combat

import (
	"regexp"
	"strings"

	"mcgame-server/internal/domain/combat"
)

var (
	reBuffPct        = regexp.MustCompile(`(tăng|giảm)[^%\d]*?` + amount + `\s*%? ?(?:điểm )?([^,.;:]*)`)
	reWordThenAmount = regexp.MustCompile(`([^,.;:]*?) (tăng|giảm) ` + amount + `\s*%`)
	reMoreDamage     = regexp.MustCompile(`nhận thêm ` + amount + `\s*%`)
)

var exposureLevels = []struct {
	word  string
	value float64
}{
	{"hoàn toàn sát thương", 60}, {"rất nhiều sát thương", 55}, {"nhiều sát thương", 50}, {"sát thương nhận", 50},
}

func propsFromText(text string) []combat.BuffProp {
	if props := exposureProps(text); props != nil {
		return props
	}
	var props []combat.BuffProp
	for _, match := range reWordThenAmount.FindAllStringSubmatch(text, -1) {
		props = appendWordProps(props, match[1], signedAmount(match[2], match[3], match[1]))
	}
	for _, match := range reBuffPct.FindAllStringSubmatch(text, -1) {
		if hasAny(match[3], "lượt", "lần") && len(match[3]) < 12 || len(props) > 0 && match[3] == "" {
			continue
		}
		props = appendWordProps(props, match[3], signedAmount(match[1], match[2], match[3]))
	}
	if len(props) == 0 {
		return propsFromIntensity(text)
	}
	return props
}

func exposureProps(text string) []combat.BuffProp {
	value := firstAmount(reMoreDamage, text)
	for _, level := range exposureLevels {
		if value == 0 && strings.Contains(text, level.word) {
			value = level.value
		}
	}
	if value == 0 {
		return nil
	}
	props := []combat.BuffProp{{ID: 15, Value: -value}, {ID: 16, Value: -value}}
	if strings.Contains(text, "đánh trúng mục tiêu") {
		props = append(props, combat.BuffProp{ID: 9, Value: -value})
	}
	return props
}

func signedAmount(verb, raw, clause string) float64 {
	if verb == "giảm" && !strings.HasPrefix(strings.TrimSpace(clause), "miễn giảm") {
		return -parseAmount(raw)
	}
	return parseAmount(raw)
}

func propsFromIntensity(text string) []combat.BuffProp {
	var props []combat.BuffProp
	sign, value := 0.0, 15.0
	for _, clause := range strings.Split(text, ",") {
		plain := strings.ReplaceAll(clause, "miễn giảm", "miễn")
		raised, lowered := strings.Contains(plain, "tăng"), strings.Contains(plain, "giảm")
		if raised {
			sign = 1
		} else if lowered {
			sign = -1
		}
		if raised || lowered {
			for _, step := range buffIntensity {
				if strings.Contains(plain, step.word) {
					value = step.value
					break
				}
			}
		}
		if sign != 0 {
			props = appendWordProps(props, clause, sign*value)
		}
	}
	return props
}

func rankedProps(props []combat.BuffProp, text string, level, tier int) []combat.BuffProp {
	if tier == 0 || strings.ContainsAny(text, "0123456789") {
		return props
	}
	for i := range props {
		if props[i].Value > 0 {
			props[i].Value = float64(rankedBase + rankedPerLevel*(max(level, 1)-1) + rankedPerTier*tier)
		}
	}
	return props
}

func appendWordProps(props []combat.BuffProp, clause string, value float64) []combat.BuffProp {
	for _, entry := range buffWordProps {
		if !hasAny(clause, entry.words...) {
			continue
		}
		for _, id := range entry.props {
			props = append(props, combat.BuffProp{ID: id, Value: value})
		}
		for _, word := range entry.words {
			clause = strings.ReplaceAll(clause, word+" sát thương", "")
			clause = strings.ReplaceAll(clause, word, "")
		}
	}
	return props
}

var buffWordProps = []struct {
	words []string
	props []int
}{
	{[]string{"miễn giảm sát thương vl", "miễn giảm vật lý:"}, []int{15}},
	{[]string{"miễn giảm sát thương mp"}, []int{16}},
	{[]string{"miễn giảm", "miễn sát thương", "miễn vật lý"}, []int{15, 16}},
	{[]string{"kháng debuff", "kháng tính"}, []int{58}},
	{[]string{"tốc độ"}, []int{11}},
	{[]string{"né tránh"}, []int{9}},
	{[]string{"chính xác"}, []int{8}},
	{[]string{"bạo kích"}, []int{13}},
	{[]string{"liên kích"}, []int{12}},
	{[]string{"phòng ngự vật lý ma pháp", "phòng ngự vật lý và ma pháp"}, []int{6, 7}},
	{[]string{"phòng vl", "phòng ngự vật lý", "phòng thủ vật lý"}, []int{6}},
	{[]string{"phòng mp", "phòng ngự ma pháp"}, []int{7}},
	{[]string{"phòng ngự", "phòng thủ"}, []int{6, 7}},
	{[]string{"tấn công", "công kích", "tất cả sát thương", "sát thương mục tiêu"}, []int{4, 5}},
}

var buffIntensity = []struct {
	word  string
	value float64
}{
	{"cao tối đa", 50}, {"cực đại", 50}, {"cực cao", 40}, {"cực mạnh", 40}, {"rất cao", 30}, {"rất mạnh", 30}, {"cao", 20}, {"mạnh", 20}, {"", 15},
}
