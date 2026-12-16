// Read-only cross-check auditor comparing Excel gift box sheets against Postgres tables.
package main

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
	"golang.org/x/text/unicode/norm"
)

type itemInfo struct {
	ID   int
	Name string
	Desc string
}

type dbCatalog struct {
	items        map[int]itemInfo
	equips       map[int]string
	creatures    map[int]string
	dresses      map[int]string
	titles       map[int]string
	titleByNorm  map[string][]int
	itemByNorm   map[string][]int
	awardBoxIDs  map[int]bool
	awardBoxList []int
}

type conflictRow struct {
	Category   string
	RowNum     int
	BoxID      string
	BoxName    string
	ExcelID    string
	ExcelName  string
	ActualDB   string
	Suggestion string
}

var levelSuffixRe = regexp.MustCompile(`\s*\(Cấp\s*\d+\)\s*$`)
var amountDigitsRe = regexp.MustCompile(`(\d[\d.,]*)`)

func normalizeLookup(s string) string {
	s = strings.TrimSpace(s)
	s = norm.NFD.String(s)
	var b strings.Builder
	for _, r := range s {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		switch r {
		case 'đ':
			b.WriteRune('d')
		case 'Đ':
			b.WriteRune('d')
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func loadDBCatalog(ctx context.Context, conn *pgx.Conn) (*dbCatalog, error) {
	cat := &dbCatalog{
		items:       make(map[int]itemInfo),
		equips:      make(map[int]string),
		creatures:   make(map[int]string),
		dresses:     make(map[int]string),
		titles:      make(map[int]string),
		titleByNorm: make(map[string][]int),
		itemByNorm:  make(map[string][]int),
		awardBoxIDs: make(map[int]bool),
	}

	rows, err := conn.Query(ctx, `SELECT id, COALESCE(name,''), COALESCE(description,'') FROM data.data_tbl_item_template`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int
		var name, desc string
		if err := rows.Scan(&id, &name, &desc); err != nil {
			rows.Close()
			return nil, err
		}
		cat.items[id] = itemInfo{ID: id, Name: name, Desc: desc}
		nk := normalizeLookup(name)
		if nk != "" {
			cat.itemByNorm[nk] = append(cat.itemByNorm[nk], id)
		}
	}
	rows.Close()

	rows, err = conn.Query(ctx, `SELECT id, COALESCE(name,'') FROM data.data_tbl_equipt_template`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return nil, err
		}
		cat.equips[id] = name
	}
	rows.Close()

	rows, err = conn.Query(ctx, `SELECT id, COALESCE(name,'') FROM data.data_tbl_creature`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return nil, err
		}
		cat.creatures[id] = name
	}
	rows.Close()

	rows, err = conn.Query(ctx, `SELECT id, COALESCE(name,'') FROM data.data_tbl_dress`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return nil, err
		}
		cat.dresses[id] = name
	}
	rows.Close()

	rows, err = conn.Query(ctx, `SELECT id, COALESCE(n,'') FROM data.data_tbl_title ORDER BY id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return nil, err
		}
		cat.titles[id] = name
		nk := normalizeLookup(name)
		if nk != "" {
			cat.titleByNorm[nk] = append(cat.titleByNorm[nk], id)
		}
	}
	rows.Close()

	rows, err = conn.Query(ctx, `SELECT DISTINCT item_id::int FROM data.data_tbl_item_award ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		cat.awardBoxIDs[id] = true
		cat.awardBoxList = append(cat.awardBoxList, id)
	}
	rows.Close()

	return cat, nil
}

func suggestTitleMapping(rewardName string, cat *dbCatalog) string {
	clean := strings.TrimSpace(strings.TrimPrefix(rewardName, "Danh hiệu:"))
	base := strings.TrimSpace(levelSuffixRe.ReplaceAllString(clean, ""))
	nk := normalizeLookup(base)
	ids := cat.titleByNorm[nk]
	if len(ids) > 0 {
		parts := make([]string, 0, len(ids))
		for _, id := range ids {
			parts = append(parts, fmt.Sprintf("%d (%s)", id, strings.TrimSpace(cat.titles[id])))
		}
		return "type=33 -> " + strings.Join(parts, ", ")
	}
	if strings.Contains(nk, "tan thu vo dich") {
		if alt, ok := cat.titles[15]; ok {
			return fmt.Sprintf("Không có đúng tên trong data_tbl_title; gần nhất: 15 (%s)", strings.TrimSpace(alt))
		}
	}
	return "Chưa thấy trong data_tbl_title"
}

