// Patterns that read amounts out of the Vietnamese (and a few untranslated Chinese) skill descriptions.
package combat

import (
	"regexp"
	"strconv"
	"strings"
)

const amount = `(\d+(?:[.,]\d+)?)`

var (
	reSpaces        = regexp.MustCompile(`\s+`)
	rePctDamage     = regexp.MustCompile(amount + `\s*% (?:tổng )?(?:lực )?(?:sát thương|sáy thương|tấn công|stvl|stmp|công kích|công vl|công vật lý|công ma pháp|vật lý|pháp công|pháp thuật|ma pháp)`)
	rePctDealt      = regexp.MustCompile(`(?:gây(?: ra)?|tạo(?: ra| thành)?|đạt) (?:sát thương )?(?:vật lý |ma pháp |pháp thuật )?` + amount + `\s*%(?: |$)`)
	reTimesDamage   = regexp.MustCompile(`(?:[x×]\s*` + amount + ` (?:sát thương|tổn thương)|` + amount + ` lần (?:tổn thương|sát thương)|tăng ` + amount + ` lần|bằng ` + amount + ` lần|gây ` + amount + ` sát thương|` + amount + `倍)`)
	reGiantStrike   = regexp.MustCompile(`tăng gấp ` + amount + ` sát thương`)
	reMultChance    = regexp.MustCompile(`(?:xác suất )?` + amount + `\s*% (?:tạo ra|tạo một đòn)|(?:xác suất|tỉ lệ|tỷ lệ) ` + amount + `\s*% (?:tạo ra|tạo một đòn)`)
	reLowHP         = regexp.MustCompile(`hp còn ` + amount + `\s*% sẽ tạo thành ` + amount + `\s*%`)
	reOtherHP       = regexp.MustCompile(`trường hợp khác sẽ tạo (?:thành|ra) ` + amount + `\s*%`)
	reTargetMaxHP   = regexp.MustCompile(amount + `\s*% (?:sát thương giới hạn hp|tổng số hp|hp của (?:mục tiêu|1 số)|hp của đối thủ|điểm hp cho)`)
	reWoundRange    = regexp.MustCompile(`tương đương với ` + amount + `\s*% đến ` + amount + `\s*% lượng hp`)
	reTargetCurHP   = regexp.MustCompile(amount + `\s*% hp hiện tại`)
	reMinDamage     = regexp.MustCompile(`không đủ (\d+)`)
	reTargetDefense = regexp.MustCompile(amount + `\s*% điểm phòng ngự của mục tiêu`)
	reSelfMaxHP     = regexp.MustCompile(amount + `\s*% xác suất gây thêm sát thương bằng ` + amount + `\s*% hp bản thân`)
	reSelfTotalHP   = regexp.MustCompile(`gây ` + amount + `\s*% tổng lượng hp`)
	reTrueDamage    = regexp.MustCompile(amount + `\s*% tỉ lệ tăng ` + amount + `\s*% sát thương thật`)
	reExecute       = regexp.MustCompile(amount + `\s*% (?:tất sát|(?:tỷ lệ|tỉ lệ|xác suất) tiêu diệt)`)
	reLifesteal     = regexp.MustCompile(`(?:(?:lấy|chuyển|hút) ` + amount + `\s*% (?:lực )?sát thương|hp bằng ` + amount + `\s*% lượng sát thương|hấp thu ` + amount + `\s*% hp)`)
	reDrainHP       = regexp.MustCompile(`(?:hút|lấy) ` + amount + `\s*% hp`)
	reDrainMP       = regexp.MustCompile(`(?:hút|hấp thu|mất) ` + amount + `\s*% mp`)
	reSelfHeal      = regexp.MustCompile(`hồi ph(?:ục|ụ) ` + amount + `\s*% (?:giới hạn )?hp`)
	reCasterMPHeal  = regexp.MustCompile(`(?:lượng hồi phục (?:bằng )?` + amount + `\s*% giới hạn mp|chuyển ` + amount + `\s*% giới hạn ma pháp)`)
	reHealHP        = regexp.MustCompile(`(?:hồi phục|phục hồi|khôi phục|hồi|tăng)[^%]*?` + amount + `\s*%(?: (?:hp|giới hạn hp|(?:tổng )?lượng hp)| cho|$|\.)`)
	reCleanse       = regexp.MustCompile(amount + `\s*% (?:tỷ lệ|tỉ lệ|xác suất)? ?(?:giải trừ|xóa)`)
	reRepeat        = regexp.MustCompile(amount + `\s*% cơ hội thi triển kỹ năng lần nữa`)
	reMaxMarks      = regexp.MustCompile(`tối đa (\d+) tầng`)
	reCJKDamage     = regexp.MustCompile(amount + `\s*% ?的?(?:物理|魔法|法术)`)
	reLethal        = regexp.MustCompile(amount + `\s*% (?:xác suất |tỉ lệ |tỷ lệ )?(?:tạo|gây)[^%.]*đòn[^%.]*chí mạng`)
	reKillHeal      = regexp.MustCompile(`(?:gần chết|tiêu diệt được mục tiêu|mục tiêu tử vong)[^%]*?(?:hồi phục|khôi phục)[^%]*?` + amount + `\s*%`)
	reFlatHealBoth  = regexp.MustCompile(`hồi phục (\d+) hp và mp`)
	reRestoreMP     = regexp.MustCompile(`(?:hồi phục|hồi) ` + amount + `\s*% (?:giới hạn )?mp`)
	reHealPower     = regexp.MustCompile(`(?:tăng ` + amount + ` lần|` + amount + `\s*% (?:lượng hồi(?: |$)|sức phục hồi|的恢复力))`)
	reMagicHot      = regexp.MustCompile(`mỗi lượt (?:khôi phục lượng hp )?bằng ` + amount + `\s*% (?:công mp|sức tấn công ma pháp)`)
	reSharedHeal    = regexp.MustCompile(`cuối lượt hồi ` + amount + `\s*% hp`)
)

func cleanSkillText(text string) string {
	return strings.TrimSpace(reSpaces.ReplaceAllString(strings.ReplaceAll(strings.ToLower(text), "%", "% "), " "))
}

func parseAmount(raw string) float64 {
	value, _ := strconv.ParseFloat(strings.ReplaceAll(raw, ",", "."), 64)
	return value
}

func firstAmount(re *regexp.Regexp, text string) float64 {
	match := re.FindStringSubmatch(text)
	for i := 1; i < len(match); i++ {
		if match[i] != "" {
			return parseAmount(match[i])
		}
	}
	return 0
}

func secondAmount(re *regexp.Regexp, text string) (float64, float64) {
	if match := re.FindStringSubmatch(text); len(match) == 3 {
		return parseAmount(match[1]), parseAmount(match[2])
	}
	return 0, 0
}

func damageAmount(re *regexp.Regexp, text string) float64 {
	for _, at := range re.FindAllStringSubmatchIndex(text, -1) {
		before := text[max(at[0]-12, 0):at[0]]
		if strings.Contains(before, "giảm ") {
			continue
		}
		for i := 2; i+1 < len(at); i += 2 {
			if at[i] >= 0 {
				return parseAmount(text[at[i]:at[i+1]])
			}
		}
	}
	return 0
}

func hasAny(text string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}
