// Seed SQL generator converting audited Excel gift box rows into zz_excel_gift_boxes_override.sql.
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

type awardSQLRow struct {
	ItemID      int
	AwardID     int
	AwardType   int
	Count       int
	Rate        int
	Quality     int
	PreNameType int
	Payload     string
}

var weightRe = regexp.MustCompile(`weight=(\d+)`)

var titleMedalMap = map[int]int{
	39:   16,
	210:  41,
	795:  7,
	796:  8,
	797:  9,
	798:  11,
	799:  10,
	959:  15,
	960:  16,
	1088: 19,
	1093: 20,
	1094: 21,
	1095: 22,
	1096: 23,
	1097: 24,
	1098: 25,
	1099: 26,
	1100: 27,
	1101: 28,
	1102: 29,
	1103: 30,
	1362: 40,
}

var equipChestClassMap = map[int]string{
	1429: "|1|",
	1430: "|3|",
	1431: "|2|",
	1432: "|4|",
	1433: "|5|",
	1434: "|6|",
}

func parseQualityValue(qStr string) int {
	switch strings.TrimSpace(qStr) {
	case "Trắng (0)", "Cấp 1":
		return 1
	case "Lục (1)", "Cấp 2":
		return 6
	case "Lam (2)", "Cấp 3":
		return 11
	case "Tím (3)":
		return 16
	case "Cam (4)", "Đỏ (5)":
		return 21
	default:
		return 0
	}
}

func parseDurationSeconds(durStr string) (int, bool) {
	s := strings.TrimSpace(durStr)
	if s == "" || s == "Vĩnh viễn" {
		return -1, true
	}
	parts := strings.Fields(s)
	if len(parts) < 2 {
		return 0, false
	}
	val, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, false
	}
	switch parts[1] {
	case "Ngày":
		return val * 86400, true
	case "Giờ":
		return val * 3600, true
	case "Giây":
		return val, true
	default:
		return 0, false
	}
}

func detectClassIDFromName(name string) int {
	switch {
	case strings.Contains(name, "Bàn Địa"):
		return 1
	case strings.Contains(name, "Liêu Vân"):
		return 2
	case strings.Contains(name, "Linh Vũ"):
		return 3
	case strings.Contains(name, "Thiên Khung"):
		return 4
	case strings.Contains(name, "Huyền Lâm"):
		return 5
	case strings.Contains(name, "Lưu Hỏa"):
		return 6
	default:
		return 0
	}
}

func parseMechanism(mechStr string, classID int) (int, string) {
	if strings.Contains(mechStr, "Nhận chắc chắn") || strings.Contains(mechStr, "Nhận theo tộc tương ứng") {
		if classID > 0 {
			return 100, fmt.Sprintf(`{"guaranteed": true, "class_id": %d}`, classID)
		}
		return 100, `{"guaranteed": true}`
	}
	if m := weightRe.FindStringSubmatch(mechStr); len(m) > 1 {
		if w, err := strconv.Atoi(m[1]); err == nil && w > 0 {
			return w, `{}`
		}
	}
	return 10000, `{}`
}

