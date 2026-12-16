package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type itemEntry struct {
	id       int
	name     string
	itemType int
	useType  int
	color    int
	desc     string
}

type equiptEntry struct {
	id       int
	name     string
	itemType int
	color    int
}

type planEntry struct {
	st string
	ti int
	ii int
	n  int
	r  float64
}

type titleEntry struct {
	id   int
	name string
}

type awardRow struct {
	itemID     int
	awardID    int
	awardType  int
	count      int
	rate       int
	guaranteed bool
}

var (
	countSuffixPattern = regexp.MustCompile(`\*(\d+)\b`)
	countPrefixPattern = regexp.MustCompile(`(?:mở nhận|nhận được|nhận|chứa|gồm)\s*:?\s*(\d+)\s+`)
	parenAmountPattern = regexp.MustCompile(`\((\d+)\s*(vạn|triệu|kim phiếu|vàng|bạc)?\)`)
)

func containsAny(s string, keywords []string) bool {
	for _, kw := range keywords {
		if strings.Contains(s, kw) {
			return true
		}
	}
	return false
}

func isChooseOneBox(it itemEntry) bool {
	if it.id == 6050 {
		return true
	}
	ln := strings.ToLower(it.name)
	ld := strings.ToLower(it.desc)
	if containsAny(ld, []string{"ngẫu nhiên", "xác suất", "có cơ hội"}) {
		return false
	}
	nameChoose := (strings.Contains(ln, "tự chọn") || strings.Contains(ln, "chọn ")) && !strings.Contains(ln, "chọn lọc")
	if strings.Contains(it.desc, "*") && !nameChoose && containsAny(ld, []string{"mở nhận", "mở túi nhận", "mở có thể nhận"}) {
		return false
	}
	if nameChoose {
		return true
	}
	return containsAny(ld, []string{"chọn nhận", "tự chọn", "1 trong", "mở chọn", "chọn 1", "có thể chọn"})
}

func isGiftBoxCandidate(it itemEntry) bool {
	if it.useType != 1 {
		return false
	}
	if it.itemType != 508 && it.itemType != 509 && it.itemType != 550 {
		return false
	}
	if isChooseOneBox(it) {
		return false
	}
	ln := strings.ToLower(it.name)
	ld := strings.ToLower(it.desc)

	if containsAny(ln, []string{
		"chứng nhận", "thẻ ly hôn", "thẻ hối cải", "bó hoa", "tiên hoa",
		"chìa khóa", "thẻ người tuyết", "mảnh vỡ",
	}) || strings.HasPrefix(ln, "ma tâm (") {
		return false
	}

	if containsAny(ln, []string{
		"túi", "gói", "hộp", "rương", "lễ bao", "bảo rương", "bộ quà",
		"vip", "trứng", "mô hình", "huy chương", "hoàng kim lễ",
		"ngân phiếu lễ", "bạch ngân lễ", "chocolate", "thời trang", "mảnh dũng khí",
	}) {
		return true
	}
	if containsAny(ld, []string{"mở túi", "mở nhận", "túi quà", "chứa nhiều phần quà", "ngẫu nhiên nhận"}) {
		return true
	}
	return false
}

func isPetBoxCandidate(it itemEntry, petNames []string) bool {
	ln := strings.ToLower(it.name)
	ld := strings.ToLower(it.desc)
	if containsAny(ln, []string{
		"nội đơn", "linh giáp", "thú thạch", "tăng trưởng pet", "tiến hóa",
		"yếu quyết", "kỹ năng pet", "điểm đấu pet", "thú cưỡi", "mộng mơ",
		"thời trang", "huy chương", "vip", "bảo vật", "dược thủy",
	}) {
		return false
	}
	if strings.Contains(ln, "trứng") && containsAny(ld, []string{"pet", "phẩm chất", "bảo bảo"}) {
		return true
	}
	if strings.Contains(ln, "pet") && containsAny(ln, []string{"túi", "hộp", "rương", "gói", "quà"}) {
		return true
	}
	if containsAny(ld, []string{"chứa 1 pet", "chứa pet", "chứa 3 pet", "chứa 4 pet", "chứa 5 pet", "chứa 12 pet", "nhận được pet", "nhận được 1 pet"}) {
		return true
	}
	if containsAny(ld, []string{"phẩm chất", "chứa 1 ", "chứa 3 "}) {
		for _, pn := range petNames {
			if strings.Contains(ld, pn) || strings.Contains(ln, pn) {
				return true
			}
		}
	}
	return false
}

