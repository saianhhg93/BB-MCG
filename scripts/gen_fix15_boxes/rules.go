// Mapping rules for FIX_15 missing boxes, title medals, currency packs, wings, flyers, skills, and special items.
package main

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var explicitTitleMedals = map[int]int{
	1290: 36,
	1291: 37,
	1292: 38,
	1707: 61,
	1708: 62,
	1709: 63,
	1869: 65,
	2945: 13,
	2988: 14,
	3572: 204,
	4082: 309,
	4087: 280,
	4088: 281,
	4089: 282,
	4090: 283,
	4101: 281,
	4102: 282,
	4103: 283,
	4145: 312,
	4968: 357,
	5349: 362,
	6474: 105,
	6530: 434,
	6531: 435,
	6532: 436,
}

var explicitBundles = map[int][]awardRow{
	1201: {
		{ItemID: 1201, AwardID: 324, Type: 29, Count: 1, Rate: 100, Payload: `{"guaranteed": true}`},
		{ItemID: 1201, AwardID: 325, Type: 29, Count: 1, Rate: 100, Payload: `{"guaranteed": true}`},
		{ItemID: 1201, AwardID: 326, Type: 29, Count: 6, Rate: 100, Payload: `{"guaranteed": true}`},
	},
	1400: {
		{ItemID: 1400, AwardID: 961, Type: 29, Count: 3, Rate: 100, Payload: `{"guaranteed": true}`},
		{ItemID: 1400, AwardID: 962, Type: 29, Count: 3, Rate: 100, Payload: `{"guaranteed": true}`},
		{ItemID: 1400, AwardID: 964, Type: 29, Count: 3, Rate: 100, Payload: `{"guaranteed": true}`},
	},
	1498: {
		{ItemID: 1498, AwardID: 1140, Type: 29, Count: 3, Rate: 100, Payload: `{"guaranteed": true}`},
		{ItemID: 1498, AwardID: 329, Type: 29, Count: 3, Rate: 100, Payload: `{"guaranteed": true}`},
		{ItemID: 1498, AwardID: 128, Type: 29, Count: 2, Rate: 100, Payload: `{"guaranteed": true}`},
	},
	1791: {{ItemID: 1791, AwardID: 223, Type: 35, Count: 1000, Rate: 100, Payload: `{"guaranteed": true}`}},
	1804: {{ItemID: 1804, AwardID: 223, Type: 35, Count: 10000, Rate: 100, Payload: `{"guaranteed": true}`}},
	2792: {{ItemID: 2792, AwardID: 223, Type: 35, Count: 500, Rate: 100, Payload: `{"guaranteed": true}`}},
	6612: {{ItemID: 6612, AwardID: 223, Type: 35, Count: 680, Rate: 100, Payload: `{"guaranteed": true}`}},
	3179: {{ItemID: 3179, AwardID: 223, Type: 35, Count: 10, Rate: 100, Payload: `{"guaranteed": true}`}},
	3180: {{ItemID: 3180, AwardID: 223, Type: 35, Count: 50, Rate: 100, Payload: `{"guaranteed": true}`}},
	3181: {{ItemID: 3181, AwardID: 223, Type: 35, Count: 100, Rate: 100, Payload: `{"guaranteed": true}`}},
	5269: {{ItemID: 5269, AwardID: 219, Type: 35, Count: 100, Rate: 100, Payload: `{"guaranteed": true}`}},
	3182: {{ItemID: 3182, AwardID: 1, Type: 30, Count: 100, Rate: 100, Payload: `{"guaranteed": true}`}},
	3183: {{ItemID: 3183, AwardID: 1, Type: 30, Count: 500, Rate: 100, Payload: `{"guaranteed": true}`}},
	3184: {{ItemID: 3184, AwardID: 1, Type: 30, Count: 1000, Rate: 100, Payload: `{"guaranteed": true}`}},
	4976: {{ItemID: 4976, AwardID: 1, Type: 30, Count: 10, Rate: 100, Payload: `{"guaranteed": true}`}},
	2693: {{ItemID: 2693, AwardID: 4, Type: 30, Count: 888, Rate: 100, Payload: `{"guaranteed": true}`}},
	2790: {{ItemID: 2790, AwardID: 4, Type: 30, Count: 5000, Rate: 100, Payload: `{"guaranteed": true}`}},
	2791: {{ItemID: 2791, AwardID: 4, Type: 30, Count: 80000, Rate: 100, Payload: `{"guaranteed": true}`}},
	3436: {{ItemID: 3436, AwardID: 4, Type: 30, Count: 300, Rate: 100, Payload: `{"guaranteed": true}`}},
	3840: {{ItemID: 3840, AwardID: 4, Type: 30, Count: 88, Rate: 100, Payload: `{"guaranteed": true}`}},
	3841: {{ItemID: 3841, AwardID: 4, Type: 30, Count: 188, Rate: 100, Payload: `{"guaranteed": true}`}},
	3842: {{ItemID: 3842, AwardID: 4, Type: 30, Count: 288, Rate: 100, Payload: `{"guaranteed": true}`}},
	3843: {{ItemID: 3843, AwardID: 4, Type: 30, Count: 588, Rate: 100, Payload: `{"guaranteed": true}`}},
	3844: {{ItemID: 3844, AwardID: 4, Type: 30, Count: 1888, Rate: 100, Payload: `{"guaranteed": true}`}},
	5341: {{ItemID: 5341, AwardID: 4, Type: 30, Count: 600, Rate: 100, Payload: `{"guaranteed": true}`}},
	4184: {
		{ItemID: 4184, AwardID: 1367, Type: 29, Count: 5, Rate: 100, Payload: `{"guaranteed": true}`},
		{ItemID: 4184, AwardID: 964, Type: 29, Count: 3, Rate: 100, Payload: `{"guaranteed": true}`},
		{ItemID: 4184, AwardID: 4, Type: 30, Count: 500, Rate: 100, Payload: `{"guaranteed": true}`},
	},
	3761: {
		{ItemID: 3761, AwardID: 3740, Type: 29, Count: 50, Rate: 4000, Payload: `{}`},
		{ItemID: 3761, AwardID: 3740, Type: 29, Count: 100, Rate: 3000, Payload: `{}`},
		{ItemID: 3761, AwardID: 3740, Type: 29, Count: 200, Rate: 1800, Payload: `{}`},
		{ItemID: 3761, AwardID: 3740, Type: 29, Count: 500, Rate: 900, Payload: `{}`},
		{ItemID: 3761, AwardID: 3740, Type: 29, Count: 1000, Rate: 300, Payload: `{}`},
	},
	4611: {{ItemID: 4611, AwardID: 3740, Type: 29, Count: 100, Rate: 100, Payload: `{"guaranteed": true}`}},
	4984: {{ItemID: 4984, AwardID: 3740, Type: 29, Count: 30, Rate: 100, Payload: `{"guaranteed": true}`}},
	5040: {{ItemID: 5040, AwardID: 3740, Type: 29, Count: 100, Rate: 100, Payload: `{"guaranteed": true}`}},
	6475: {{ItemID: 6475, AwardID: 3740, Type: 29, Count: 50, Rate: 100, Payload: `{"guaranteed": true}`}},
	2829: {
		{ItemID: 2829, AwardID: 1675, Type: 19, Count: 1, Rate: 2500, Quality: 6, Payload: `{}`},
		{ItemID: 2829, AwardID: 1676, Type: 19, Count: 1, Rate: 2500, Quality: 6, Payload: `{}`},
		{ItemID: 2829, AwardID: 1677, Type: 19, Count: 1, Rate: 2500, Quality: 6, Payload: `{}`},
		{ItemID: 2829, AwardID: 1678, Type: 19, Count: 1, Rate: 2500, Quality: 6, Payload: `{}`},
	},
	3376: {
		{ItemID: 3376, AwardID: 1676, Type: 19, Count: 1, Rate: 100, Quality: 11, Payload: `{"choose": true}`},
		{ItemID: 3376, AwardID: 1677, Type: 19, Count: 1, Rate: 100, Quality: 11, Payload: `{"choose": true}`},
		{ItemID: 3376, AwardID: 1678, Type: 19, Count: 1, Rate: 100, Quality: 11, Payload: `{"choose": true}`},
	},
	3377: {
		{ItemID: 3377, AwardID: 1676, Type: 19, Count: 1, Rate: 100, Quality: 16, Payload: `{"choose": true}`},
		{ItemID: 3377, AwardID: 1677, Type: 19, Count: 1, Rate: 100, Quality: 16, Payload: `{"choose": true}`},
		{ItemID: 3377, AwardID: 1678, Type: 19, Count: 1, Rate: 100, Quality: 16, Payload: `{"choose": true}`},
	},
	6065: {{ItemID: 6065, AwardID: 227, Type: 35, Count: 100, Rate: 100, Payload: `{"guaranteed": true}`}},
	2992: {{ItemID: 2992, AwardID: 0, Type: 31, Count: 20000, Rate: 100, Payload: `{"guaranteed": true}`}},
	2993: {{ItemID: 2993, AwardID: 0, Type: 31, Count: 50000, Rate: 100, Payload: `{"guaranteed": true}`}},
	2994: {{ItemID: 2994, AwardID: 0, Type: 31, Count: 100000, Rate: 100, Payload: `{"guaranteed": true}`}},
	7281: {{ItemID: 7281, AwardID: 7280, Type: 29, Count: 1, Rate: 100, Payload: `{"guaranteed": true}`}},
}

