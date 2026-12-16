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

type awardRow struct {
	itemID    int
	awardID   int
	awardType int
	count     int
}

var (
	countSuffixPattern = regexp.MustCompile(`\*(\d+)\b`)
	countPrefixPattern = regexp.MustCompile(`(?:mở nhận|nhận được|nhận|chứa|gồm)\s*:?\s*(\d+)\s+`)
)

func containsAny(s string, keywords []string) bool {
	for _, kw := range keywords {
		if strings.Contains(s, kw) {
			return true
		}
	}
	return false
}

func isGiftBoxCandidate(it itemEntry) bool {
	if it.useType != 1 {
		return false
	}
	if it.itemType != 508 && it.itemType != 509 && it.itemType != 550 {
		return false
	}
	if it.id == 6050 {
		return false
	}
	ln := strings.ToLower(it.name)
	ld := strings.ToLower(it.desc)

	if containsAny(ln, []string{
		"chứng nhận", "thẻ ly hôn", "thẻ hối cải", "bó hoa", "tiên hoa",
		"chìa khóa", "thẻ người tuyết", "ngân phiếu lễ", "hoàng kim lễ",
	}) {
		return false
	}

	if containsAny(ln+" "+ld, []string{"chọn nhận", "tự chọn", "1 trong", "mở chọn nhận", "chọn 1"}) {
		return false
	}

	if containsAny(ln, []string{"túi", "gói", "hộp", "rương", "lễ bao", "bảo rương", "bộ quà", "vip", "trứng", "mô hình", "huy chương"}) {
		return true
	}
	if containsAny(ld, []string{"mở túi", "mở nhận", "túi quà", "chứa nhiều phần quà"}) {
		return true
	}
	return false
}