func parseCurrencyOrExpBox(it itemEntry) []awardRow {
	ln := strings.ToLower(it.name)
	if it.id == 5353 || strings.Contains(strings.ToLower(it.desc), "dũng khí thạch") {
		return []awardRow{{itemID: it.id, awardID: 229, awardType: 35, count: 50, rate: 100, guaranteed: true}}
	}
	if !containsAny(ln, []string{"hoàng kim lễ", "ngân phiếu lễ", "bạch ngân lễ", "túi tiền", "bảo rương kinh nghiệm"}) {
		return nil
	}
	mult := 1
	if strings.Contains(ln, "vạn") {
		mult = 10000
	} else if strings.Contains(ln, "triệu") {
		mult = 1000000
	}
	amt := 0
	if m := parenAmountPattern.FindStringSubmatch(ln); len(m) >= 2 {
		if parsed, err := strconv.Atoi(m[1]); err == nil && parsed > 0 {
			amt = parsed * mult
		}
	}
	if strings.Contains(ln, "bảo rương kinh nghiệm") {
		if amt <= 0 {
			amt = 1000000
		}
		return []awardRow{{itemID: it.id, awardID: 0, awardType: 31, count: amt, rate: 100, guaranteed: true}}
	}
	if strings.Contains(ln, "bạch ngân lễ") || strings.Contains(ln, "túi tiền") {
		if amt <= 0 {
			amt = 50000
		}
		return []awardRow{{itemID: it.id, awardID: 0, awardType: 30, count: amt, rate: 100, guaranteed: true}}
	}
	if amt <= 0 {
		if strings.Contains(ln, "cực đại") {
			amt = 1000
		} else if strings.Contains(ln, "lớn") {
			amt = 500
		} else {
			amt = 100
		}
	}
	return []awardRow{{itemID: it.id, awardID: 1, awardType: 30, count: amt, rate: 100, guaranteed: true}}
}

func parseExplicitAwards(box itemEntry, sortedByNameLen []itemEntry) []awardRow {
	desc := box.desc
	if strings.TrimSpace(desc) == "" {
		return nil
	}
	ld := strings.ToLower(desc)
	if !containsAny(ld, []string{"mở nhận", "mở có thể nhận", "mở túi nhận", "nhận:", "chứa ", "ngẫu nhiên nhận", "xác suất nhận", "có cơ hội nhận", "*"}) {
		return nil
	}
	isRandom := containsAny(ld, []string{"ngẫu nhiên", "xác suất", "có cơ hội"})

	var rows []awardRow
	seen := make(map[int]bool)
	remaining := ld

	for _, cand := range sortedByNameLen {
		if cand.id == box.id || len([]rune(cand.name)) < 6 {
			continue
		}
		lc := strings.ToLower(cand.name)
		idx := strings.Index(remaining, lc)
		if idx < 0 || seen[cand.id] {
			continue
		}

		count := 1
		after := ld[idx+len(lc):]
		if m := countSuffixPattern.FindStringSubmatch(after); len(m) >= 2 && strings.HasPrefix(strings.TrimSpace(after), "*") {
			if parsed, err := strconv.Atoi(m[1]); err == nil && parsed > 0 {
				count = parsed
			}
		} else {
			prefixStart := idx - 24
			if prefixStart < 0 {
				prefixStart = 0
			}
			before := ld[prefixStart:idx]
			if m := countPrefixPattern.FindStringSubmatch(before); len(m) >= 2 {
				if parsed, err := strconv.Atoi(m[1]); err == nil && parsed > 0 {
					count = parsed
				}
			}
		}
		if count > 999 {
			count = 999
		}
		remaining = remaining[:idx] + strings.Repeat(" ", len(lc)) + remaining[idx+len(lc):]
		seen[cand.id] = true
		rows = append(rows, awardRow{
			itemID:     box.id,
			awardID:    cand.id,
			awardType:  29,
			count:      count,
			rate:       100,
			guaranteed: !isRandom,
		})
		if len(rows) >= 8 {
			break
		}
	}
	return rows
}

