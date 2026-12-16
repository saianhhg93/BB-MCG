// Full delta UPSERT importer for 86 Vietnamese XML tables from mcgame.beyonderluu.com into PostgreSQL and supabase/seeds.
package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type colMeta struct {
	name       string
	dataType   string
	notNull    bool
	hasDefault bool
}

type tableSchema struct {
	cols     map[string]colMeta
	normMap  map[string]string
	ordered  []colMeta
}

var activityViNames = map[int]string{
	0:  "Hoạt Động Hàng Ngày",
	1:  "Phúc Lợi Tháng",
	2:  "Thăng Cấp Tinh Tú",
	3:  "Hoạt Động Thử Nghiệm",
	4:  "Tích Lũy Tiêu Phí",
	5:  "Quà Đăng Nhập Hàng Ngày",
	6:  "Thương Nhân Thần Bí",
	7:  "Boss Thế Giới",
	8:  "Cửa Hàng Giới Hạn",
	9:  "Hoạt Động Server Mới",
	10: "Phúc Lợi Tân Thủ",
	11: "Quỹ Đầu Tư",
	12: "Hợp Thành Đặc Biệt",
	13: "Cửu Tầng Boss",
	14: "Xếp Bài May Mắn",
	15: "Boss Thế Giới II",
	16: "Đố Vui Trí Tuệ",
	17: "Chiến Trường Đối Kháng",
	18: "Mệnh Hồn Thú Cưng",
	19: "Cửa Hàng VIP",
	20: "Ủy Thác Tự Động",
	21: "Quay Số May Mắn",
	22: "Đấu Trường Đỉnh Cao",
	23: "Vòng Quay Rút Thưởng",
	24: "Tu Luyện Trận Pháp",
	25: "Trại Hè Sôi Động",
	26: "Huy Chương Thánh Giả",
	27: "Mê Trận Kỳ Ảo",
	28: "Sức Mạnh Tự Nhiên",
	29: "Sách Tiến Hóa",
	30: "Tìm Lại Phần Thưởng",
	31: "Đấu Trường Liên Server",
	32: "Tranh Bá PK",
	33: "Sự Kiện 11/11",
	34: "Viễn Chinh Vô Ưu",
	35: "Thiên Phú Thú Cưng",
	36: "Tụ Bảo Bồn",
	37: "Lật Bài May Mắn",
	38: "Kho Báu Huyễn Cảnh",
	39: "Ẩn Sĩ Độc Lạp",
	40: "Lật Bài Vượt Ải",
	41: "Quảng Trường Zuma",
	42: "Mộng Hồi Ma Lực",
	43: "Vùng Đất Thí Luyện",
	44: "Chiến Trường Tu La",
	45: "Mua Chung Siêu Rẻ",
	46: "Trò Chơi Mùa Hè",
	47: "Sự Kiện World Cup",
	48: "Ủy Thác Tự Động Mới",
	49: "Boss Hàng Ngày",
	50: "Máy Gắp Thú",
	51: "Lò Luyện Thần Bí",
	52: "Đặt Mua Đặc Quyền",
	53: "Giảm Giá Mãn Ngạch",
	54: "Hoàn Trả Mỗi Ngày",
	55: "Thị Trấn Bộ Ba",
	56: "Phúc Lợi Hàng Tháng",
	57: "Hắc Diệu Thạch Trận",
	58: "Chân Hồn Thú Cưng",
	59: "Thám Hiểm Bí Cảnh",
	60: "Chiến Trường Huyết Chiến",
	61: "Chiến Linh",
	62: "Tiền Tuyến Vui Vẻ",
	63: "Lễ Kỷ Niệm 8 Năm",
	64: "Ma Vật Tâm",
	65: "Điểm Danh Hàng Ngày",
	66: "Thủy Tinh Hoán Năng",
	67: "Điểm Thạch Thành Kim",
	68: "Kỳ Linh",
	69: "Thám Hiểm Mộ Kim",
	70: "Sự Kiện Lao Động",
	71: "Bảo Thạch Tụ Linh",
	72: "Huy Chương Thám Hiểm",
	73: "Trò Chơi Mùa Hè II",
	74: "Ma Lực Một Hạ",
	75: "Không Gian Điêu Khắc",
	76: "Giải Đấu PK",
	77: "Đấu Trường Thú Cưng",
	78: "Thông Báo Tiêu Phí",
	79: "Đại Hội Xếp Hình",
	80: "Khóa Học Đặc Huấn",
	81: "Tu Luyện Huyễn Ma Tháp",
	82: "Đồ Giám Ma Ấn",
	83: "Tháp Manh Sủng",
}

