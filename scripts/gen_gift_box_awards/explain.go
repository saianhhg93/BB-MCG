// Console summary and the optional per-box TSV used while reviewing the matcher.
package main

import (
	"fmt"
	"strings"
)

func (w *world) rewardName(r reward) string {
	name := fmt.Sprintf("#%d", r.ID)
	switch r.Type {
	case typePet:
		name = w.petNames[r.ID]
	case typeEquip:
		if eq := w.equipByID[r.ID]; eq != nil {
			name = oneLine(eq.Name)
		}
	case typeItem:
		if it := w.itemByID[r.ID]; it != nil {
			name = oneLine(it.Name)
		}
	case typeMoney:
		name = map[int]string{0: "Bạc", 1: "Vàng", 2: "Danh Vọng", 3: "Ngân Phiếu", 4: "Kim Phiếu"}[r.ID]
	}
	return name
}

func (w *world) describeRow(row awardRow) string {
	text := fmt.Sprintf("%d×%s[%d:%d]", max(row.Count, 1), w.rewardName(row.reward), row.Type, row.ID)
	if row.Max > 0 {
		text = fmt.Sprintf("%d-%d×%s[%d:%d]", row.Min, row.Max, w.rewardName(row.reward), row.Type, row.ID)
	}
	if row.Quality > 0 {
		text += fmt.Sprintf(" q%d", row.Quality)
	}
	if row.Minutes > 0 {
		text += fmt.Sprintf(" hạn %d phút", row.Minutes)
	}
	switch {
	case row.Choose:
		text = "chọn " + text
	case row.Chance > 0:
		text = fmt.Sprintf("+%.2f%% %s", float64(row.Chance)/100, text)
	case !row.Sure:
		text = "rút " + text
	}
	return text
}

func renderExplain(w *world, a *audit) string {
	var b strings.Builder
	for _, d := range a.decisions {
		rows := make([]string, 0, len(d.rows))
		for _, row := range d.rows {
			rows = append(rows, w.describeRow(row))
		}
		fmt.Fprintf(&b, "%d\tG%d\t%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\n", int(d.item.ID), d.group, d.preserved, d.cost, d.source, oneLine(d.item.Name),
			oneLine(d.item.Description), strings.Join(rows, " | "), strings.Join(d.missing, " ; "), strings.Join(append(d.notes, d.near...), " ; "))
	}
	return b.String()
}

func renderSummary(a *audit) string {
	counts := make(map[int]int)
	preserved := 0
	for _, d := range a.decisions {
		if d.preserved != "" {
			preserved++
			continue
		}
		counts[d.group]++
	}
	var b strings.Builder
	fmt.Fprintf(&b, "boxes=%d preserved=%d untouched_non_boxes=%d cycles_removed=%d\n", len(a.decisions), preserved, a.untouched, len(a.cycles))
	for g := groupFashion; g <= groupDefault; g++ {
		fmt.Fprintf(&b, "group %d: %d\n", g, counts[g])
	}
	return b.String()
}