func buildRowsFromPlan(boxID int, plans []planEntry, itemMap map[int]itemEntry, eqMap map[int]equiptEntry) []awardRow {
	var rows []awardRow
	seen := make(map[string]bool)
	for _, p := range plans {
		if p.ti != 29 && p.ti != 19 {
			continue
		}
		if p.ti == 29 {
			if _, ok := itemMap[p.ii]; !ok {
				continue
			}
		} else {
			if _, ok := eqMap[p.ii]; !ok {
				continue
			}
		}
		key := fmt.Sprintf("%d:%d", p.ti, p.ii)
		if seen[key] {
			continue
		}
		seen[key] = true
		rate := int(p.r*10000 + 0.5)
		if rate <= 0 {
			rate = 100
		}
		cnt := p.n
		if cnt <= 0 {
			cnt = 1
		}
		rows = append(rows, awardRow{
			itemID:    boxID,
			awardID:   p.ii,
			awardType: p.ti,
			count:     cnt,
			rate:      rate,
		})
	}
	return rows
}

type itemPools struct {
	yeuQuyetSoCap    []int
	yeuQuyetTrungCap []int
	yeuQuyetCaoCap   []int
	yeuQuyetSieuCap  []int
	yeuQuyetAll      []int
	sachKyNang       []int
	baoThachAll      []int
	baoThachThuong   []int
	daKhang          []int
	noiDon           []int
	tayTuyDan        []int
	thuocPet         []int
	maTamRed         []int
	maTamAll         []int
	longVu           []int
	thoiTrang        []int
	canhEquipt       []int
	congThuc         []int
	consumables      []int
	medals           []int
	flyers           []int
	materials        []int
	equiptHigh       []int
}