func camelToSnake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func stripUnderscoresLower(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), "_", "")
}

func sqlQuote(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, "\x00", "")
	s = strings.ReplaceAll(s, "'", "''")
	return "'" + s + "'"
}

func runPsqlQuery(container, query string) (string, error) {
	cmd := exec.Command("docker", "exec", "-i", container, "psql", "-U", "postgres", "-d", "postgres", "-t", "-A", "-c", query)
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out.String(), nil
}

func loadSchemas(container string) (map[string]*tableSchema, error) {
	q := `SELECT table_name, column_name, data_type, is_nullable, COALESCE(column_default, '')
FROM information_schema.columns
WHERE table_schema = 'data' AND table_name LIKE 'data_tbl_%'
ORDER BY table_name, ordinal_position;`
	raw, err := runPsqlQuery(container, q)
	if err != nil {
		return nil, err
	}
	schemas := make(map[string]*tableSchema)
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		if len(parts) != 5 {
			continue
		}
		tbl := parts[0]
		ts, ok := schemas[tbl]
		if !ok {
			ts = &tableSchema{
				cols:    make(map[string]colMeta),
				normMap: make(map[string]string),
			}
			schemas[tbl] = ts
		}
		m := colMeta{
			name:       parts[1],
			dataType:   parts[2],
			notNull:    parts[3] == "NO",
			hasDefault: parts[4] != "",
		}
		ts.cols[m.name] = m
		ts.normMap[stripUnderscoresLower(m.name)] = m.name
		ts.ordered = append(ts.ordered, m)
	}
	return schemas, nil
}

func loadExistingRows(container, tableName string) (map[int64]map[string]interface{}, error) {
	q := fmt.Sprintf("SELECT id, row_to_json(_row)::text FROM data.%s _row;", tableName)
	raw, err := runPsqlQuery(container, q)
	if err != nil {
		return nil, err
	}
	rows := make(map[int64]map[string]interface{})
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 2)
		if len(parts) != 2 {
			continue
		}
		idVal, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		if err != nil {
			continue
		}
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(parts[1]), &obj); err != nil {
			continue
		}
		rows[idVal] = obj
	}
	return rows, nil
}