func runSync(ctx context.Context, conn *pgx.Conn, xlsxPath, outSQLPath, boxIDsOutPath string) error {
	cat, err := loadDBCatalog(ctx, conn)
	if err != nil {
		return fmt.Errorf("load db catalog: %w", err)
	}

	var maxOtherID int
	if err := conn.QueryRow(ctx, `SELECT COALESCE(MAX(id), 0)::int FROM data.data_tbl_item_award WHERE item_id > 1474`).Scan(&maxOtherID); err != nil {
		return fmt.Errorf("query max id: %w", err)
	}

	dbTMap := make(map[int]int)
	tRows, err := conn.Query(ctx, `SELECT id, COALESCE(t, -1)::int FROM data.data_tbl_item_template WHERE id <= 1474`)
	if err != nil {
		return fmt.Errorf("query item durations: %w", err)
	}
	for tRows.Next() {
		var id, tVal int
		if err := tRows.Scan(&id, &tVal); err != nil {
			tRows.Close()
			return err
		}
		dbTMap[id] = tVal
	}
	tRows.Close()

	equipPoolByClass := make(map[string][]int)
	for _, reqClass := range []string{"|1|", "|2|", "|3|", "|4|", "|5|", "|6|"} {
		eRows, err := conn.Query(ctx, `SELECT id FROM data.data_tbl_equipt_template WHERE req_class = $1 AND is_test = -1 AND position IN (1,2,3,4,5,7,10) AND req_level BETWEEN 1 AND 80 ORDER BY id`, reqClass)
		if err != nil {
			return fmt.Errorf("query equip pool %s: %w", reqClass, err)
		}
		var ids []int
		for eRows.Next() {
			var id int
			if err := eRows.Scan(&id); err != nil {
				eRows.Close()
				return err
			}
			ids = append(ids, id)
		}
		eRows.Close()
		equipPoolByClass[reqClass] = ids
	}

	sheets, err := readWorkbookSheets(xlsxPath)
	if err != nil {
		return err
	}
	s1, ok := sheets["Tui_Qua_Va_Phan_Thuong"]
	if !ok {
		return fmt.Errorf("missing sheet Tui_Qua_Va_Phan_Thuong")
	}

	var awards []awardSQLRow
	boxSet := make(map[int]bool)
	durUpdates := make(map[int]int)

	for _, r := range s1 {
		if r.RowNum <= 1 {
			continue
		}
		boxID, err := strconv.Atoi(strings.TrimSpace(r.Cols["A"]))
		if err != nil || boxID <= 0 {
			return fmt.Errorf("row %d: invalid box id %q", r.RowNum, r.Cols["A"])
		}
		boxSet[boxID] = true

		if durSec, ok := parseDurationSeconds(r.Cols["H"]); ok {
			if curT, exists := dbTMap[boxID]; exists && curT != durSec {
				durUpdates[boxID] = durSec
			}
		}

		rewardIDStr := strings.TrimSpace(r.Cols["D"])
		rewardName := strings.TrimSpace(r.Cols["E"])
		quality := parseQualityValue(r.Cols["F"])
		count, err := strconv.Atoi(strings.TrimSpace(r.Cols["G"]))
		if err != nil || count <= 0 {
			count = 1
		}
		mechStr := strings.TrimSpace(r.Cols["I"])

		if reqClass, isChest := equipChestClassMap[boxID]; isChest {
			for _, eqID := range equipPoolByClass[reqClass] {
				awards = append(awards, awardSQLRow{
					ItemID:    boxID,
					AwardID:   eqID,
					AwardType: 19,
					Count:     1,
					Rate:      10000,
					Quality:   16,
					Payload:   `{}`,
				})
			}
			continue
		}

		if rewardIDStr == "-" || rewardIDStr == "" {
			if strings.HasPrefix(rewardName, "Danh hiệu:") {
				titleID, ok := titleMedalMap[boxID]
				if !ok {
					return fmt.Errorf("row %d: unmapped title medal box %d (%s)", r.RowNum, boxID, rewardName)
				}
				awards = append(awards, awardSQLRow{
					ItemID:    boxID,
					AwardID:   titleID,
					AwardType: 33,
					Count:     count,
					Rate:      100,
					Quality:   quality,
					Payload:   `{"guaranteed": true}`,
				})
				continue
			}
			switch rewardName {
			case "Kim Phiếu (Vàng khóa)":
				awards = append(awards, awardSQLRow{ItemID: boxID, AwardID: 4, AwardType: 30, Count: count, Rate: 100, Quality: quality, Payload: `{"guaranteed": true}`})
			case "Ngân Phiếu (Bạc khóa)":
				awards = append(awards, awardSQLRow{ItemID: boxID, AwardID: 3, AwardType: 30, Count: count, Rate: 100, Quality: quality, Payload: `{"guaranteed": true}`})
			case "Chiến tích":
				awards = append(awards, awardSQLRow{ItemID: boxID, AwardID: 1, AwardType: 35, Count: count, Rate: 100, Quality: quality, Payload: `{"guaranteed": true}`})
			default:
				return fmt.Errorf("row %d: unmapped non-numeric reward %q for box %d", r.RowNum, rewardName, boxID)
			}
			continue
		}

		rewardID, err := strconv.Atoi(rewardIDStr)
		if err != nil {
			return fmt.Errorf("row %d: invalid reward id %q", r.RowNum, rewardIDStr)
		}

		classID := 0
		if strings.Contains(mechStr, "Nhận theo tộc tương ứng") {
			classID = detectClassIDFromName(rewardName)
		}
		rate, payload := parseMechanism(mechStr, classID)

		awardType := 29
		switch {
		case strings.HasPrefix(rewardName, "Pet:"):
			awardType = 12
		case strings.HasPrefix(rewardName, "Danh hiệu:"):
			awardType = 33
		case rewardName == "Bạc" && rewardID == 0:
			awardType = 30
		case rewardName == "Vàng" && rewardID == 1:
			awardType = 30
		case rewardName == "Danh vọng" && rewardID == 2:
			awardType = 30
		case rewardName == "Kinh nghiệm (EXP)":
			awardType = 31
		case rewardName == "Dũng Khí Thạch" && rewardID == 229:
			awardType = 35
		default:
			if _, isItem := cat.items[rewardID]; !isItem {
				if _, isEquip := cat.equips[rewardID]; isEquip {
					awardType = 19
				}
			} else if eqName, isEquip := cat.equips[rewardID]; isEquip && strings.TrimSpace(eqName) == rewardName && strings.TrimSpace(cat.items[rewardID].Name) != rewardName {
				awardType = 19
			}
		}

		awards = append(awards, awardSQLRow{
			ItemID:    boxID,
			AwardID:   rewardID,
			AwardType: awardType,
			Count:     count,
			Rate:      rate,
			Quality:   quality,
			Payload:   payload,
		})
	}

	var buf bytes.Buffer
	buf.WriteString("-- Excel Gift Boxes Override Seed (generated by scripts/sync_excel_gift_boxes)\n")
	buf.WriteString("BEGIN;\n\n")
	buf.WriteString("DELETE FROM data.data_tbl_item_award WHERE item_id <= 1474;\n\n")

	if len(durUpdates) > 0 {
		var durIDs []int
		for id := range durUpdates {
			durIDs = append(durIDs, id)
		}
		sort.Ints(durIDs)
		for _, id := range durIDs {
			fmt.Fprintf(&buf, "UPDATE data.data_tbl_item_template SET t = %d WHERE id = %d;\n", durUpdates[id], id)
		}
		buf.WriteString("\n")
	}

	const batchSize = 500
	nextID := maxOtherID + 1
	for start := 0; start < len(awards); start += batchSize {
		end := start + batchSize
		if end > len(awards) {
			end = len(awards)
		}
		buf.WriteString("INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload) VALUES\n")
		for i := start; i < end; i++ {
			a := awards[i]
			sep := ","
			if i == end-1 {
				sep = ";"
			}
			fmt.Fprintf(&buf, "  (%d, %d, %d, %d, %d, %d, %d, %d, '%s'::jsonb)%s\n",
				nextID, a.ItemID, a.AwardID, a.AwardType, a.Count, a.Rate, a.Quality, a.PreNameType, a.Payload, sep)
			nextID++
		}
		buf.WriteString("\n")
	}

	buf.WriteString("COMMIT;\n")

	if err := os.WriteFile(outSQLPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("write %s: %w", outSQLPath, err)
	}

	if strings.TrimSpace(boxIDsOutPath) != "" {
		var boxIDs []int
		for id := range boxSet {
			boxIDs = append(boxIDs, id)
		}
		sort.Ints(boxIDs)
		var idBuf bytes.Buffer
		for _, id := range boxIDs {
			fmt.Fprintf(&idBuf, "%d\n", id)
		}
		if err := os.WriteFile(boxIDsOutPath, idBuf.Bytes(), 0644); err != nil {
			return fmt.Errorf("write %s: %w", boxIDsOutPath, err)
		}
	}

	fmt.Printf("Generated %d award rows for %d boxes (duration updates=%d, start_id=%d) -> %s\n",
		len(awards), len(boxSet), len(durUpdates), maxOtherID+1, outSQLPath)
	return nil
}