func buildItemPools(items []itemEntry, equipts []equiptEntry) itemPools {
	var p itemPools
	for _, it := range items {
		ln := strings.ToLower(it.name)
		isContainer := containsAny(ln, []string{"túi", "rương", "gói", "hộp", "lễ bao", "bảo rương"})
		if it.itemType == 506 {
			p.yeuQuyetAll = append(p.yeuQuyetAll, it.id)
			if strings.Contains(ln, "sơ cấp") {
				p.yeuQuyetSoCap = append(p.yeuQuyetSoCap, it.id)
			} else if strings.Contains(ln, "trung cấp") {
				p.yeuQuyetTrungCap = append(p.yeuQuyetTrungCap, it.id)
			} else if strings.Contains(ln, "siêu cấp") {
				p.yeuQuyetSieuCap = append(p.yeuQuyetSieuCap, it.id)
			} else if strings.Contains(ln, "cao cấp") {
				p.yeuQuyetCaoCap = append(p.yeuQuyetCaoCap, it.id)
			}
		}
		if it.itemType == 505 && len(p.sachKyNang) < 25 {
			p.sachKyNang = append(p.sachKyNang, it.id)
		}
		if it.itemType == 503 {
			if len(p.baoThachAll) < 25 {
				p.baoThachAll = append(p.baoThachAll, it.id)
			}
			if strings.Contains(ln, "thượng hạng") {
				p.baoThachThuong = append(p.baoThachThuong, it.id)
			}
			if containsAny(ln, []string{"nguyệt thạch", "hỗn thạch", "mộng thạch", "tĩnh thạch", "định thạch", "tỉnh thạch"}) {
				p.daKhang = append(p.daKhang, it.id)
			}
		}
		if it.itemType == 507 && !isContainer {
			p.noiDon = append(p.noiDon, it.id)
		}
		if it.itemType != 550 && strings.Contains(ln, "tẩy tủy đan") {
			p.tayTuyDan = append(p.tayTuyDan, it.id)
		}
		if it.itemType == 501 && strings.Contains(ln, "thuốc tăng trưởng pet") {
			p.thuocPet = append(p.thuocPet, it.id)
		}
		if strings.Contains(ln, "ma tâm") && !isContainer {
			if strings.Contains(it.name, "[Đỏ]") && len(p.maTamRed) < 20 {
				p.maTamRed = append(p.maTamRed, it.id)
			} else if len(p.maTamAll) < 20 {
				p.maTamAll = append(p.maTamAll, it.id)
			}
		}
		if strings.Contains(ln, "lông vũ") && !isContainer && len(p.longVu) < 16 {
			p.longVu = append(p.longVu, it.id)
		}
		if strings.HasPrefix(ln, "thời trang") && !isContainer && len(p.thoiTrang) < 20 {
			p.thoiTrang = append(p.thoiTrang, it.id)
		}
		if it.itemType == 516 && len(p.congThuc) < 20 {
			p.congThuc = append(p.congThuc, it.id)
		}
		if (it.itemType == 501 || it.itemType == 502) && !strings.Contains(ln, "pet") && len(p.consumables) < 20 {
			p.consumables = append(p.consumables, it.id)
		}
		if strings.Contains(ln, "huy chương") && !isContainer && len(p.medals) < 16 {
			p.medals = append(p.medals, it.id)
		}
		if (it.itemType == 1401 || it.itemType == 1402 || it.itemType == 1403 || it.itemType == 1404) && !isContainer {
			p.flyers = append(p.flyers, it.id)
		}
		if it.itemType >= 600 && it.itemType <= 612 && !isContainer && len(p.materials) < 20 {
			p.materials = append(p.materials, it.id)
		}
	}
	for _, eq := range equipts {
		ln := strings.ToLower(eq.name)
		if (eq.itemType == 903 || eq.itemType == 1300) && strings.Contains(ln, "cánh") && len(p.canhEquipt) < 16 {
			p.canhEquipt = append(p.canhEquipt, eq.id)
		}
		if eq.itemType < 900 && eq.id >= 1000 && len(p.equiptHigh) < 20 {
			p.equiptHigh = append(p.equiptHigh, eq.id)
		}
	}
	return p
}

func makePoolRows(boxID, awardType int, ids []int, count int) []awardRow {
	rows := make([]awardRow, 0, len(ids))
	for _, id := range ids {
		rows = append(rows, awardRow{
			itemID:    boxID,
			awardID:   id,
			awardType: awardType,
			count:     count,
			rate:      100,
		})
	}
	return rows
}