func suggestNonNumericMapping(boxID int, boxName, rewardName, countStr string, cat *dbCatalog) string {
	if strings.HasPrefix(rewardName, "Danh hiệu:") {
		return suggestTitleMapping(rewardName, cat)
	}
	switch rewardName {
	case "Kim Phiếu (Vàng khóa)":
		return "Tiền tệ basic: goldBind (Vàng khóa), count=" + countStr
	case "Ngân Phiếu (Bạc khóa)":
		return "Tiền tệ basic: moneyBind (Bạc khóa), count=" + countStr
	case "Chiến tích":
		desc := ""
		if it, ok := cat.items[boxID]; ok {
			desc = it.Desc
		}
		note := "Tiền tệ: honor (type=30, award_id=2) hoặc CurrencyBattlePoint (type=35, award_id=1)"
		if m := amountDigitsRe.FindStringSubmatch(desc); len(m) > 1 && m[1] != countStr {
			note += fmt.Sprintf(" [LƯU Ý: mô tả DB ghi %s vs Excel %s]", m[1], countStr)
		}
		return note
	}
	if strings.HasPrefix(rewardName, "Trang bị ngẫu nhiên tộc") {
		return fmt.Sprintf("Rương trang bị ngẫu nhiên theo tộc (%s) từ data_tbl_equipt_template (quality=Tím)", strings.TrimPrefix(rewardName, "Trang bị ngẫu nhiên "))
	}
	return "Cần xác định type/award_id"
}

func describeActualAtID(id int, cat *dbCatalog) string {
	var parts []string
	if it, ok := cat.items[id]; ok {
		parts = append(parts, "item: "+strings.TrimSpace(it.Name))
	}
	if eq, ok := cat.equips[id]; ok {
		parts = append(parts, "equip: "+strings.TrimSpace(eq))
	}
	if cr, ok := cat.creatures[id]; ok {
		parts = append(parts, "pet: "+strings.TrimSpace(cr))
	}
	if tt, ok := cat.titles[id]; ok {
		parts = append(parts, "title: "+strings.TrimSpace(tt))
	}
	if len(parts) == 0 {
		return "(Không tồn tại trong DB)"
	}
	return strings.Join(parts, "; ")
}

func suggestNumericMismatch(id int, rewardName, qualityStr string, cat *dbCatalog) string {
	stripped := strings.TrimSpace(levelSuffixRe.ReplaceAllString(rewardName, ""))
	if stripped != rewardName {
		if it, ok := cat.items[id]; ok && strings.TrimSpace(it.Name) == stripped {
			return fmt.Sprintf("Khớp base item ID %d (%s) + phẩm chất %s", id, stripped, qualityStr)
		}
	}
	nk := normalizeLookup(rewardName)
	if ids := cat.itemByNorm[nk]; len(ids) > 0 {
		return fmt.Sprintf("ID đúng theo tên: %d (%s)", ids[0], cat.items[ids[0]].Name)
	}
	var cand []string
	for tid, it := range cat.items {
		if strings.Contains(normalizeLookup(it.Name), "loa lon") && strings.Contains(nk, "loa") {
			cand = append(cand, fmt.Sprintf("%d (%s)", tid, strings.TrimSpace(it.Name)))
		}
	}
	sort.Strings(cand)
	if len(cand) > 0 {
		return fmt.Sprintf("Giữ %d (%s) hoặc đổi sang %s", id, strings.TrimSpace(cat.items[id].Name), strings.Join(cand, ", "))
	}
	return "Kiểm tra lại ID hoặc tên vật phẩm"
}

func isCurrencyLabel(name string) bool {
	switch name {
	case "Bạc", "Vàng", "Danh vọng", "Kinh nghiệm (EXP)", "Dũng Khí Thạch":
		return true
	default:
		return false
	}
}

