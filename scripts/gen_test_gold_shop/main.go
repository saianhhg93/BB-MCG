// Generates supabase/seeds/zz_test_gold_shop.sql with accurate 8-tab classification, excluding NPC/credit shop duplicates while preserving xmlPet and pet gift boxes.
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type itemRow struct {
	id          int
	name        string
	itemType    int
	kind        int
	color       int
	description string
	useType     int
	info        string
}

type legacySlot struct {
	slotID int
	sid    int
	itemID int
}

const (
	sidScroll   = 35
	sidJewel    = 36
	sidTreasure = 65
	sidMaterial = 66
	sidPet      = 67
	sidBook     = 81
	sidDress    = 88
	sidFlyer    = 89
)

var xmlPetIDs = map[int]bool{
	3624: true, 3254: true, 3615: true, 3616: true, 3402: true, 3312: true,
	2815: true, 2789: true, 2516: true, 2262: true, 2128: true, 1532: true,
	2084: true, 1310: true, 3574: true, 4190: true, 5937: true, 6132: true,
	6297: true, 1178: true, 1326: true, 1398: true, 1529: true, 1877: true,
	2019: true, 2085: true,
}

func containsAny(s string, keywords []string) bool {
	for _, kw := range keywords {
		if strings.Contains(s, kw) {
			return true
		}
	}
	return false
}

func isNonPetGiftName(ln string) bool {
	return containsAny(ln, []string{
		"phù văn", "thú cưỡi", "phi hành", "cánh", "thời trang",
		"sách kỹ năng", "yếu quyết", "trang bị", "bảo thạch",
		"nội đơn", "thuốc", "tẩy tủy", "trứng gà",
		"trứng bạch ngân", "trứng hoàng kim", "trứng bạch kim",
		"túi quà mộng mơ", "túi quà sắc cam", "tự chọn 11/11",
		"điểm đấu pet", "tinh linh cầu", "kẹp bắt thú", "huấn luyện",
		"mở rộng túi đựng pet", "thức ăn", "đá thiên phú",
	})
}

func isPetGiftBox(name, desc string, petNames []string) bool {
	ln := strings.ToLower(name)
	ld := strings.ToLower(desc)
	if isNonPetGiftName(ln) {
		return false
	}
	if strings.Contains(ln, "trứng") && !strings.Contains(ln, "cá đuối") && containsAny(ld, []string{"pet", "phẩm chất", "bảo bảo"}) {
		return true
	}
	if strings.Contains(ln, "pet") && containsAny(ln, []string{"túi", "hộp", "rương", "gói", "quà", "chứng nhận"}) {
		return true
	}
	if containsAny(ln, []string{"thần thú", "thú ảo hóa"}) && containsAny(ln, []string{"túi", "hộp", "rương", "gói", "quà"}) && !containsAny(ld, []string{"sách huấn luyện pet", "túi quà mộng mơ"}) {
		return true
	}
	if containsAny(ld, []string{"chứa 1 pet", "chứa pet", "chứa 3 pet", "chứa 4 pet", "chứa 5 pet", "chứa 12 pet", "gồm 12 pet", "nhận được pet", "nhận được 1 pet", "chọn nhận 1 pet", "chọn 1 trong"}) {
		return true
	}
	hasQualitySignal := containsAny(ld, []string{"phẩm chất", "cam", "tím", "xanh dương", "1.3", "1.4", "1.5", "1.63", "1.9", "2.0", "2.3", "2.5", "chứa 1 ", "chứa 3 ", "chứa 12 ", "mở nhận 1 "})
	if hasQualitySignal && containsAny(ln, []string{"túi", "gói", "hộp", "chứng nhận"}) {
		for _, pn := range petNames {
			if strings.Contains(ld, pn) || strings.Contains(ln, pn) {
				return true
			}
		}
	}
	return false
}

func isPetUpgradeOrSpecialSkillItem(id, itemType, useType int, name, info, desc string) bool {
	ln := strings.ToLower(name)
	li := strings.ToLower(info)
	ld := strings.ToLower(desc)

	if strings.Contains(ln, "thú cưỡi") {
		return false
	}
	if id == 1564 || id == 3239 || id == 6831 {
		return true
	}
	if itemType == 550 && useType == 2 {
		return true
	}
	if itemType == 506 || itemType == 507 || itemType == 512 || itemType == 513 || itemType == 521 {
		return true
	}
	petKeywords := []string{
		"tăng trưởng pet", "tư chất", "tẩy tủy", "linh giáp", "nội đơn",
		"thú hồn", "thú thạch", "kỹ năng pet", "đấu pet", "mở rộng túi đựng pet",
		"mở rộng kho đựng pet", "x3 exp pet", "trì độn (pet)", "linh hoạt (pet)",
		"luyện pet", "vạn linh bội", "cà rốt thần kỳ", "bá thể vô song",
		"tuệ nguyên đan", "chìa khóa tiến hóa", "sách kỹ năng pet",
	}
	return containsAny(ln, petKeywords) || containsAny(li, petKeywords) || containsAny(ld, petKeywords)
}