func buildAccurateThemePool(box itemEntry, pools itemPools, planByST map[string][]planEntry, itemMap map[int]itemEntry, eqMap map[int]equiptEntry) []awardRow {
	ln := strings.ToLower(box.name)
	ld := strings.ToLower(box.desc)
	combined := ln + " " + ld

	switch {
	case box.id == 846:
		if rows := buildRowsFromPlan(box.id, planByST["3-25"], itemMap, eqMap); len(rows) > 0 {
			return rows
		}
	case box.id == 847 || box.id == 4837:
		if rows := buildRowsFromPlan(box.id, planByST["3-35"], itemMap, eqMap); len(rows) > 0 {
			return rows
		}
	case box.id == 192 || box.id == 193 || box.id == 194:
		if rows := buildRowsFromPlan(box.id, planByST["3-19"], itemMap, eqMap); len(rows) > 0 {
			return rows
		}
	case box.id == 6:
		if rows := buildRowsFromPlan(box.id, planByST["3-23"], itemMap, eqMap); len(rows) > 0 {
			return rows
		}
	}

	switch {
	case containsAny(combined, []string{"yếu quyết", "kỹ năng pet", "sách kỹ năng ma thú"}):
		if strings.Contains(combined, "siêu cấp") && len(pools.yeuQuyetSieuCap) > 0 {
			return makePoolRows(box.id, 29, pools.yeuQuyetSieuCap, 1)
		}
		if strings.Contains(combined, "cao cấp") && len(pools.yeuQuyetCaoCap) > 0 {
			return makePoolRows(box.id, 29, pools.yeuQuyetCaoCap, 1)
		}
		if strings.Contains(combined, "trung cấp") && len(pools.yeuQuyetTrungCap) > 0 {
			return makePoolRows(box.id, 29, pools.yeuQuyetTrungCap, 1)
		}
		if strings.Contains(combined, "sơ cấp") && len(pools.yeuQuyetSoCap) > 0 {
			return makePoolRows(box.id, 29, pools.yeuQuyetSoCap, 1)
		}
		if len(pools.yeuQuyetAll) > 0 {
			limit := len(pools.yeuQuyetAll)
			if limit > 24 {
				limit = 24
			}
			return makePoolRows(box.id, 29, pools.yeuQuyetAll[:limit], 1)
		}
	case strings.Contains(combined, "sách kỹ năng") && len(pools.sachKyNang) > 0:
		return makePoolRows(box.id, 29, pools.sachKyNang, 1)
	case strings.Contains(combined, "tẩy tủy đan") && len(pools.tayTuyDan) > 0:
		return makePoolRows(box.id, 29, pools.tayTuyDan, 1)
	case strings.Contains(combined, "nội đơn") && len(pools.noiDon) > 0:
		return makePoolRows(box.id, 29, pools.noiDon, 1)
	case strings.Contains(combined, "linh giáp"):
		return makePoolRows(box.id, 29, []int{2335, 2809}, 4)
	case strings.Contains(combined, "tăng trưởng pet"):
		return makePoolRows(box.id, 29, pools.thuocPet, 2)
	case strings.Contains(combined, "đá kháng") && len(pools.daKhang) > 0:
		return makePoolRows(box.id, 29, pools.daKhang, 1)
	case containsAny(combined, []string{"bảo thạch", "ngọc", "mệnh hồn"}) && len(pools.baoThachThuong) > 0:
		if strings.Contains(combined, "thượng hạng") {
			return makePoolRows(box.id, 29, pools.baoThachThuong, 1)
		}
		return makePoolRows(box.id, 29, pools.baoThachAll, 1)
	case strings.Contains(combined, "ma tâm"):
		if strings.Contains(combined, "đỏ") && len(pools.maTamRed) > 0 {
			return makePoolRows(box.id, 29, pools.maTamRed, 1)
		}
		if len(pools.maTamAll) > 0 {
			return makePoolRows(box.id, 29, pools.maTamAll, 1)
		}
	case strings.Contains(combined, "phù văn"):
		return makePoolRows(box.id, 29, []int{5215, 5216}, 2)
	case strings.Contains(combined, "thú cưỡi"):
		return makePoolRows(box.id, 29, []int{3805, 6273}, 2)
	case strings.Contains(combined, "lông vũ") && len(pools.longVu) > 0:
		return makePoolRows(box.id, 29, pools.longVu, 1)
	case strings.Contains(combined, "phi hành") && len(pools.flyers) > 0:
		return makePoolRows(box.id, 29, pools.flyers, 1)
	case strings.Contains(combined, "nguyên liệu") && len(pools.materials) > 0:
		return makePoolRows(box.id, 29, pools.materials, 5)
	case (strings.Contains(combined, "cánh") || strings.Contains(combined, "phi hành")) && len(pools.canhEquipt) > 0:
		return makePoolRows(box.id, 19, pools.canhEquipt, 1)
	case strings.Contains(combined, "thời trang") && len(pools.thoiTrang) > 0:
		return makePoolRows(box.id, 29, pools.thoiTrang, 1)
	case strings.Contains(combined, "công thức") && len(pools.congThuc) > 0:
		return makePoolRows(box.id, 29, pools.congThuc, 1)
	case containsAny(combined, []string{"kẹo", "bánh", "thức ăn", "dược thủy"}) && len(pools.consumables) > 0:
		return makePoolRows(box.id, 29, pools.consumables, 3)
	case containsAny(combined, []string{"vũ khí", "trang bị", "thần binh"}) && len(pools.equiptHigh) > 0:
		return makePoolRows(box.id, 19, pools.equiptHigh, 1)
	case containsAny(combined, []string{"huy chương", "danh hiệu"}) && len(pools.medals) > 0:
		return makePoolRows(box.id, 29, pools.medals, 1)
	}

	if rows := buildRowsFromPlan(box.id, planByST["3-35"], itemMap, eqMap); len(rows) > 0 {
		return rows
	}
	return makePoolRows(box.id, 29, pools.baoThachThuong, 1)
}

