package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/xml"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
)

type xlsxSheet struct {
	name    string
	headers []string
	widths  []int
	rows    [][]string
}

func colorLabel(color int) string {
	switch color {
	case 0:
		return "Trắng (0)"
	case 1:
		return "Lục (1)"
	case 2:
		return "Lam (2)"
	case 3:
		return "Tím (3)"
	case 4:
		return "Cam (4)"
	case 5:
		return "Đỏ (5)"
	default:
		return "Mặc định"
	}
}

func durationLabel(tSec int64) string {
	if tSec <= 0 {
		return "Vĩnh viễn"
	}
	days := tSec / 86400
	if days >= 1 {
		return fmt.Sprintf("%d Ngày", days)
	}
	hours := tSec / 3600
	if hours >= 1 {
		return fmt.Sprintf("%d Giờ", hours)
	}
	return fmt.Sprintf("%d Giây", tSec)
}

func classifyHandlerDesc(id, itemType, useType int, name, desc string, hasAward bool) string {
	ln := strings.ToLower(name)
	ld := strings.ToLower(desc)
	switch {
	case id == 128 || id == 2137 || (itemType == 500 && strings.Contains(ln, "mật đạo")):
		return "Dịch chuyển tới bản đồ Mật Đạo (teleport_map_id=140106)"
	case strings.Contains(ln, "mảnh vỡ") && (strings.Contains(ln, "festival") || strings.Contains(ld, "đổi lấy danh hiệu")):
		return "Thông báo đổi danh hiệu tại NPC Phúc Lợi Viên (Đông Huyền Thành)"
	case strings.HasPrefix(ln, "ma tâm ("):
		return "Mở thêm Ma Tâm vào Túi Ma Tâm (updateMonsterHeartPanel)"
	case id == 5353 || strings.Contains(ld, "dũng khí thạch"):
		return "Cộng điểm Dũng Khí Thạch (warSprite)"
	case hasAward:
		return "Mở túi quà theo bảng data_tbl_item_award"
	case useType == 1 && (itemType == 508 || itemType == 509 || itemType == 550) &&
		(strings.Contains(ln, "chọn") || strings.Contains(ld, "chọn") || strings.Contains(ld, "1 trong")):
		return "Mở bảng tự chọn vật phẩm/pet (MultiItemPanel)"
	case useType == 1 && (itemType == 508 || itemType == 550) &&
		(strings.Contains(ln, "pet") || strings.Contains(ln, "trứng") || strings.Contains(ld, "pet")):
		return "Triệu hồi Pet trực tiếp vào kho Pet (onAddPet)"
	case itemType == 506:
		return "Sách kỹ năng Pet (Luyện Hóa - Kỹ Năng Pet)"
	case itemType == 505:
		return "Sách kỹ năng nhân vật"
	case itemType == 503:
		return "Bảo thạch khảm trang bị"
	case itemType == 504:
		return "Đá cường hóa / Thăng tinh"
	case itemType == 507:
		return "Nội đơn / Tẩy tủy đan Pet"
	case itemType == 512 || itemType == 513:
		return "Nâng cấp / tinh luyện trang bị Pet"
	case itemType == 516:
		return "Công thức chế tạo / nấu ăn"
	case itemType == 517:
		return "Túi tiện dụng mở rộng ô chứa"
	case itemType >= 1401 && itemType <= 1404:
		return "Vật phẩm bay / Cánh / Thú cưỡi"
	case useType == 4:
		return "Vật phẩm nhiệm vụ / Đổi NPC"
	default:
		return fmt.Sprintf("Xử lý theo loại item (type=%d, use_type=%d)", itemType, useType)
	}
}

func xmlEsc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(strings.ToValidUTF8(s, "")))
	return b.String()
}

func colLetters(idx int) string {
	res := ""
	n := idx + 1
	for n > 0 {
		rem := (n - 1) % 26
		res = string(rune('A'+rem)) + res
		n = (n - 1) / 26
	}
	return res
}