func classifyGoldShopSid(id, itemType, useType int, name, info, desc string, petNames []string) int {
	if isPetUpgradeOrSpecialSkillItem(id, itemType, useType, name, info, desc) {
		return sidPet
	}

	switch itemType {
	case 505:
		return sidBook
	case 506, 507, 521:
		return sidPet
	case 518, 1401, 1402, 1403, 1404:
		return sidFlyer
	case 500, 516, 1400:
		return sidScroll
	case 503, 552:
		return sidJewel
	case 504, 510, 511, 512, 513, 514, 515, 519, 522, 523, 524, 525, 526, 527, 551, 600, 601, 602, 603, 604, 605, 610, 611, 612:
		return sidMaterial
	case 501, 502, 509, 517:
		return sidTreasure
	}

	if itemType == 550 {
		ln := strings.ToLower(name)
		ld := strings.ToLower(desc)

		if strings.Contains(ln, "phù văn") {
			return sidJewel
		}
		if isPetGiftBox(name, desc, petNames) || containsAny(ln, []string{"pet", "trứng", "thú cưng", "nội đơn", "thú hồn", "linh thú", "bảo bảo", "kẹp bắt thú", "tinh linh cầu", "tẩy tủy", "huấn luyện", "khế ước"}) {
			return sidPet
		}
		if containsAny(ln, []string{"cánh", "vũ dực", "lông vũ", "phi hành", "thú cưỡi", "tọa kỵ", "kiếm bay", "chổi bay", "thảm bay", "phi thuyền", "khinh khí cầu", "mô tô", "máy bay", "yên cương"}) {
			return sidFlyer
		}
		if containsAny(ln, []string{"thời trang", "trang phục", "áo ", "mũ ", "bộ đồ", "ngoại trang", "biến thân", "vương miện", "áo choàng", "mặt nạ", "kiểu tóc"}) {
			return sidDress
		}
		if containsAny(ln, []string{"sách kỹ năng", "mật thư", "cấm kỵ", "tuyệt kỹ"}) {
			return sidBook
		}
		if containsAny(ln, []string{"bảo thạch", "thiên phú thạch", "đá thuộc tính", "tụ linh", "hắc diệu thạch", "mệnh hồn", "tinh thạch", "ngọc "}) {
			return sidJewel
		}
		if containsAny(ln, []string{"nguyên liệu", "mảnh ", "tinh hoa", "tinh túy", "hồn thạch", "đá cường hóa", "thăng tinh", "khoáng", "thảo", "bụi ", "túi quà gỗ", "túi quà ngọc", "túi quà vải", "túi quà pha lê"}) {
			return sidMaterial
		}
		if containsAny(ln, []string{"thẻ ", "quyển", "bí kíp", "công thức", "bản vẽ", "phù "}) || containsAny(ld, []string{"bí kíp", "công thức"}) {
			return sidScroll
		}
	}

	return sidTreasure
}