func parseXMLRows(path string) ([]map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	var rows []map[string]string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return rows, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "r" {
			continue
		}
		row := make(map[string]string, len(se.Attr))
		for _, attr := range se.Attr {
			row[attr.Name.Local] = attr.Value
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func resolveColumn(ts *tableSchema, attr string) (colMeta, bool) {
	if c, ok := ts.cols[attr]; ok {
		return c, true
	}
	snake := camelToSnake(attr)
	if c, ok := ts.cols[snake]; ok {
		return c, true
	}
	if realName, ok := ts.normMap[stripUnderscoresLower(attr)]; ok {
		return ts.cols[realName], true
	}
	return colMeta{}, false
}

func isNumericType(dt string) bool {
	switch dt {
	case "numeric", "integer", "smallint", "bigint", "double precision", "real":
		return true
	}
	return false
}

func formatSQLLiteral(meta colMeta, raw string) (string, bool) {
	v := strings.TrimSpace(raw)
	if isNumericType(meta.dataType) {
		if v == "" {
			return "", false
		}
		if _, err := strconv.ParseFloat(v, 64); err != nil {
			return "", false
		}
		return v, true
	}
	if meta.dataType == "boolean" {
		if v == "" {
			return "", false
		}
		switch strings.ToLower(v) {
		case "1", "true", "t", "yes":
			return "true", true
		case "0", "false", "f", "no":
			return "false", true
		default:
			return "", false
		}
	}
	if meta.dataType == "jsonb" {
		if v == "" {
			return "", false
		}
		return sqlQuote(v) + "::jsonb", true
	}
	if meta.dataType == "timestamp with time zone" {
		if v == "" {
			return "", false
		}
		return sqlQuote(v) + "::timestamptz", true
	}
	return sqlQuote(strings.ReplaceAll(raw, "\r\n", "\n")), true
}

func zeroSQLLiteral(meta colMeta) string {
	if isNumericType(meta.dataType) {
		return "0"
	}
	switch meta.dataType {
	case "boolean":
		return "false"
	case "jsonb":
		return "'{}'::jsonb"
	case "timestamp with time zone":
		return "now()"
	default:
		return "''"
	}
}

func valuesEqual(meta colMeta, dbVal interface{}, xmlRaw string) bool {
	if dbVal == nil {
		return strings.TrimSpace(xmlRaw) == ""
	}
	if isNumericType(meta.dataType) {
		xf, err := strconv.ParseFloat(strings.TrimSpace(xmlRaw), 64)
		if err != nil {
			return true
		}
		var df float64
		switch v := dbVal.(type) {
		case float64:
			df = v
		case string:
			parsed, perr := strconv.ParseFloat(strings.TrimSpace(v), 64)
			if perr != nil {
				return false
			}
			df = parsed
		default:
			return false
		}
		return math.Abs(df-xf) < 1e-9
	}
	if meta.dataType == "boolean" {
		dbBool, ok := dbVal.(bool)
		if !ok {
			return false
		}
		xb := strings.ToLower(strings.TrimSpace(xmlRaw))
		xmlBool := xb == "1" || xb == "true" || xb == "t"
		return dbBool == xmlBool
	}
	dbStr := strings.ReplaceAll(fmt.Sprint(dbVal), "\r\n", "\n")
	xmlStr := strings.ReplaceAll(xmlRaw, "\r\n", "\n")
	return strings.TrimSpace(dbStr) == strings.TrimSpace(xmlStr)
}

func main() {
	xmlDir := flag.String("xml-dir", "tmp_vi_xml", "Directory containing downloaded XML files")
	seedOut := flag.String("seed-out", filepath.Join("supabase", "seeds", "z_vietnamese_deep_sync.sql"), "Output seed SQL file")
	container := flag.String("container", "supabase-db", "Postgres container name")
	apply := flag.Bool("apply", true, "Apply generated SQL to database")
	flag.Parse()

	schemas, err := loadSchemas(*container)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load DB schemas: %v\n", err)
		os.Exit(1)
	}

	entries, err := os.ReadDir(*xmlDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read %s: %v\n", *xmlDir, err)
		os.Exit(1)
	}

	var xmlFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".xml") && e.Name() != "index.xml" {
			xmlFiles = append(xmlFiles, e.Name())
		}
	}
	sort.Strings(xmlFiles)

	var sqlBuf bytes.Buffer
	sqlBuf.WriteString("-- Deep sync Vietnamese XML data from mcgame.beyonderluu.com (2026-12-14)\n")
	sqlBuf.WriteString("SET session_replication_role = replica;\nBEGIN;\n\n")

	totalInserted := 0
	totalUpdated := 0
	totalSkipped := 0
	tablesTouched := 0

	for _, fname := range xmlFiles {
		base := strings.TrimSuffix(fname, ".xml")
		tableName := "data_tbl_" + base
		ts, ok := schemas[tableName]
		if !ok {
			continue
		}
		if _, hasID := ts.cols["id"]; !hasID {
			continue
		}

		xmlRows, err := parseXMLRows(filepath.Join(*xmlDir, fname))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Parse %s error: %v\n", fname, err)
			os.Exit(1)
		}

		existingRows, err := loadExistingRows(*container, tableName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Load existing rows for %s error: %v\n", tableName, err)
			os.Exit(1)
		}

		tblIns := 0
		tblUpd := 0
		tblSkip := 0

		for _, xrow := range xmlRows {
			idVal, err := strconv.ParseInt(strings.TrimSpace(xrow["id"]), 10, 64)
			if err != nil {
				continue
			}

			dbRow, exists := existingRows[idVal]
			mapped := make(map[string]string)
			rawVals := make(map[string]string)

			var attrKeys []string
			for k := range xrow {
				if k != "id" {
					attrKeys = append(attrKeys, k)
				}
			}
			sort.Strings(attrKeys)

			for _, attr := range attrKeys {
				meta, found := resolveColumn(ts, attr)
				if !found || meta.name == "id" {
					continue
				}
				rawVal := xrow[attr]
				trimmed := strings.TrimSpace(rawVal)
				if meta.dataType == "text" && exists {
					existingVal := dbRow[meta.name]
					if existingVal != nil && strings.TrimSpace(fmt.Sprint(existingVal)) != "" {
						if trimmed == "" || strings.Contains(trimmed, "???") {
							continue
						}
					}
				}
				lit, valid := formatSQLLiteral(meta, rawVal)
				if !valid {
					continue
				}
				mapped[meta.name] = lit
				rawVals[meta.name] = rawVal
			}

			if !exists {
				for _, col := range ts.ordered {
					if col.name == "id" {
						continue
					}
					if _, present := mapped[col.name]; !present && col.notNull && !col.hasDefault {
						mapped[col.name] = zeroSQLLiteral(col)
					}
				}
			}

			if !exists {
				var colNames []string
				for k := range mapped {
					colNames = append(colNames, k)
				}
				sort.Strings(colNames)

				colsSQL := make([]string, 0, len(colNames)+1)
				valsSQL := make([]string, 0, len(colNames)+1)
				setSQL := make([]string, 0, len(colNames))

				colsSQL = append(colsSQL, `"id"`)
				valsSQL = append(valsSQL, strconv.FormatInt(idVal, 10))
				for _, cn := range colNames {
					qcn := fmt.Sprintf(`"%s"`, cn)
					colsSQL = append(colsSQL, qcn)
					valsSQL = append(valsSQL, mapped[cn])
					setSQL = append(setSQL, fmt.Sprintf("%s = EXCLUDED.%s", qcn, qcn))
				}

				if len(setSQL) > 0 {
					sqlBuf.WriteString(fmt.Sprintf(
						"INSERT INTO data.%s (%s) VALUES (%s) ON CONFLICT (id) DO UPDATE SET %s;\n",
						tableName, strings.Join(colsSQL, ", "), strings.Join(valsSQL, ", "), strings.Join(setSQL, ", "),
					))
				} else {
					sqlBuf.WriteString(fmt.Sprintf(
						"INSERT INTO data.%s (%s) VALUES (%s) ON CONFLICT (id) DO NOTHING;\n",
						tableName, strings.Join(colsSQL, ", "), strings.Join(valsSQL, ", "),
					))
				}
				tblIns++
				continue
			}

			var changedCols []string
			for colName := range mapped {
				meta := ts.cols[colName]
				if !valuesEqual(meta, dbRow[colName], rawVals[colName]) {
					changedCols = append(changedCols, colName)
				}
			}
			if len(changedCols) == 0 {
				tblSkip++
				continue
			}
			sort.Strings(changedCols)
			setSQL := make([]string, 0, len(changedCols))
			for _, cn := range changedCols {
				setSQL = append(setSQL, fmt.Sprintf(`"%s" = %s`, cn, mapped[cn]))
			}
			sqlBuf.WriteString(fmt.Sprintf(
				"UPDATE data.%s SET %s WHERE id = %d;\n",
				tableName, strings.Join(setSQL, ", "), idVal,
			))
			tblUpd++
		}

		if tblIns > 0 || tblUpd > 0 {
			tablesTouched++
			fmt.Printf("  %-28s xml=%5d ins=%4d upd=%4d skip=%5d\n", tableName, len(xmlRows), tblIns, tblUpd, tblSkip)
		}
		totalInserted += tblIns
		totalUpdated += tblUpd
		totalSkipped += tblSkip
	}

	sqlBuf.WriteString("\n-- Vietnamese names for data.data_tbl_activity (0..83)\n")
	actIDs := make([]int, 0, len(activityViNames))
	for id := range activityViNames {
		actIDs = append(actIDs, id)
	}
	sort.Ints(actIDs)
	for _, id := range actIDs {
		sqlBuf.WriteString(fmt.Sprintf("UPDATE data.data_tbl_activity SET name = %s WHERE id = %d;\n", sqlQuote(activityViNames[id]), id))
	}

	sqlBuf.WriteString("\nCOMMIT;\nSET session_replication_role = DEFAULT;\n")

	if err := os.MkdirAll(filepath.Dir(*seedOut), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir %s: %v\n", filepath.Dir(*seedOut), err)
		os.Exit(1)
	}
	if err := os.WriteFile(*seedOut, sqlBuf.Bytes(), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", *seedOut, err)
		os.Exit(1)
	}

	fmt.Printf("Generated %s (%d bytes): tables_touched=%d inserted=%d updated=%d skipped=%d activity_vi=%d\n",
		*seedOut, sqlBuf.Len(), tablesTouched, totalInserted, totalUpdated, totalSkipped, len(actIDs))

	if *apply {
		fmt.Println("Applying seed SQL to Postgres...")
		cmd := exec.Command("docker", "exec", "-i", *container, "psql", "-v", "ON_ERROR_STOP=1", "-U", "postgres", "-d", "postgres")
		cmd.Stdin = bytes.NewReader(sqlBuf.Bytes())
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "psql apply failed: %v\n%s\n", err, stderr.String())
			os.Exit(1)
		}
		fmt.Println("APPLIED_DEEP_SYNC_OK")
	}
}