func buildSheetXML(sh xlsxSheet) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">`)
	b.WriteString(`<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews>`)
	b.WriteString(`<cols>`)
	for i, w := range sh.widths {
		fmt.Fprintf(&b, `<col min="%d" max="%d" width="%d" customWidth="1"/>`, i+1, i+1, w)
	}
	b.WriteString(`</cols><sheetData>`)

	b.WriteString(`<row r="1" ht="24" customHeight="1">`)
	for c, h := range sh.headers {
		ref := fmt.Sprintf("%s1", colLetters(c))
		fmt.Fprintf(&b, `<c r="%s" t="inlineStr" s="1"><is><t>%s</t></is></c>`, ref, xmlEsc(h))
	}
	b.WriteString(`</row>`)

	for rIdx, row := range sh.rows {
		rowNum := rIdx + 2
		fmt.Fprintf(&b, `<row r="%d">`, rowNum)
		for c, val := range row {
			ref := fmt.Sprintf("%s%d", colLetters(c), rowNum)
			fmt.Fprintf(&b, `<c r="%s" t="inlineStr" s="2"><is><t>%s</t></is></c>`, ref, xmlEsc(val))
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData>`)
	if len(sh.headers) > 0 {
		fmt.Fprintf(&b, `<autoFilter ref="A1:%s%d"/>`, colLetters(len(sh.headers)-1), len(sh.rows)+1)
	}
	b.WriteString(`</worksheet>`)
	return b.Bytes()
}

func writeXLSX(outPath string, sheets []xlsxSheet) error {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	addFile := func(name string, data []byte) error {
		w, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}

	var ct bytes.Buffer
	ct.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	ct.WriteString(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`)
	ct.WriteString(`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>`)
	ct.WriteString(`<Default Extension="xml" ContentType="application/xml"/>`)
	ct.WriteString(`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>`)
	ct.WriteString(`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`)
	for i := range sheets {
		fmt.Fprintf(&ct, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, i+1)
	}
	ct.WriteString(`</Types>`)
	if err := addFile("[Content_Types].xml", ct.Bytes()); err != nil {
		return err
	}

	rels := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`
	if err := addFile("_rels/.rels", []byte(rels)); err != nil {
		return err
	}

	var wb bytes.Buffer
	wb.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	wb.WriteString(`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`)
	var wbRels bytes.Buffer
	wbRels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	wbRels.WriteString(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for i, sh := range sheets {
		fmt.Fprintf(&wb, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, xmlEsc(sh.name), i+1, i+1)
		fmt.Fprintf(&wbRels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1)
	}
	wb.WriteString(`</sheets></workbook>`)
	fmt.Fprintf(&wbRels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`, len(sheets)+1)
	if err := addFile("xl/workbook.xml", wb.Bytes()); err != nil {
		return err
	}
	if err := addFile("xl/_rels/workbook.xml.rels", wbRels.Bytes()); err != nil {
		return err
	}

	styles := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <fonts count="2">
    <font><sz val="11"/><name val="Calibri"/></font>
    <font><b/><sz val="11"/><color rgb="FFFFFFFF"/><name val="Calibri"/></font>
  </fonts>
  <fills count="3">
    <fill><patternFill patternType="none"/></fill>
    <fill><patternFill patternType="gray125"/></fill>
    <fill><patternFill patternType="solid"><fgColor rgb="FF1F4E78"/><bgColor indexed="64"/></patternFill></fill>
  </fills>
  <borders count="2">
    <border><left/><right/><top/><bottom/><diagonal/></border>
    <border><left style="thin"><color rgb="FFD9D9D9"/></left><right style="thin"><color rgb="FFD9D9D9"/></right><top style="thin"><color rgb="FFD9D9D9"/></top><bottom style="thin"><color rgb="FFD9D9D9"/></bottom><diagonal/></border>
  </borders>
  <cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>
  <cellXfs count="3">
    <xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>
    <xf numFmtId="0" fontId="1" fillId="2" borderId="1" xfId="0" applyFont="1" applyFill="1" applyBorder="1" applyAlignment="1"><alignment vertical="center" wrapText="1"/></xf>
    <xf numFmtId="0" fontId="0" fillId="0" borderId="1" xfId="0" applyBorder="1" applyAlignment="1"><alignment vertical="top" wrapText="1"/></xf>
  </cellXfs>
</styleSheet>`
	if err := addFile("xl/styles.xml", []byte(styles)); err != nil {
		return err
	}

	for i, sh := range sheets {
		if err := addFile(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1), buildSheetXML(sh)); err != nil {
			return err
		}
	}

	if err := zw.Close(); err != nil {
		return err
	}
	return os.WriteFile(outPath, buf.Bytes(), 0644)
}

func awardQualityColor(aQuality, fallbackColor int) int {
	switch {
	case aQuality >= 21:
		return 4
	case aQuality >= 16:
		return 3
	case aQuality >= 11:
		return 2
	case aQuality >= 6:
		return 1
	case aQuality >= 1:
		return 0
	default:
		return fallbackColor
	}
}

func resolveExportDSN(flagDSN string) (string, error) {
	if strings.TrimSpace(flagDSN) != "" {
		return flagDSN, nil
	}
	if envDSN := strings.TrimSpace(os.Getenv("DATABASE_URL")); envDSN != "" {
		return envDSN, nil
	}
	f, err := os.Open("docker/.env")
	if err != nil {
		return "", fmt.Errorf("cannot open docker/.env and DATABASE_URL is empty: %w", err)
	}
	defer f.Close()
	pass := ""
	port := "54322"
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			k = strings.TrimSpace(k)
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			switch k {
			case "POSTGRES_PASSWORD":
				pass = v
			case "POSTGRES_DIRECT_PORT":
				if v != "" {
					port = v
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	if pass == "" {
		return "", fmt.Errorf("POSTGRES_PASSWORD not found in docker/.env")
	}
	return fmt.Sprintf("postgres://postgres:%s@127.0.0.1:%s/postgres?sslmode=disable", url.QueryEscape(pass), port), nil
}

func main() {
	outPath := flag.String("out", "docs/Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx", "output xlsx file path")
	dsnFlag := flag.String("dsn", "", "PostgreSQL connection string")
	maxBoxID := flag.Int("max-box-id", 0, "optional max item_id filter for Sheet 1 (0 = all)")
	flag.Parse()

	dsn, err := resolveExportDSN(*dsnFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve dsn: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect db: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	awardRowsQuery := `