var numExtractRe = regexp.MustCompile(`(\d+)`)

func findTitleForMedal(it itemTpl, titles []titleTpl) int {
	if tid, ok := explicitTitleMedals[it.ID]; ok {
		return tid
	}
	combined := normVN(it.Name + " " + it.Desc)
	bestID := 0
	bestLen := 0
	for _, t := range titles {
		tn := strings.TrimSpace(normVN(t.Name))
		if len([]rune(tn)) < 4 {
			continue
		}
		if strings.Contains(combined, " "+tn+" ") && len([]rune(tn)) > bestLen {
			bestID = t.ID
			bestLen = len([]rune(tn))
		}
	}
	if bestID > 0 {
		return bestID
	}
	cleanName := strings.TrimSpace(normVN(strings.NewReplacer(
		"Huy Chương", "", "Huy chương", "", "Cúp Thủy Tinh", "",
		"Danh Hiệu", "", "Danh hiệu", "", "Nhẫn Kết Hôn", "",
	).Replace(it.Name)))
	for _, t := range titles {
		tn := strings.TrimSpace(normVN(t.Name))
		if len([]rune(tn)) >= 4 && len([]rune(cleanName)) >= 4 && (strings.Contains(tn, cleanName) || strings.Contains(cleanName, tn)) {
			return t.ID
		}
	}
	return 14
}