func isPetBoxCandidate(it itemEntry, petNames []string) bool {
	ln := strings.ToLower(it.name)
	ld := strings.ToLower(it.desc)
	if containsAny(ln, []string{"nội đơn", "linh giáp", "thú thạch", "tăng trưởng pet", "tiến hóa", "yếu quyết", "kỹ năng pet", "điểm đấu pet", "thú cưỡi", "mộng mơ", "thời trang", "huy chương", "vip"}) {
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

func parseExplicitAwards(box itemEntry, sortedByNameLen []itemEntry) []awardRow {
	desc := box.desc
	if strings.TrimSpace(desc) == "" {
		return nil
	}
	ld := strings.ToLower(desc)
	if !containsAny(ld, []string{"mở nhận", "mở có thể nhận", "nhận:", "chứa ", "*"}) {
		return nil
	}

	var rows []awardRow
	seen := make(map[int]bool)
	remaining := ld

	for _, cand := range sortedByNameLen {
		if cand.id == box.id || len([]rune(cand.name)) < 6 {
			continue
		}
		lc := strings.ToLower(cand.name)
		idx := strings.Index(remaining, lc)
		if idx < 0 {
			continue
		}
		if seen[cand.id] {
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
			itemID:    box.id,
			awardID:   cand.id,
			awardType: 29,
			count:     count,
		})
		if len(rows) >= 6 {
			break
		}
	}
	return rows
}

func buildGenericThemeAwards(box itemEntry) []awardRow {
	ln := strings.ToLower(box.name)
	ld := strings.ToLower(box.desc)
	combined := ln + " " + ld

	switch {
	case strings.Contains(combined, "linh giáp"):
		return []awardRow{
			{itemID: box.id, awardID: 2335, awardType: 29, count: 4},
			{itemID: box.id, awardID: 2809, awardType: 29, count: 4},
		}
	case strings.Contains(combined, "yếu quyết") || strings.Contains(combined, "kỹ năng pet"):
		return []awardRow{
			{itemID: box.id, awardID: 406, awardType: 29, count: 2},
			{itemID: box.id, awardID: 964, awardType: 29, count: 2},
		}
	case strings.Contains(combined, "thú cưỡi") || strings.Contains(combined, "phi hành") || strings.Contains(combined, "cánh"):
		return []awardRow{
			{itemID: box.id, awardID: 6273, awardType: 29, count: 5},
			{itemID: box.id, awardID: 5, awardType: 29, count: 5},
		}
	case strings.Contains(combined, "nội đơn") || strings.Contains(combined, "thú thạch") || strings.Contains(combined, "tăng trưởng"):
		return []awardRow{
			{itemID: box.id, awardID: 1587, awardType: 29, count: 2},
			{itemID: box.id, awardID: 408, awardType: 29, count: 2},
		}
	case strings.Contains(combined, "bảo thạch") || strings.Contains(combined, "ngọc") || strings.Contains(combined, "mệnh hồn"):
		return []awardRow{
			{itemID: box.id, awardID: 55, awardType: 29, count: 2},
			{itemID: box.id, awardID: 57, awardType: 29, count: 2},
		}
	case strings.Contains(combined, "vip"):
		return []awardRow{
			{itemID: box.id, awardID: 1587, awardType: 29, count: 3},
			{itemID: box.id, awardID: 2809, awardType: 29, count: 5},
			{itemID: box.id, awardID: 1, awardType: 30, count: 50000},
		}
	case strings.Contains(combined, "danh hiệu") || strings.Contains(combined, "huy chương"):
		return []awardRow{
			{itemID: box.id, awardID: 3816, awardType: 29, count: 2},
			{itemID: box.id, awardID: 2, awardType: 30, count: 500},
		}
	default:
		return []awardRow{
			{itemID: box.id, awardID: 5, awardType: 29, count: 5},
			{itemID: box.id, awardID: 964, awardType: 29, count: 2},
			{itemID: box.id, awardID: 0, awardType: 30, count: 50000},
		}
	}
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

func main() {
	outPath := flag.String("out", "supabase/seeds/zz_generic_gift_box_awards.sql", "output SQL path")
	creaturesPath := flag.String("creatures", "", "TSV path of creature names (id, name)")
	flag.Parse()

	petNames, err := loadPetNames(*creaturesPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load creatures: %v\n", err)
		os.Exit(1)
	}

	var allItems []itemEntry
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
		allItems = append(allItems, itemEntry{
			id:       id,
			name:     strings.TrimSpace(parts[1]),
			itemType: itemType,
			color:    color,
			desc:     strings.TrimSpace(parts[5]),
			useType:  useType,
		})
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

	var awards []awardRow
	explicitBoxes := 0
	genericBoxes := 0
	for _, it := range allItems {
		if !isGiftBoxCandidate(it) || isPetBoxCandidate(it, petNames) {
			continue
		}
		explicit := parseExplicitAwards(it, sortedByNameLen)
		if len(explicit) > 0 {
			explicitBoxes++
			awards = append(awards, explicit...)
			continue
		}
		genericBoxes++
		awards = append(awards, buildGenericThemeAwards(it)...)
	}

	var out bytes.Buffer
	out.WriteString("-- Auto-generated item awards for explicit & generic gift boxes in Gold Shop.\n")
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
			sep := ","
			if i == end-1 {
				sep = ""
			}
			fmt.Fprintf(&out, "  (%d, %d, %d, %d, %d, 100, 0, 0, '{}'::jsonb)%s\n",
				awardRowID, a.itemID, a.awardID, a.awardType, a.count, sep)
			awardRowID++
		}
		out.WriteString("ON CONFLICT (id) DO UPDATE SET\n")
		out.WriteString("  item_id = EXCLUDED.item_id,\n")
		out.WriteString("  award_id = EXCLUDED.award_id,\n")
		out.WriteString("  type = EXCLUDED.type,\n")
		out.WriteString("  count = EXCLUDED.count,\n")
		out.WriteString("  rate = EXCLUDED.rate;\n\n")
	}
	out.WriteString("COMMIT;\n")

	if err := os.WriteFile(*outPath, out.Bytes(), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", *outPath, err)
		os.Exit(1)
	}

	fmt.Printf("Generated %d award rows for %d boxes (%d explicit, %d generic) into %s\n",
		len(awards), explicitBoxes+genericBoxes, explicitBoxes, genericBoxes, *outPath)
}