func loadPetNames(path string) ([]string, error) {
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var names []string
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		parts := strings.Split(strings.TrimSpace(scanner.Text()), "\t")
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
	return names, scanner.Err()
}

func loadEquipts(path string) ([]equiptEntry, map[int]equiptEntry, error) {
	m := make(map[int]equiptEntry)
	if strings.TrimSpace(path) == "" {
		return nil, m, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var list []equiptEntry
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		parts := strings.Split(strings.TrimSpace(scanner.Text()), "\t")
		if len(parts) < 4 {
			continue
		}
		id, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		tp, err2 := strconv.Atoi(strings.TrimSpace(parts[2]))
		cl, err3 := strconv.Atoi(strings.TrimSpace(parts[3]))
		if err1 != nil || err2 != nil || err3 != nil || id <= 0 {
			continue
		}
		e := equiptEntry{id: id, name: strings.TrimSpace(parts[1]), itemType: tp, color: cl}
		list = append(list, e)
		m[id] = e
	}
	return list, m, scanner.Err()
}

func loadPlans(path string) (map[string][]planEntry, error) {
	byST := make(map[string][]planEntry)
	if strings.TrimSpace(path) == "" {
		return byST, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		parts := strings.Split(strings.TrimSpace(scanner.Text()), "\t")
		if len(parts) < 5 {
			continue
		}
		st := strings.TrimSpace(parts[0])
		ti, err1 := strconv.Atoi(strings.TrimSpace(parts[1]))
		ii, err2 := strconv.Atoi(strings.TrimSpace(parts[2]))
		n, err3 := strconv.Atoi(strings.TrimSpace(parts[3]))
		r, err4 := strconv.ParseFloat(strings.TrimSpace(parts[4]), 64)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil || st == "" {
			continue
		}
		byST[st] = append(byST[st], planEntry{st: st, ti: ti, ii: ii, n: n, r: r})
	}
	return byST, scanner.Err()
}

func loadTitles(path string) ([]titleEntry, error) {
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var list []titleEntry
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		parts := strings.Split(strings.TrimSpace(scanner.Text()), "\t")
		if len(parts) < 2 {
			continue
		}
		id, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		name := strings.TrimSpace(parts[1])
		if err1 != nil || id <= 0 || name == "" {
			continue
		}
		list = append(list, titleEntry{id: id, name: name})
	}
	sort.Slice(list, func(i, j int) bool {
		ri, rj := len([]rune(list[i].name)), len([]rune(list[j].name))
		if ri == rj {
			return list[i].id < list[j].id
		}
		return ri > rj
	})
	return list, scanner.Err()
}

func parseTitleMedalBox(it itemEntry, titles []titleEntry) []awardRow {
	ln := strings.ToLower(it.name)
	ld := strings.ToLower(it.desc)
	if !strings.Contains(ln, "huy chương") && !strings.Contains(ln, "danh hiệu") {
		return nil
	}
	if !strings.Contains(ld, "danh hiệu") && !strings.Contains(ln, "danh hiệu") {
		return nil
	}
	combined := " " + ln + " " + ld + " "
	for _, t := range titles {
		tn := strings.ToLower(strings.TrimSpace(t.name))
		if len([]rune(tn)) < 4 {
			continue
		}
		if strings.Contains(combined, tn) {
			return []awardRow{{itemID: it.id, awardID: t.id, awardType: 33, count: 1, rate: 100, guaranteed: true}}
		}
	}
	return nil
}