SELECT
  a.item_id::bigint,
  COALESCE(src.name, ''),
  REPLACE(COALESCE(src.description, ''), E'\n', ' '),
  a.award_id::bigint,
  CASE
    WHEN a.type = 29 THEN COALESCE(it.name, 'Item #' || a.award_id::text)
    WHEN a.type = 19 THEN COALESCE(eq.name, 'Trang bị #' || a.award_id::text)
    WHEN a.type = 33 THEN 'Danh hiệu: ' || COALESCE(tt.n, '#' || a.award_id::text)
    WHEN a.type = 12 THEN 'Pet: ' || COALESCE(cr.name, '#' || a.award_id::text)
    WHEN a.type = 30 AND a.award_id = 0 THEN 'Bạc'
    WHEN a.type = 30 AND a.award_id = 1 THEN 'Vàng'
    WHEN a.type = 30 AND a.award_id = 2 THEN 'Danh vọng'
    WHEN a.type = 30 AND a.award_id = 3 THEN 'Ngân Phiếu (Bạc khóa)'
    WHEN a.type = 30 AND a.award_id = 4 THEN 'Kim Phiếu (Vàng khóa)'
    WHEN a.type = 31 THEN 'Kinh nghiệm (EXP)'
    WHEN a.type = 35 AND a.award_id = 1 THEN 'Chiến tích'
    WHEN a.type = 35 AND a.award_id = 19 THEN 'Điểm Đấu Trường Thú'
    WHEN a.type = 35 AND a.award_id = 214 THEN 'Điểm Dũng Khí'
    WHEN a.type = 35 AND a.award_id = 219 THEN 'Điểm Anh Hùng'
    WHEN a.type = 35 AND a.award_id = 223 THEN 'Điểm Đổi Thưởng'
    WHEN a.type = 35 AND a.award_id = 227 THEN 'Kết Tinh Thần Dụ'
    WHEN a.type = 35 AND a.award_id = 229 THEN 'Dũng Khí Thạch'
    WHEN a.type = 35 AND a.award_id = 241 THEN 'Linh Lực'
    ELSE 'Phần thưởng loại ' || a.type::text
  END AS reward_name,
  COALESCE(a.quality, 0)::int,
  COALESCE(it.color, eq.color, src.color, -1)::int,
  a.count::bigint,
  COALESCE(src.t, -1)::bigint,
  a.rate::bigint,
  COALESCE((a.payload->>'guaranteed')::boolean, false),
  COALESCE((a.payload->>'choose')::boolean, false),
  COALESCE((a.payload->>'class_id')::int, 0)