func runAudit(ctx context.Context, conn *pgx.Conn, xlsxPath string) (int, error) {
	cat, err := loadDBCatalog(ctx, conn)
	if err != nil {
		return 0, fmt.Errorf("load db catalog: %w", err)
	}

	sheets, err := readWorkbookSheets(xlsxPath)
	if err != nil {
		return 0, err
	}

	s1, ok := sheets["Tui_Qua_Va_Phan_Thuong"]
	if !ok {
		return 0, fmt.Errorf("missing sheet Tui_Qua_Va_Phan_Thuong")
	}
	s2, ok := sheets["Danh_Sach_Vat_Pham_Server"]
	if !ok {
		return 0, fmt.Errorf("missing sheet Danh_Sach_Vat_Pham_Server")
	}

	var conflicts []conflictRow
	seenRows := make(map[string]int)
	dupCount := 0
	invalidCountRows := 0
	boxMatch := 0
	excelBoxes := make(map[int]bool)
	maxExcelBoxID := 0
	classSpecificRows := 0
	specialQualityRows := 0

	for _, r := range s1 {
		if r.RowNum <= 1 {
			continue
		}
		boxIDStr := strings.TrimSpace(r.Cols["A"])
		boxName := strings.TrimSpace(r.Cols["B"])
		rewardIDStr := strings.TrimSpace(r.Cols["D"])
		rewardName := strings.TrimSpace(r.Cols["E"])
		qualityStr := strings.TrimSpace(r.Cols["F"])
		countStr := strings.TrimSpace(r.Cols["G"])
		durStr := strings.TrimSpace(r.Cols["H"])
		mechStr := strings.TrimSpace(r.Cols["I"])

		if strings.Contains(mechStr, "theo tộc") {
			classSpecificRows++
		}
		if strings.HasPrefix(qualityStr, "Cấp ") {
			specialQualityRows++
		}

		dupKey := strings.Join([]string{boxIDStr, rewardIDStr, rewardName, qualityStr, countStr, durStr, mechStr}, "|")
		if prev, exists := seenRows[dupKey]; exists {
			dupCount++
			conflicts = append(conflicts, conflictRow{
				Category:   "DUPLICATE",
				RowNum:     r.RowNum,
				BoxID:      boxIDStr,
				BoxName:    boxName,
				ExcelID:    rewardIDStr,
				ExcelName:  rewardName,
				ActualDB:   fmt.Sprintf("Trùng dòng %d", prev),
				Suggestion: "Gộp hoặc xóa dòng trùng",
			})
		} else {
			seenRows[dupKey] = r.RowNum
		}

		boxID, boxErr := strconv.Atoi(boxIDStr)
		if boxErr != nil || boxID <= 0 {
			conflicts = append(conflicts, conflictRow{
				Category:   "BOX_ID_INVALID",
				RowNum:     r.RowNum,
				BoxID:      boxIDStr,
				BoxName:    boxName,
				ExcelID:    rewardIDStr,
				ExcelName:  rewardName,
				ActualDB:   "ID túi không hợp lệ",
				Suggestion: "Sửa cột A thành số nguyên dương",
			})
			continue
		}
		excelBoxes[boxID] = true
		if boxID > maxExcelBoxID {
			maxExcelBoxID = boxID
		}
		if dbBox, exists := cat.items[boxID]; !exists {
			conflicts = append(conflicts, conflictRow{
				Category:   "BOX_NOT_FOUND",
				RowNum:     r.RowNum,
				BoxID:      boxIDStr,
				BoxName:    boxName,
				ExcelID:    rewardIDStr,
				ExcelName:  rewardName,
				ActualDB:   "Không tồn tại trong data_tbl_item_template",
				Suggestion: "Kiểm tra lại ID Túi Quà",
			})
		} else if strings.TrimSpace(dbBox.Name) != boxName {
			conflicts = append(conflicts, conflictRow{
				Category:   "BOX_NAME_MISMATCH",
				RowNum:     r.RowNum,
				BoxID:      boxIDStr,
				BoxName:    boxName,
				ExcelID:    rewardIDStr,
				ExcelName:  rewardName,
				ActualDB:   strings.TrimSpace(dbBox.Name),
				Suggestion: "Xác nhận tên túi đúng trong DB",
			})
		} else {
			boxMatch++
		}

		if cnt, cntErr := strconv.Atoi(countStr); cntErr != nil || cnt <= 0 {
			invalidCountRows++
		}

		rewardID, rErr := strconv.Atoi(rewardIDStr)
		if rErr != nil || rewardID <= 0 {
			conflicts = append(conflicts, conflictRow{
				Category:   "MISSING_ID",
				RowNum:     r.RowNum,
				BoxID:      boxIDStr,
				BoxName:    boxName,
				ExcelID:    rewardIDStr,
				ExcelName:  rewardName,
				ActualDB:   "(Chưa có ID số)",
				Suggestion: suggestNonNumericMapping(boxID, boxName, rewardName, countStr, cat),
			})
			continue
		}

		matched := false
		if strings.HasPrefix(rewardName, "Danh hiệu:") {
			tn := strings.TrimSpace(strings.TrimPrefix(rewardName, "Danh hiệu:"))
			if dbTitle, ok := cat.titles[rewardID]; ok && strings.TrimSpace(dbTitle) == tn {
				matched = true
			}
		} else if strings.HasPrefix(rewardName, "Pet:") {
			pn := strings.TrimSpace(strings.TrimPrefix(rewardName, "Pet:"))
			if dbPet, ok := cat.creatures[rewardID]; ok && strings.TrimSpace(dbPet) == pn {
				matched = true
			}
		} else if isCurrencyLabel(rewardName) {
			matched = true
		} else {
			if it, ok := cat.items[rewardID]; ok && strings.TrimSpace(it.Name) == rewardName {
				matched = true
			} else if eq, ok := cat.equips[rewardID]; ok && strings.TrimSpace(eq) == rewardName {
				matched = true
			} else if dr, ok := cat.dresses[rewardID]; ok && strings.TrimSpace(dr) == rewardName {
				matched = true
			}
		}

		if !matched {
			conflicts = append(conflicts, conflictRow{
				Category:   "NAME_MISMATCH",
				RowNum:     r.RowNum,
				BoxID:      boxIDStr,
				BoxName:    boxName,
				ExcelID:    rewardIDStr,
				ExcelName:  rewardName,
				ActualDB:   describeActualAtID(rewardID, cat),
				Suggestion: suggestNumericMismatch(rewardID, rewardName, qualityStr, cat),
			})
		}
	}

	var missingFromExcelLE []string
	boxesGT := 0
	for _, id := range cat.awardBoxList {
		if id <= maxExcelBoxID {
			if !excelBoxes[id] {
				missingFromExcelLE = append(missingFromExcelLE, fmt.Sprintf("%d (%s)", id, strings.TrimSpace(cat.items[id].Name)))
			}
		} else {
			boxesGT++
		}
	}

	s2WhitespaceDiffs := 0
	s2RealDiffs := 0
	for _, r := range s2 {
		if r.RowNum <= 1 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSpace(r.Cols["A"]))
		if err != nil {
			s2RealDiffs++
			continue
		}
		dbIt, ok := cat.items[id]
		if !ok {
			s2RealDiffs++
			continue
		}
		if dbIt.Name != r.Cols["B"] {
			if strings.TrimSpace(dbIt.Name) == strings.TrimSpace(r.Cols["B"]) {
				s2WhitespaceDiffs++
			} else {
				s2RealDiffs++
			}
		}
	}

	fmt.Printf("=== BAO CAO KIEM TRA CHEO EXCEL <-> POSTGRES ===\n")
	fmt.Printf("Sheet 1 (Tui_Qua_Va_Phan_Thuong): %d dong du lieu | %d tui qua (ID <= %d) | Box match=%d\n",
		len(s1)-1, len(excelBoxes), maxExcelBoxID, boxMatch)
	fmt.Printf("Sheet 2 (Danh_Sach_Vat_Pham_Server): %d dong du lieu | Real diffs=%d | Whitespace-only diffs=%d\n",
		len(s2)-1, s2RealDiffs, s2WhitespaceDiffs)
	fmt.Printf("Trung lap=%d | So luong loi=%d | Dong theo toc=%d | Pham chat 'Cap N'=%d\n",
		dupCount, invalidCountRows, classSpecificRows, specialQualityRows)
	fmt.Printf("DB boxes <= %d khong co trong Excel (%d): %s\n",
		maxExcelBoxID, len(missingFromExcelLE), strings.Join(missingFromExcelLE, ", "))
	fmt.Printf("DB boxes > %d khong co trong Excel: %d\n\n", maxExcelBoxID, boxesGT)

	printTable := func(title, catFilter string) {
		var filtered []conflictRow
		for _, c := range conflicts {
			if c.Category == catFilter {
				filtered = append(filtered, c)
			}
		}
		fmt.Printf("### %s (%d dong)\n", title, len(filtered))
		if len(filtered) == 0 {
			fmt.Println("Khong co xung dot.")
			return
		}
		fmt.Println("| Dong Excel | ID Tui | Ten Tui | ID Excel | Ten Excel | Ten thuc te trong DB | Goi y ID dung / Anh xa trong DB |")
		fmt.Println("|---:|---:|---|---:|---|---|---|")
		for _, c := range filtered {
			fmt.Printf("| %d | %s | %s | %s | %s | %s | %s |\n",
				c.RowNum, c.BoxID, c.BoxName, c.ExcelID, c.ExcelName, c.ActualDB, c.Suggestion)
		}
		fmt.Println()
	}

	printTable("BANG 1: DONG THIEU ID VAT PHAM ROI RA (MISSING_ID)", "MISSING_ID")
	printTable("BANG 2: DONG LECH TEN GIUA EXCEL VA DB (NAME_MISMATCH)", "NAME_MISMATCH")
	for _, otherCat := range []string{"BOX_ID_INVALID", "BOX_NOT_FOUND", "BOX_NAME_MISMATCH", "DUPLICATE"} {
		for _, c := range conflicts {
			if c.Category == otherCat {
				printTable("BANG KHAC: "+otherCat, otherCat)
				break
			}
		}
	}

	return len(conflicts), nil
}