func loadLegacyActiveSlots(path string) (map[int]legacySlot, error) {
	keptByItem := make(map[int]legacySlot)
	if strings.TrimSpace(path) == "" {
		return keptByItem, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}
		slotID, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		sid, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		itemID, err3 := strconv.Atoi(strings.TrimSpace(parts[2]))
		if err1 != nil || err2 != nil || err3 != nil || slotID <= 0 || itemID <= 0 {
			continue
		}
		if prev, exists := keptByItem[itemID]; !exists || slotID < prev.slotID {
			keptByItem[itemID] = legacySlot{slotID: slotID, sid: sid, itemID: itemID}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return keptByItem, nil
}

func loadExcludeIDs(path string) (map[int]bool, error) {
	excluded := make(map[int]bool)
	if strings.TrimSpace(path) == "" {
		return excluded, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err == nil && id > 0 {
			excluded[id] = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return excluded, nil
}

func loadPetNames(path string) ([]string, error) {
	defaults := []string{
		"thỏ baby", "momo", "nhím xanh", "kim hổ", "hoàng tử thiên sứ",
		"công chúa ác ma", "kỳ kỳ", "hắc nhân mã", "đại thánh chí tôn",
		"võ sĩ shiba", "burin", "jery", "camy", "loni", "pony", "nấm điện",
		"linh long", "tiểu linh long", "dứa mật", "dê con", "kim ngưu",
		"y tá mm", "lôi lân ảnh", "kim lan tinh trạch", "bạch hổ cuồng nộ",
		"huyền minh linh vũ", "long tiểu thanh", "kim tước", "moltres",
		"bạo liệt long", "hỏa cơ giáp", "thợ săn eskimos", "bàn thạch long",
		"bàng thạch long", "ma thạch tượng", "bách biến chí tôn", "nai xanh",
		"nấm yêu", "tinh linh hộ thú", "tiểu lương tử", "thiên sứ mít ướt",
		"ác ma quấy phá", "hổ bì dương", "đinh long", "thần long viễn cổ",
		"huyền minh linh võ", "bạch hổ",
	}
	seen := make(map[string]bool, len(defaults))
	names := make([]string, 0, len(defaults))
	for _, d := range defaults {
		if !seen[d] {
			seen[d] = true
			names = append(names, d)
		}
	}
	if strings.TrimSpace(path) == "" {
		return names, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		n := strings.ToLower(strings.TrimSpace(parts[1]))
		if idx := strings.IndexAny(n, "([【"); idx > 0 {
			n = strings.TrimSpace(n[:idx])
		}
		if len([]rune(n)) >= 4 && !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return names, nil
}

func main() {
	outPath := flag.String("out", "supabase/seeds/zz_test_gold_shop.sql", "output SQL seed path")
	existingPath := flag.String("existing", "", "optional TSV path of active legacy slots (slot_id, sid, item_id)")
	excludePath := flag.String("exclude", "", "optional path of item IDs to exclude (NPC/credit shops)")
	includePath := flag.String("include", "", "optional path of item IDs to force-include even if type=508 or in exclude")
	creaturesPath := flag.String("creatures", "", "optional TSV path of playable pet names (id, name)")
	flag.Parse()

	keptByItem, err := loadLegacyActiveSlots(*existingPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load existing slots: %v\n", err)
		os.Exit(1)
	}
	excludeIDs, err := loadExcludeIDs(*excludePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load exclude ids: %v\n", err)
		os.Exit(1)
	}
	forceIncludeIDs, err := loadExcludeIDs(*includePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load include ids: %v\n", err)
		os.Exit(1)
	}
	petNames, err := loadPetNames(*creaturesPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load creatures: %v\n", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 2*1024*1024)

	var items []itemRow
	excludedCount := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 5 {
			continue
		}
		id, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		itemType, err2 := strconv.Atoi(strings.TrimSpace(parts[2]))
		kind, err3 := strconv.Atoi(strings.TrimSpace(parts[3]))
		color, err4 := strconv.Atoi(strings.TrimSpace(parts[4]))
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			continue
		}
		name := strings.TrimSpace(parts[1])
		desc := ""
		if len(parts) >= 6 {
			desc = strings.TrimSpace(parts[5])
		}
		useType := 0
		if len(parts) >= 7 {
			useType, _ = strconv.Atoi(strings.TrimSpace(parts[6]))
		}
		info := ""
		if len(parts) >= 8 {
			info = strings.TrimSpace(parts[7])
		}
		if id <= 0 || name == "" || (itemType == 508 && !forceIncludeIDs[id]) {
			continue
		}
		protected := forceIncludeIDs[id] || xmlPetIDs[id] || isPetGiftBox(name, desc, petNames) || isPetUpgradeOrSpecialSkillItem(id, itemType, useType, name, info, desc)
		if excludeIDs[id] && !protected {
			excludedCount++
			continue
		}
		items = append(items, itemRow{
			id:          id,
			name:        name,
			itemType:    itemType,
			kind:        kind,
			color:       color,
			description: desc,
			useType:     useType,
			info:        info,
		})
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "scan stdin: %v\n", err)
		os.Exit(1)
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].itemType == items[j].itemType {
			return items[i].id < items[j].id
		}
		return items[i].itemType < items[j].itemType
	})

	type keptUpdate struct {
		slotID int
		sid    int
	}
	var keptUpdates []keptUpdate
	countsBySid := make(map[int]int)
	var newItems []itemRow
	for _, it := range items {
		targetSid := classifyGoldShopSid(it.id, it.itemType, it.useType, it.name, it.info, it.description, petNames)
		if xmlPetIDs[it.id] {
			targetSid = sidPet
		}
		if legacy, ok := keptByItem[it.id]; ok {
			keptUpdates = append(keptUpdates, keptUpdate{slotID: legacy.slotID, sid: targetSid})
			countsBySid[targetSid]++
		} else {
			newItems = append(newItems, it)
		}
	}
	sort.Slice(keptUpdates, func(i, j int) bool {
		return keptUpdates[i].slotID < keptUpdates[j].slotID
	})

	var out bytes.Buffer
	out.WriteString("-- Test Sandbox Gold Shop Seed (auto-generated by scripts/gen_test_gold_shop)\n")
	out.WriteString("BEGIN;\n\n")
	out.WriteString("DELETE FROM data.data_tbl_shop_slot WHERE id >= 2000000;\n")

	if len(keptUpdates) > 0 {
		out.WriteString("UPDATE data.data_tbl_shop_slot SET st = 5 WHERE id < 2000000 AND sid IN (35, 36, 65, 66, 67, 81, 88, 89) AND id NOT IN (")
		for i, u := range keptUpdates {
			if i > 0 {
				out.WriteString(", ")
			}
			fmt.Fprintf(&out, "%d", u.slotID)
		}
		out.WriteString(");\n\n")

		for _, u := range keptUpdates {
			fmt.Fprintf(&out, "UPDATE data.data_tbl_shop_slot SET sid = %d, gold = 1, money = 0, point = 0, price_all = NULL, gt = 1, sale = 0, amount = -1, st = 0, p_type1 = 0, p_num1 = 0, p_type2 = 0, p_num2 = 0 WHERE id = %d;\n", u.sid, u.slotID)
		}
		out.WriteString("\n")
	} else {
		out.WriteString("UPDATE data.data_tbl_shop_slot SET st = 5 WHERE id < 2000000 AND sid IN (35, 36, 65, 66, 67, 81, 88, 89);\n\n")
	}

	posBySid := make(map[int]int)
	for _, sid := range []int{sidScroll, sidJewel, sidTreasure, sidMaterial, sidPet, sidBook, sidDress, sidFlyer} {
		posBySid[sid] = 100
	}

	const batchSize = 500
	slotID := 2000001
	for start := 0; start < len(newItems); start += batchSize {
		end := start + batchSize
		if end > len(newItems) {
			end = len(newItems)
		}
		out.WriteString("INSERT INTO data.data_tbl_shop_slot (id, sid, item_id, type, gold, money, point, price_all, gt, sale, amount, quality, r, position, st, p_type1, p_num1, p_type2, p_num2) VALUES\n")
		for i := start; i < end; i++ {
			it := newItems[i]
			sid := classifyGoldShopSid(it.id, it.itemType, it.useType, it.name, it.info, it.description, petNames)
			if xmlPetIDs[it.id] {
				sid = sidPet
			}
			posBySid[sid]++
			countsBySid[sid]++
			quality := 0
			if it.color > 0 {
				quality = it.color * 5
			}
			sep := ","
			if i == end-1 {
				sep = ""
			}
			fmt.Fprintf(&out, "  (%d, %d, %d, 29, 1, 0, 0, NULL, 1, 0, -1, %d, 1, %d, 0, 0, 0, 0, 0)%s\n",
				slotID, sid, it.id, quality, posBySid[sid], sep)
			slotID++
		}
		out.WriteString("ON CONFLICT (id) DO UPDATE SET\n")
		out.WriteString("  sid = EXCLUDED.sid,\n")
		out.WriteString("  item_id = EXCLUDED.item_id,\n")
		out.WriteString("  type = EXCLUDED.type,\n")
		out.WriteString("  gold = EXCLUDED.gold,\n")
		out.WriteString("  money = EXCLUDED.money,\n")
		out.WriteString("  point = EXCLUDED.point,\n")
		out.WriteString("  price_all = EXCLUDED.price_all,\n")
		out.WriteString("  gt = EXCLUDED.gt,\n")
		out.WriteString("  sale = EXCLUDED.sale,\n")
		out.WriteString("  amount = EXCLUDED.amount,\n")
		out.WriteString("  quality = EXCLUDED.quality,\n")
		out.WriteString("  r = EXCLUDED.r,\n")
		out.WriteString("  position = EXCLUDED.position,\n")
		out.WriteString("  st = EXCLUDED.st,\n")
		out.WriteString("  p_type1 = EXCLUDED.p_type1,\n")
		out.WriteString("  p_num1 = EXCLUDED.p_num1,\n")
		out.WriteString("  p_type2 = EXCLUDED.p_type2,\n")
		out.WriteString("  p_num2 = EXCLUDED.p_num2;\n\n")
	}

	out.WriteString("COMMIT;\n")

	if err := os.WriteFile(*outPath, out.Bytes(), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", *outPath, err)
		os.Exit(1)
	}

	fmt.Printf("Generated %d test gold shop slots (%d kept legacy, %d new, %d excluded NPC/credit) into %s\n",
		len(items), len(keptUpdates), len(newItems), excludedCount, *outPath)
	sids := []int{sidScroll, sidJewel, sidTreasure, sidMaterial, sidPet, sidBook, sidDress, sidFlyer}
	for _, sid := range sids {
		fmt.Printf("  sid=%d: %d items\n", sid, countsBySid[sid])
	}
}