FROM data.data_tbl_item_award a
JOIN data.data_tbl_item_template src ON src.id = a.item_id
LEFT JOIN data.data_tbl_item_template it ON a.type = 29 AND it.id = a.award_id
LEFT JOIN data.data_tbl_equipt_template eq ON a.type = 19 AND eq.id = a.award_id
LEFT JOIN data.data_tbl_title tt ON a.type = 33 AND tt.id = a.award_id
LEFT JOIN data.data_tbl_creature cr ON a.type = 12 AND cr.id = a.award_id
WHERE ($1 <= 0 OR a.item_id <= $1)
ORDER BY a.item_id, a.id;`

	rows1, err := conn.Query(ctx, awardRowsQuery, *maxBoxID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "query sheet1: %v\n", err)
		os.Exit(1)
	}
	var sheet1Rows [][]string
	awardedMap := make(map[int]bool)
	for rows1.Next() {
		var boxID, awardID, count, tSec, rate int64
		var aQuality, fallbackColor, classID int
		var boxName, boxDesc, rewardName string
		var guaranteed, choose bool
		if err := rows1.Scan(&boxID, &boxName, &boxDesc, &awardID, &rewardName, &aQuality, &fallbackColor, &count, &tSec, &rate, &guaranteed, &choose, &classID); err != nil {
			fmt.Fprintf(os.Stderr, "scan sheet1: %v\n", err)
			os.Exit(1)
		}
		awardedMap[int(boxID)] = true
		mech := fmt.Sprintf("Ngẫu nhiên (weight=%d)", rate)
		if choose {
			mech = "Tự chọn 1 vật phẩm (MultiItemPanel)"
		} else if guaranteed && classID > 0 {
			mech = "Nhận theo tộc tương ứng (100%)"
		} else if guaranteed {
			mech = "Nhận chắc chắn (100%)"
		}
		color := awardQualityColor(aQuality, fallbackColor)
		sheet1Rows = append(sheet1Rows, []string{
			fmt.Sprintf("%d", boxID),
			boxName,
			boxDesc,
			fmt.Sprintf("%d", awardID),
			rewardName,
			colorLabel(color),
			fmt.Sprintf("%d", count),
			durationLabel(tSec),
			mech,
		})
	}
	if err := rows1.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "iterate sheet1: %v\n", err)
		os.Exit(1)
	}
	rows1.Close()

	rows2Query := `
SELECT
  i.id,
  COALESCE(i.name, ''),
  i.type::int,
  i.kind::int,
  i.use_type::int,
  i.req_level::int,
  COALESCE(i.req_class, ''),
  COALESCE(MIN(s.gold) FILTER (WHERE s.sid IN (35,36,65,66,67,81,88,89) AND s.st = 0), 0)::bigint AS shop_gold,
  REPLACE(COALESCE(i.description, ''), E'\n', ' ')
FROM data.data_tbl_item_template i
LEFT JOIN data.data_tbl_shop_slot s ON s.item_id = i.id
GROUP BY i.id, i.name, i.type, i.kind, i.use_type, i.req_level, i.req_class, i.description
ORDER BY i.id;`

	rows2, err := conn.Query(ctx, rows2Query)
	if err != nil {
		fmt.Fprintf(os.Stderr, "query sheet2: %v\n", err)
		os.Exit(1)
	}
	var sheet2Rows [][]string
	for rows2.Next() {
		var id, tp, kind, useType, reqLv int
		var shopGold int64
		var name, reqClass, desc string
		if err := rows2.Scan(&id, &name, &tp, &kind, &useType, &reqLv, &reqClass, &shopGold, &desc); err != nil {
			fmt.Fprintf(os.Stderr, "scan sheet2: %v\n", err)
			os.Exit(1)
		}
		priceStr := "Không bán Shop Vàng"
		if shopGold > 0 {
			priceStr = fmt.Sprintf("%d Vàng", shopGold)
		}
		sheet2Rows = append(sheet2Rows, []string{
			fmt.Sprintf("%d", id),
			name,
			fmt.Sprintf("%d / %d", tp, kind),
			fmt.Sprintf("%d", reqLv),
			reqClass,
			priceStr,
			desc,
			classifyHandlerDesc(id, tp, useType, name, desc, awardedMap[id]),
		})
	}
	rows2.Close()

	sheets := []xlsxSheet{
		{
			name: "Tui_Qua_Va_Phan_Thuong",
			headers: []string{
				"ID Túi Quà", "Tên Túi Quà", "Mô Tả Túi Quà",
				"ID Vật Phẩm Rơi Ra", "Tên Vật Phẩm Rơi Ra", "Phẩm Chất (Màu)",
				"Số Lượng", "Thời Hạn (Ngày/Vĩnh viễn)", "Tỷ Lệ / Cơ Chế Mở",
			},
			widths: []int{12, 34, 52, 16, 36, 16, 10, 22, 24},
			rows:   sheet1Rows,
		},
		{
			name: "Danh_Sach_Vat_Pham_Server",
			headers: []string{
				"ID Vật Phẩm", "Tên Vật Phẩm (Tiếng Việt)", "Loại (Type/Kind)",
				"Cấp Độ Yêu Cầu", "Nghề Nghiệp", "Giá Shop Vàng",
				"Mô Tả Chi Tiết", "Tác Dụng / Cơ Chế Xử Lý Trong Server",
			},
			widths: []int{12, 34, 16, 14, 18, 18, 52, 42},
			rows:   sheet2Rows,
		},
	}

	if err := writeXLSX(*outPath, sheets); err != nil {
		fmt.Fprintf(os.Stderr, "write xlsx: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Exported %d award rows and %d server items to %s\n", len(sheet1Rows), len(sheet2Rows), *outPath)
}
