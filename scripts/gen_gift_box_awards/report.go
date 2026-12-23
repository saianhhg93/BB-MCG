// Markdown audit report: totals per group, default content, preserved boxes and everything left ambiguous.
package main

import (
	"fmt"
	"sort"
	"strings"
)

var groupTitles = map[int]string{
	groupFashion: "Thời trang / phi hành / cánh theo tên và thời hạn",
	groupChoose:  "Chọn 1 trong nhiều món (MultiItemPanel)",
	groupPet:     "Túi pet (pet chính 100%, quà phụ quay riêng)",
	groupList:    "Danh sách vật phẩm trong mô tả",
	groupName:    "Khớp theo tên túi",
	groupNested:  "Túi lồng túi",
	groupPaid:    "Túi trả phí",
	groupDefault: "Không ghi vật phẩm: 1 trong 4 loại mặc định",
}

func naturalGroup(d *decision) int {
	name := plainOf(d.item.Name)
	switch {
	case d.group > 0:
		return d.group
	case d.cost > 0:
		return groupPaid
	case fixedWingBoxes[int(d.item.ID)] != "":
		_, _, colored := stripColor(tokenize(d.item.Name))
		if colored || strings.Contains(name, "tu chon") {
			return groupChoose
		}
		return groupName
	}
	return 0
}

func renderReport(w *world, a *audit) string {
	var b strings.Builder
	b.WriteString("# FIX_43: Rà soát túi quà theo tên và mô tả\n\n")
	b.WriteString("File do `scripts/gen_gift_box_awards` sinh ra, không sửa tay. Chạy lại: `bin/gen_gift_box_awards.exe`.\n\n")
	writeTotals(&b, a)
	writeDefaults(&b, w, a)
	writeAssumptions(&b, a)
	writePaid(&b, w, a)
	writeBonus(&b, w, a)
	writeAmbiguous(&b, a)
	writePreserved(&b, a)
	writeAllBoxes(&b, w, a)
	return b.String()
}

func writeTotals(b *strings.Builder, a *audit) {
	written, kept := make(map[int]int), make(map[int]int)
	owned, preserved := 0, 0
	for _, d := range a.decisions {
		if d.preserved != "" {
			preserved++
			kept[naturalGroup(d)]++
			continue
		}
		owned++
		written[d.group]++
	}
	fmt.Fprintf(b, "## 1. Tổng quan\n\n- Túi, hộp, rương mở được: **%d**\n- Ghi lại nội dung: **%d**\n- Giữ nguyên: **%d**\n", len(a.decisions), owned, preserved)
	fmt.Fprintf(b, "- Vật phẩm thường có bảng thưởng, không phải túi, không đụng tới: **%d**\n- Dòng thưởng bị gỡ vì tạo vòng lặp: **%d**\n\n", a.untouched, len(a.cycles))
	b.WriteString("| Nhóm | Nội dung | Ghi lại | Giữ nguyên |\n|---:|---|---:|---:|\n")
	for g := groupFashion; g <= groupDefault; g++ {
		fmt.Fprintf(b, "| %d | %s | %d | %d |\n", g, groupTitles[g], written[g], kept[g])
	}
	fmt.Fprintf(b, "| – | Đã đúng từ các bản sửa trước, không xếp nhóm | 0 | %d |\n\n", kept[0])
	for _, line := range a.cycles {
		fmt.Fprintf(b, "- Vòng lặp đã gỡ: %s\n", line)
	}
}

func writeDefaults(b *strings.Builder, w *world, a *audit) {
	b.WriteString("## 2. ID thật của 4 loại mặc định (nhóm 8)\n\nMỗi lần mở quay đều 1 trong 4 loại, sau đó quay đều 1 món trong loại đó.\n\n")
	b.WriteString("| Loại | ID | Tên | Số lượng | quality |\n|---|---:|---|---:|---:|\n")
	for _, row := range a.defaults {
		qty := fmt.Sprintf("%d", max(row.Count, 1))
		if row.Max > 0 {
			qty = fmt.Sprintf("%d–%d", row.Min, row.Max)
		}
		fmt.Fprintf(b, "| %s | %d | %s | %s | %d |\n", row.Pool, row.ID, w.rewardName(row.reward), qty, row.Quality)
	}
	b.WriteString("\n")
}

func writeAssumptions(b *strings.Builder, a *audit) {
	fmt.Fprintf(b, "## 3. Giả định cần biết\n\n")
	fmt.Fprintf(b, "- Quà phụ \"có cơ hội / xác suất nhận\" không có tỷ lệ trong dữ liệu hay trong plan, nên dùng **%d%%** cho mỗi túi.\n", bonusChance/100)
	b.WriteString("- Túi chỉ có câu mô tả chung chung bị thay bằng nhóm 8, kể cả khi bảng thưởng cũ lấy từ file Excel gốc.\n")
	b.WriteString("- Số lượng \"lượng lớn, tối đa N\" quay đều từ mức tối thiểu (mặc định 1) tới N.\n")
	b.WriteString("- Các cách viết lệch với tên thật được ánh xạ theo bảng dưới; đích luôn được tra theo tên thật.\n\n")
	b.WriteString("| Chữ trong mô tả | Vật phẩm dùng |\n|---|---|\n")
	phrases := make([]string, 0, len(phraseAliases))
	for phrase := range phraseAliases {
		phrases = append(phrases, phrase)
	}
	sort.Strings(phrases)
	for _, phrase := range phrases {
		fmt.Fprintf(b, "| %s | %s |\n", phrase, phraseAliases[phrase])
	}
	b.WriteString("\n")
}