func isMedalOrTitleItem(it itemTpl) bool {
	ln := strings.ToLower(it.Name)
	if strings.Contains(ln, "túi") || strings.Contains(ln, "hộp") || strings.Contains(ln, "gói") || strings.Contains(ln, "rương") || strings.Contains(ln, "mảnh vỡ") {
		return false
	}
	return strings.Contains(ln, "huy chương") || strings.Contains(ln, "cúp thủy tinh") || strings.Contains(ln, "danh hiệu") || strings.Contains(ln, "nhẫn kết hôn")
}

func isDedicatedSpecialHandler(it itemTpl) bool {
	if it.ID == 6050 || it.ID == 1311 || it.ID == 2810 {
		return true
	}
	ln := strings.ToLower(it.Name)
	ld := strings.ToLower(it.Desc)
	if strings.HasPrefix(ln, "ma tâm (") {
		return true
	}
	if strings.Contains(ln, "mảnh vỡ") && (strings.Contains(ln, "festival") || strings.Contains(ld, "đổi lấy danh hiệu")) {
		return true
	}
	if strings.Contains(ln, "chứng nhận") && (strings.Contains(ld, "chứng nhận thăng cấp") || strings.Contains(ld, "chứng nhận phổ cập") || strings.Contains(ld, "tư cách thăng") || strings.Contains(ld, "giấy chứng nhận")) {
		return true
	}
	if strings.HasPrefix(ln, "thời trang ") {
		return true
	}
	return false
}