func parseFashionBox(it itemEntry, equipts []equiptEntry) []awardRow {
	ln := strings.ToLower(it.name)
	ld := strings.ToLower(it.desc)
	if !strings.Contains(ln, "thời trang") {
		return nil
	}
	var fashionEqs []equiptEntry
	for _, eq := range equipts {
		if eq.itemType == 1100 && strings.TrimSpace(eq.name) != "" {
			fashionEqs = append(fashionEqs, eq)
		}
	}
	sort.Slice(fashionEqs, func(i, j int) bool {
		ri, rj := len([]rune(fashionEqs[i].name)), len([]rune(fashionEqs[j].name))
		if ri == rj {
			return fashionEqs[i].id < fashionEqs[j].id
		}
		return ri > rj
	})

	cleanName := strings.TrimSpace(strings.TrimPrefix(ln, "túi quà "))
	cleanName = strings.TrimSpace(strings.TrimPrefix(cleanName, "túi "))
	for _, eq := range fashionEqs {
		eqn := strings.ToLower(strings.TrimSpace(eq.name))
		if eqn == ln || eqn == cleanName {
			return []awardRow{{itemID: it.id, awardID: eq.id, awardType: 19, count: 1, rate: 100, guaranteed: true}}
		}
	}

	var rows []awardRow
	seen := make(map[int]bool)
	remaining := ld
	for _, eq := range fashionEqs {
		eqn := strings.ToLower(strings.TrimSpace(eq.name))
		if len([]rune(eqn)) < 6 {
			continue
		}
		idx := strings.Index(remaining, eqn)
		if idx < 0 || seen[eq.id] {
			continue
		}
		remaining = remaining[:idx] + strings.Repeat(" ", len(eqn)) + remaining[idx+len(eqn):]
		seen[eq.id] = true
		rows = append(rows, awardRow{itemID: it.id, awardID: eq.id, awardType: 19, count: 1, rate: 100, guaranteed: false})
	}
	if len(rows) == 1 && !strings.Contains(ld, "ngẫu nhiên") && !strings.Contains(ld, "hoặc") {
		rows[0].guaranteed = true
	}
	return rows
}