func rowsText(w *world, rows []awardRow, limit int) string {
	parts := make([]string, 0, limit+1)
	for i, row := range rows {
		if i == limit {
			parts = append(parts, fmt.Sprintf("… (%d dòng)", len(rows)))
			break
		}
		parts = append(parts, w.describeRow(row))
	}
	return strings.Join(parts, "; ")
}

func writePaid(b *strings.Builder, w *world, a *audit) {
	b.WriteString("## 4. Túi trả phí\n\nGiá lấy từ \"Cần dùng / Cần tiêu phí N Vàng để mở\"; \"giá gốc\" không bao giờ được dùng.\n\n")
	b.WriteString("| ID | Tên | Giá (vàng) | Nội dung |\n|---:|---|---:|---|\n")
	for _, d := range a.decisions {
		if d.cost <= 0 {
			continue
		}
		content := rowsText(w, d.rows, 3)
		if d.preserved != "" {
			content = "giữ nguyên: " + d.preserved
		} else if d.isDefault {
			content = "**nhóm 8, cần bạn duyệt nội dung**"
		}
		fmt.Fprintf(b, "| %d | %s | %d | %s |\n", int(d.item.ID), oneLine(d.item.Name), d.cost, content)
	}
	b.WriteString("\n")
}

func writeBonus(b *strings.Builder, w *world, a *audit) {
	b.WriteString("## 5. Túi có quà phụ quay riêng\n\n| ID | Tên | Nội dung |\n|---:|---|---|\n")
	for _, d := range a.decisions {
		for _, row := range d.rows {
			if row.Chance > 0 {
				fmt.Fprintf(b, "| %d | %s | %s |\n", int(d.item.ID), oneLine(d.item.Name), rowsText(w, d.rows, 6))
				break
			}
		}
	}
	b.WriteString("\n")
}

func writeAmbiguous(b *strings.Builder, a *audit) {
	b.WriteString("## 6. Tên khớp gần đúng, đã dùng\n\n| ID | Túi | Khớp |\n|---:|---|---|\n")
	for _, d := range a.decisions {
		if d.preserved == "" && len(d.near) > 0 {
			fmt.Fprintf(b, "| %d | %s | %s |\n", int(d.item.ID), oneLine(d.item.Name), strings.Join(d.near, "; "))
		}
	}
	b.WriteString("\n## 7. Phần trong mô tả không có vật phẩm tương ứng, bị bỏ qua\n\n| ID | Túi | Không khớp |\n|---:|---|---|\n")
	for _, d := range a.decisions {
		if d.preserved == "" && len(d.missing) > 0 {
			fmt.Fprintf(b, "| %d | %s | %s |\n", int(d.item.ID), oneLine(d.item.Name), strings.Join(d.missing, "; "))
		}
	}
	b.WriteString("\n## 8. Mô tả có nhắc nội dung nhưng không khớp vật phẩm nào, đang dùng nhóm 8\n\n")
	b.WriteString("Gồm mệnh hồn, phù văn, điểm và các loại không có template trong `data_tbl_item_template`.\n\n| ID | Túi | Mô tả |\n|---:|---|---|\n")
	for _, d := range a.decisions {
		if d.isDefault && d.preserved == "" && givesSomething.MatchString(plainOf(d.item.Description)) {
			fmt.Fprintf(b, "| %d | %s | %s |\n", int(d.item.ID), oneLine(d.item.Name), oneLine(d.item.Description))
		}
	}
	b.WriteString("\n")
}

func writePreserved(b *strings.Builder, a *audit) {
	counts := make(map[string][]string)
	for _, d := range a.decisions {
		if d.preserved != "" {
			counts[d.preserved] = append(counts[d.preserved], fmt.Sprintf("%d", int(d.item.ID)))
		}
	}
	reasons := make([]string, 0, len(counts))
	for reason := range counts {
		reasons = append(reasons, reason)
	}
	sort.Strings(reasons)
	b.WriteString("## 9. Túi giữ nguyên\n\n| Lý do | Số túi | ID |\n|---|---:|---|\n")
	for _, reason := range reasons {
		fmt.Fprintf(b, "| %s | %d | %s |\n", reason, len(counts[reason]), strings.Join(counts[reason], ", "))
	}
	b.WriteString("\n")
}

func writeAllBoxes(b *strings.Builder, w *world, a *audit) {
	b.WriteString("## 10. Nội dung mới của từng túi (trừ nhóm 8)\n\n| ID | Nhóm | Tên | Nguồn khớp | Nội dung |\n|---:|---:|---|---|---|\n")
	var defaults []string
	for _, d := range a.decisions {
		if d.preserved != "" {
			continue
		}
		if d.isDefault {
			defaults = append(defaults, fmt.Sprintf("%d", int(d.item.ID)))
			continue
		}
		fmt.Fprintf(b, "| %d | %d | %s | %s | %s |\n", int(d.item.ID), d.group, oneLine(d.item.Name), d.source, rowsText(w, d.rows, 12))
	}
	fmt.Fprintf(b, "\n## 11. Túi dùng nội dung mặc định (%d túi)\n\n%s\n", len(defaults), strings.Join(defaults, ", "))
}
