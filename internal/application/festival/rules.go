// FIX_86 Part C: rules text builder deriving every number and creature/map name from config and gameData.
package festival

import (
	"fmt"
	"strings"
	"time"

	"mcgame-server/pkg/gametime"
)

func (s *Service) BuildRulesText() string {
	cfg := s.cfg
	start := gametime.InICT(cfg.StartAt).Format("02/01/2027")
	if !cfg.StartAt.IsZero() {
		start = gametime.InICT(cfg.StartAt).Format("02/01/2006")
	}
	dropEnd := gametime.InICT(cfg.DropEndAt.Add(-time.Second)).Format("02/01/2006")
	exchEnd := gametime.InICT(cfg.ExchangeEndAt.Add(-time.Second)).Format("02/01/2006")

	commonPct := formatRatePct(cfg.LetterCommonRate)
	rarePct := formatRatePct(cfg.LetterRareRate)
	candyPct := formatRatePct(cfg.CandyRate)

	var b strings.Builder
	fmt.Fprintf(&b, "Sự kiện Tết (%s - %s):\n", start, dropEnd)
	fmt.Fprintf(&b, "- Từ %s đến hết %s: rơi chữ, rơi kẹo và nhận lì xì.\n", start, dropEnd)
	fmt.Fprintf(&b, "- Sau %s đến hết %s: chỉ còn đổi chữ và nộp kẹo.\n", dropEnd, exchEnd)
	fmt.Fprintf(&b, "1. Lì xì năm mới: nhận %d lần mỗi nhân vật trong cả sự kiện.\n", cfg.LuckyMoneyLimit)
	fmt.Fprintf(&b, "2. Chữ Tết (Mới, Năm, Vui, Vẻ): rơi ở trận gặp quái ngoài map từ cấp %d (Mới/Năm/Vui %s, Vẻ %s mỗi chữ).\n", TetLetterMinLevel, commonPct, rarePct)
	fmt.Fprintf(&b, "   Đổi chữ (%d lần/ngày tính chung): 2 chữ = %d túi, 3 chữ = %d túi, 4 chữ = %d túi.\n", cfg.WordExchangeDailyLimit, cfg.Word2BagCount, cfg.Word3BagCount, cfg.Word4BagCount)
	fmt.Fprintf(&b, "3. Kẹo Ngưu Ngưu: rơi %s từ 8 loại quái ngoài map dưới đây (từ cấp %d, không phân theo cấp người chơi):\n", candyPct, TetCandyMinLevel)
	for _, line := range s.candyCreatureLines() {
		fmt.Fprintf(&b, "   - %s\n", line)
	}
	fmt.Fprintf(&b, "   Nộp %d Kẹo Ngưu Ngưu (%d lần/ngày): nhận 1 Đông Huyền Lệnh Kỳ và EXP (cộng cả pet đang theo).\n", cfg.CandySubmitCost, cfg.CandySubmitDailyLimit)
	b.WriteString("Lưu ý: Chữ và kẹo không rơi trong phụ bản, Thành Phố Chìm hay trận nhiệm vụ.")
	return b.String()
}

func (s *Service) candyCreatureLines() []string {
	lines := make([]string, 0, len(TetCandyCreatureIDs))
	creatureMaps := make(map[int][]string)
	if s.gameData != nil {
		for _, m := range s.gameData.GetAllMaps() {
			if m == nil {
				continue
			}
			for _, mc := range s.gameData.GetMapCreaturesByMapID(int(m.ID)) {
				if mc == nil {
					continue
				}
				cid := int(mc.Cid)
				if !s.cfg.IsCandyCreature(cid) {
					continue
				}
				if m.Name != "" && !containsString(creatureMaps[cid], m.Name) {
					creatureMaps[cid] = append(creatureMaps[cid], m.Name)
				}
			}
		}
	}
	for _, cid := range TetCandyCreatureIDs {
		name := fmt.Sprintf("Quái %d", cid)
		if s.gameData != nil {
			if cr := s.gameData.GetCreature(cid); cr != nil && cr.Name != "" {
				name = cr.Name
			}
		}
		if maps := creatureMaps[cid]; len(maps) > 0 {
			lines = append(lines, fmt.Sprintf("%s (%s)", name, strings.Join(maps, ", ")))
		} else {
			lines = append(lines, name)
		}
	}
	return lines
}

func formatRatePct(rate int) string {
	pct := float64(rate) * 100.0 / float64(TetDropRateDenom)
	if rate%100 == 0 {
		return fmt.Sprintf("%.0f%%", pct)
	}
	return fmt.Sprintf("%.2f%%", pct)
}

func containsString(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}