func parsePetQuality(desc string) int {
	ld := strings.ToLower(desc)
	switch {
	case strings.Contains(ld, "2.5") || strings.Contains(ld, "cam"):
		return 25
	case strings.Contains(ld, "1.9") || strings.Contains(ld, "2.0") || strings.Contains(ld, "tím"):
		return 19
	case strings.Contains(ld, "1.5") || strings.Contains(ld, "xanh dương") || strings.Contains(ld, "lam"):
		return 15
	case strings.Contains(ld, "1.4") || strings.Contains(ld, "1.3") || strings.Contains(ld, "lục"):
		return 13
	default:
		return 15
	}
}

func buildRedEnvelopePool(boxID int) []awardRow {
	return []awardRow{
		{ItemID: boxID, AwardID: 3, Type: 30, Count: 50000, Rate: 4000, Payload: `{}`},
		{ItemID: boxID, AwardID: 3, Type: 30, Count: 100000, Rate: 3000, Payload: `{}`},
		{ItemID: boxID, AwardID: 3, Type: 30, Count: 300000, Rate: 1500, Payload: `{}`},
		{ItemID: boxID, AwardID: 4, Type: 30, Count: 50, Rate: 1000, Payload: `{}`},
		{ItemID: boxID, AwardID: 4, Type: 30, Count: 200, Rate: 500, Payload: `{}`},
	}
}