func main() {
	outPath := flag.String("out", "supabase/seeds/zz_gift_box_loot_accurate.sql", "output SQL path")
	creaturesPath := flag.String("creatures", "", "TSV path of creature names (id, name)")
	equiptPath := flag.String("equipt", "", "TSV path of equipt templates (id, name, type, color)")
	planPath := flag.String("plan", "", "TSV path of data_tbl_plan (st, ti, ii, n, r)")
	titlesPath := flag.String("titles", "", "TSV path of data_tbl_title (id, n)")
	flag.Parse()

	petNames, err := loadPetNames(*creaturesPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load creatures: %v\n", err)
		os.Exit(1)
	}
	equipts, eqMap, err := loadEquipts(*equiptPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load equipt: %v\n", err)
		os.Exit(1)
	}
	planByST, err := loadPlans(*planPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load plan: %v\n", err)
		os.Exit(1)
	}
	titles, err := loadTitles(*titlesPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load titles: %v\n", err)
		os.Exit(1)
	}

	var allItems []itemEntry
	itemMap := make(map[int]itemEntry)
	scanner := bufio.NewScanner(os.Stdin)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 2*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 7 {
			continue
		}
		id, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		itemType, err2 := strconv.Atoi(strings.TrimSpace(parts[2]))
		color, err3 := strconv.Atoi(strings.TrimSpace(parts[4]))
		useType, err4 := strconv.Atoi(strings.TrimSpace(parts[6]))
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil || id <= 0 {
			continue
		}
		it := itemEntry{
			id:       id,
			name:     strings.TrimSpace(parts[1]),
			itemType: itemType,
			color:    color,
			desc:     strings.TrimSpace(parts[5]),
			useType:  useType,
		}
		allItems = append(allItems, it)
		itemMap[id] = it
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "scan stdin: %v\n", err)
		os.Exit(1)
	}

	sortedByNameLen := make([]itemEntry, len(allItems))
	copy(sortedByNameLen, allItems)
	sort.Slice(sortedByNameLen, func(i, j int) bool {
		ri := len([]rune(sortedByNameLen[i].name))
		rj := len([]rune(sortedByNameLen[j].name))
		if ri == rj {
			return sortedByNameLen[i].id < sortedByNameLen[j].id
		}
		return ri > rj
	})

	pools := buildItemPools(allItems, equipts)

	var awards []awardRow
	currencyBoxes := 0
	explicitBoxes := 0
	themedBoxes := 0
	for _, it := range allItems {
		if !isGiftBoxCandidate(it) || isPetBoxCandidate(it, petNames) {
			continue
		}
		if cur := parseCurrencyOrExpBox(it); len(cur) > 0 {
			currencyBoxes++
			awards = append(awards, cur...)
			continue
		}
		if tAwards := parseTitleMedalBox(it, titles); len(tAwards) > 0 {
			explicitBoxes++
			awards = append(awards, tAwards...)
			continue
		}
		if fAwards := parseFashionBox(it, equipts); len(fAwards) > 0 {
			explicitBoxes++
			awards = append(awards, fAwards...)
			continue
		}
		if explicit := parseExplicitAwards(it, sortedByNameLen); len(explicit) > 0 {
			explicitBoxes++
			awards = append(awards, explicit...)
			continue
		}
		themed := buildAccurateThemePool(it, pools, planByST, itemMap, eqMap)
		if len(themed) > 0 {
			themedBoxes++
			awards = append(awards, themed...)
		}
	}

	var out bytes.Buffer
	out.WriteString("-- Authoritative gift box loot tables from data_tbl_plan, explicit descriptions, and theme-accurate pools.\n")
	out.WriteString("BEGIN;\n\n")
	out.WriteString("DELETE FROM data.data_tbl_item_award WHERE id >= 100000;\n\n")

	const batchSize = 500
	awardRowID := 100001
	for start := 0; start < len(awards); start += batchSize {
		end := start + batchSize
		if end > len(awards) {
			end = len(awards)
		}
		out.WriteString("INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload) VALUES\n")
		for i := start; i < end; i++ {
			a := awards[i]
			payload := "'{}'::jsonb"
			if a.guaranteed {
				payload = "'{\"guaranteed\": true}'::jsonb"
			}
			rate := a.rate
			if rate <= 0 {
				rate = 100
			}
			sep := ","
			if i == end-1 {
				sep = ""
			}
			fmt.Fprintf(&out, "  (%d, %d, %d, %d, %d, %d, 0, 0, %s)%s\n",
				awardRowID, a.itemID, a.awardID, a.awardType, a.count, rate, payload, sep)
			awardRowID++
		}
		out.WriteString("ON CONFLICT (id) DO UPDATE SET\n")
		out.WriteString("  item_id = EXCLUDED.item_id,\n")
		out.WriteString("  award_id = EXCLUDED.award_id,\n")
		out.WriteString("  type = EXCLUDED.type,\n")
		out.WriteString("  count = EXCLUDED.count,\n")
		out.WriteString("  rate = EXCLUDED.rate,\n")
		out.WriteString("  payload = EXCLUDED.payload;\n\n")
	}
	out.WriteString("COMMIT;\n")

	if err := os.WriteFile(*outPath, out.Bytes(), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", *outPath, err)
		os.Exit(1)
	}

	fmt.Printf("Generated %d award rows for %d boxes (%d currency/exp, %d explicit, %d plan/themed) into %s\n",
		len(awards), currencyBoxes+explicitBoxes+themedBoxes, currencyBoxes, explicitBoxes, themedBoxes, *outPath)
}