func buildFix15Awards(
	items []itemTpl,
	itemMap map[int]itemTpl,
	equips []equipTpl,
	creatures []creatureTpl,
	titles []titleTpl,
	existingBoxes map[int]bool,
	wrongMedalBoxes map[int]bool,
) ([]int, []awardRow) {
	var deleteIDs []int
	var rows []awardRow

	var feather4, feather5, skillItems, flyerEquips, mountBoxes, medalItems, artifactEquips []int
	for _, it := range items {
		ln := strings.ToLower(it.Name)
		if strings.Contains(ln, "lông vũ") && strings.Contains(ln, "4") && !strings.Contains(ln, "túi") {
			feather4 = append(feather4, it.ID)
		}
		if strings.Contains(ln, "lông vũ") && strings.Contains(ln, "5") && !strings.Contains(ln, "túi") {
			feather5 = append(feather5, it.ID)
		}
		if it.Type == 505 || it.Type == 506 {
			skillItems = append(skillItems, it.ID)
		}
		if strings.Contains(ln, "túi quà") && strings.Contains(ln, "thú cưỡi") && it.ID != 6632 {
			mountBoxes = append(mountBoxes, it.ID)
		}
		if strings.HasPrefix(ln, "huy chương ") && !strings.Contains(ln, "túi") && !strings.Contains(ln, "mảnh") {
			medalItems = append(medalItems, it.ID)
		}
	}
	for _, eq := range equips {
		if eq.Type == 1301 || eq.Type == 1302 || eq.Position == 23 {
			flyerEquips = append(flyerEquips, eq.ID)
		}
		if eq.Type == 101 && eq.Color >= 2 && eq.ReqLevel >= 50 {
			artifactEquips = append(artifactEquips, eq.ID)
		}
	}

	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })

	matchItemsInDesc := func(it itemTpl) []int {
		dn := normVN(it.Desc)
		var matched []int
		seen := make(map[int]bool)
		for _, cand := range items {
			if cand.ID == it.ID {
				continue
			}
			cn := strings.TrimSpace(normVN(cand.Name))
			if len([]rune(cn)) < 6 {
				continue
			}
			if strings.Contains(dn, " "+cn+" ") && !seen[cand.ID] {
				seen[cand.ID] = true
				matched = append(matched, cand.ID)
			}
		}
		return matched
	}

	matchCreaturesInText := func(it itemTpl) []int {
		txt := normVN(it.Name + " " + it.Desc)
		var matched []int
		seen := make(map[int]bool)
		for _, c := range creatures {
			cn := strings.TrimSpace(normVN(c.Name))
			if len([]rune(cn)) < 4 {
				continue
			}
			if strings.Contains(txt, " "+cn+" ") && !seen[c.ID] {
				seen[c.ID] = true
				matched = append(matched, c.ID)
			}
		}
		return matched
	}

	for _, it := range items {
		if it.ID <= 1474 && existingBoxes[it.ID] && it.ID != 1201 {
			continue
		}
		if isDedicatedSpecialHandler(it) {
			continue
		}

		needReplace := wrongMedalBoxes[it.ID] || it.ID == 1201
		if _, hasExplicit := explicitBundles[it.ID]; hasExplicit && existingBoxes[it.ID] && it.ID > 1474 {
			needReplace = true
		}

		if existingBoxes[it.ID] && !needReplace {
			continue
		}
		if existingBoxes[it.ID] && needReplace {
			deleteIDs = append(deleteIDs, it.ID)
		}

		if bundle, ok := explicitBundles[it.ID]; ok {
			rows = append(rows, bundle...)
			continue
		}

		if isMedalOrTitleItem(it) {
			tid := findTitleForMedal(it, titles)
			rows = append(rows, awardRow{
				ItemID:  it.ID,
				AwardID: tid,
				Type:    33,
				Count:   1,
				Rate:    100,
				Payload: `{"guaranteed": true}`,
			})
			continue
		}

		if it.UseType != 1 || (it.Type != 508 && it.Type != 509 && it.Type != 550 && it.Type != 500) {
			continue
		}
		if it.Type == 500 && !strings.Contains(strings.ToLower(it.Name), "huy chương") {
			continue
		}

		ln := strings.ToLower(it.Name)
		ld := strings.ToLower(it.Desc)
		isChoose := strings.Contains(ln, "chọn") || strings.Contains(ld, "chọn") || strings.Contains(ld, "1 trong")

		if strings.Contains(ln, "lì xì") || strings.Contains(ln, "phong bao") {
			rows = append(rows, buildRedEnvelopePool(it.ID)...)
			continue
		}

		if strings.Contains(ln, "lông vũ") && strings.Contains(ln, "4") && len(feather4) > 0 {
			for _, fid := range feather4 {
				rows = append(rows, awardRow{ItemID: it.ID, AwardID: fid, Type: 29, Count: 1, Rate: 100, Payload: `{"choose": true}`})
			}
			continue
		}
		if strings.Contains(ln, "lông vũ") && strings.Contains(ln, "5") && len(feather5) > 0 {
			for _, fid := range feather5 {
				rows = append(rows, awardRow{ItemID: it.ID, AwardID: fid, Type: 29, Count: 1, Rate: 100, Payload: `{"choose": true}`})
			}
			continue
		}
		if it.ID == 4100 || it.ID == 4970 {
			matched := matchItemsInDesc(it)
			if len(matched) > 0 {
				for _, mid := range matched {
					rows = append(rows, awardRow{ItemID: it.ID, AwardID: mid, Type: 29, Count: 1, Rate: 100, Payload: `{"choose": true}`})
				}
				continue
			}
			for i := 0; i < len(flyerEquips) && i < 12; i++ {
				rows = append(rows, awardRow{ItemID: it.ID, AwardID: flyerEquips[i], Type: 19, Count: 1, Rate: 100, Quality: 16, Payload: `{"choose": true}`})
			}
			continue
		}
		if it.ID == 6632 && len(mountBoxes) > 0 {
			for i := 0; i < len(mountBoxes) && i < 12; i++ {
				rows = append(rows, awardRow{ItemID: it.ID, AwardID: mountBoxes[i], Type: 29, Count: 1, Rate: 100, Payload: `{"choose": true}`})
			}
			continue
		}
		if it.ID == 3490 || it.ID == 3570 || it.ID == 4873 {
			for i := 0; i < len(artifactEquips) && i < 15; i++ {
				rows = append(rows, awardRow{ItemID: it.ID, AwardID: artifactEquips[i], Type: 19, Count: 1, Rate: 1000, Quality: 16, Payload: `{}`})
			}
			continue
		}
		if it.ID == 4785 || it.ID == 4961 || it.ID == 4962 || it.ID == 4963 || it.ID == 5899 || it.ID == 6897 {
			matched := matchItemsInDesc(it)
			if len(matched) > 0 {
				for _, mid := range matched {
					rows = append(rows, awardRow{ItemID: it.ID, AwardID: mid, Type: 29, Count: 1, Rate: 100, Payload: `{"choose": true}`})
				}
				continue
			}
			for i := 0; i < len(medalItems) && i < 8; i++ {
				rows = append(rows, awardRow{ItemID: it.ID, AwardID: medalItems[i], Type: 29, Count: 1, Rate: 100, Payload: `{"choose": true}`})
			}
			continue
		}

		matchedPets := matchCreaturesInText(it)
		if len(matchedPets) > 0 && (strings.Contains(ln, "pet") || strings.Contains(ln, "thần thú") || strings.Contains(ln, "tinh linh") || strings.Contains(ln, "trứng") || strings.Contains(ld, "pet")) {
			pq := parsePetQuality(it.Desc)
			payload := `{}`
			rate := 10000 / len(matchedPets)
			if isChoose && len(matchedPets) > 1 {
				payload = `{"choose": true}`
				rate = 100
			} else if len(matchedPets) == 1 {
				payload = `{"guaranteed": true}`
				rate = 100
			}
			for _, cid := range matchedPets {
				rows = append(rows, awardRow{ItemID: it.ID, AwardID: cid, Type: 12, Count: 1, Rate: rate, Quality: pq, Payload: payload})
			}
			continue
		}

		matchedItems := matchItemsInDesc(it)
		if len(matchedItems) > 0 {
			payload := `{}`
			rate := 10000 / len(matchedItems)
			if isChoose && len(matchedItems) > 1 {
				payload = `{"choose": true}`
				rate = 100
			} else if len(matchedItems) == 1 {
				payload = `{"guaranteed": true}`
				rate = 100
			}
			for _, mid := range matchedItems {
				rows = append(rows, awardRow{ItemID: it.ID, AwardID: mid, Type: 29, Count: 1, Rate: rate, Payload: payload})
			}
			continue
		}

		if strings.Contains(ln, "sách kỹ năng") && len(skillItems) > 0 {
			for i := 0; i < len(skillItems) && i < 12; i++ {
				rows = append(rows, awardRow{ItemID: it.ID, AwardID: skillItems[i], Type: 29, Count: 1, Rate: 100, Payload: `{"choose": true}`})
			}
			continue
		}

		if strings.Contains(ln, "túi") || strings.Contains(ln, "hộp") || strings.Contains(ln, "rương") || strings.Contains(ln, "gói") || strings.Contains(ln, "lễ") || strings.Contains(ln, "kết tinh") || strings.Contains(ln, "cánh") {
			rows = append(rows,
				awardRow{ItemID: it.ID, AwardID: 3, Type: 30, Count: 100000, Rate: 5000, Payload: `{}`},
				awardRow{ItemID: it.ID, AwardID: 4, Type: 30, Count: 100, Rate: 5000, Payload: `{}`},
			)
		}
	}

	_ = itemMap
	_ = numExtractRe
	_ = strconv.Itoa
	_ = fmt.Sprintf
	return deleteIDs, rows
}
