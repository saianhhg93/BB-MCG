// Decides which templates are openable boxes and which existing award sets must stay untouched.
package main

import (
	"fmt"
	"strings"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	awardExp         = 31
	awardTitle       = 33
	awardPoints      = 35
	awardMedal       = 36
	awardFairy       = 86
	genericSharedMin = 40
)

var (
	nonBoxHeads = []string{
		"chia khoa", "bua", "the", "huy chuong", "trung", "cong thuc", "thiep", "phao", "hat giong", "vien co than binh",
		"dieu hanh", "ma tam", "hon", "sach", "cuon", "chung nhan", "tui buu kien", "danh hieu", "ket tinh", "manh", "ky thach",
	}
	openingPhrases   = []string{"mo tui", "mo bao ruong", "mo bao li xi", "mo tui qua"}
	contentPhrases   = []string{"chua ", "mo nhan", "mo chon", "chon nhan", "su dung nhan", "mo ra nhan", "mo co the nhan", "mo ngau nhien nhan", "tu chon nhan"}
	fixedWingBoxes   = map[int]string{2829: "FIX_33", 2840: "FIX_33", 3000: "FIX_33", 3376: "FIX_33", 3377: "FIX_33", 3502: "FIX_33", 3846: "FIX_33", 4085: "FIX_33", 4606: "FIX_33", 5032: "FIX_33", 5033: "FIX_33", 3859: "FIX_32"}
	fix44Boxes       = map[int]bool{845: true, 996: true, 997: true, 1068: true, 1069: true, 1106: true, 1107: true, 1108: true, 1109: true, 1110: true}
	fix46Boxes       = map[int]bool{
		1186: true, 1187: true, 1188: true, 1206: true, 1207: true, 1208: true, 1209: true, 1210: true, 1211: true, 1308: true,
		1327: true, 3712: true, 3713: true, 3714: true, 3715: true, 3716: true, 3717: true, 3718: true, 4084: true, 4793: true,
		4803: true, 4804: true, 4805: true, 6492: true, 6632: true, 6635: true, 6636: true, 6719: true, 6995: true, 7031: true, 7292: true, 7298: true,
		6247: true, 6813: true, 6999: true, 7009: true, 7017: true, 7018: true, 7032: true, 7052: true, 7222: true,
	}
	requestedDefault = map[int]bool{6: true, 194: true, 847: true}
)

func isPaidName(name string) bool {
	return strings.ContainsAny(name, "【") && strings.Contains(plainOf(name), " phi")
}

func (c *classifier) isBox(it *models.ItemTemplateTemplate) bool {
	if !isPackageType(it) || int(it.UseType) != 1 {
		return false
	}
	name := plainOf(it.Name)
	if isPaidName(it.Name) || appitem.PackageOpenCost(it) > 0 {
		return true
	}
	if hasHead(name, containerHeads) {
		return !hasHead(name, []string{"tui buu kien"})
	}
	desc := plainOf(it.Description)
	if c.isTimedFashion(it) {
		return true
	}
	hasContent := false
	for _, phrase := range contentPhrases {
		hasContent = hasContent || strings.HasPrefix(desc+" ", phrase)
	}
	if hasHead(name, nonBoxHeads) {
		return false
	}
	if hasContent {
		return true
	}
	for _, phrase := range openingPhrases {
		if strings.Contains(plainOf(it.Info)+" "+desc, phrase) {
			return true
		}
	}
	return false
}

func (c *classifier) isTimedFashion(it *models.ItemTemplateTemplate) bool {
	e := c.idx.exact[joinWords(tokenize(cleanName(it.Name)))]
	return e != nil && e.rewards[0].Type == typeEquip && (e.kind == kindFashion || e.kind == kindFlight || e.kind == kindWing)
}

func rowTypes(rows []*models.ItemAwardTemplate) map[int]int {
	types := make(map[int]int)
	for _, row := range rows {
		types[int(row.Type)]++
	}
	return types
}

func (c *classifier) lockedReason(it *models.ItemTemplateTemplate) string {
	if reason := appitem.PackageRuntimeReason(it); reason != "" {
		return reason
	}
	if fix, ok := fixedWingBoxes[int(it.ID)]; ok {
		return "túi cánh " + fix
	}
	if fix44Boxes[int(it.ID)] {
		return "túi tân thủ / trang bị (FIX_44)"
	}
	if fix46Boxes[int(it.ID)] {
		return "đục lỗ, nguyên liệu, lễ hội, thú cưỡi, phi hành, pha lê, Cải Lão Hoàn Đồng, 11/11, Túi Cánh Tím (FIX_46)"
	}
	rows := c.w.originalAwards(int(it.ID))
	types := rowTypes(rows)
	switch {
	case types[awardFairy] > 0:
		return "Tinh Linh (FIX_33)"
	case types[awardTitle] > 0:
		return "danh hiệu (FIX_15)"
	case types[awardMedal] > 0:
		return "ấn chương (FIX_15)"
	case types[awardExp] > 0:
		return "kinh nghiệm (FIX_15)"
	case types[awardPoints] > 0:
		return "điểm thưởng / dũng khí (FIX_15)"
	}
	for _, row := range rows {
		if _, ok := row.Payload["class_id"]; ok {
			return "thưởng theo nghề (FIX_14)"
		}
	}
	return ""
}

func isCurrencyBox(rows []*models.ItemAwardTemplate, name string) bool {
	if len(rows) == 0 || rowTypes(rows)[typeMoney] != len(rows) {
		return false
	}
	for _, row := range rows {
		if row.IsGuaranteed() {
			return true
		}
	}
	return hasHead(plainOf(name), []string{"phong bao", "li xi", "bao li xi"})
}

func signature(rows []*models.ItemAwardTemplate) string {
	var b strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&b, "%d:%d:%d;", int(row.Type), int(row.AwardID), int(row.Count))
	}
	return b.String()
}

func (c *classifier) countSignatures() {
	c.shared = make(map[string]int)
	for _, it := range c.w.items {
		if rows := c.w.originalAwards(int(it.ID)); len(rows) > 0 {
			c.shared[signature(rows)]++
		}
	}
}

func (c *classifier) curatedReason(it *models.ItemTemplateTemplate) string {
	rows := c.w.originalAwards(int(it.ID))
	if len(rows) == 0 || requestedDefault[int(it.ID)] || c.shared[signature(rows)] >= genericSharedMin {
		return ""
	}
	if isCurrencyBox(rows, it.Name) {
		return "tiền tệ (FIX_14/FIX_15)"
	}
	text := plainOf(it.Name + " " + it.Description)
	for _, family := range families {
		mentioned := false
		for _, word := range family.words {
			mentioned = mentioned || strings.Contains(" "+text+" ", " "+word+" ")
		}
		if !mentioned {
			continue
		}
		fit := 0
		for _, row := range rows {
			if family.fits(c.w, row) {
				fit++
			}
		}
		if fit*10 >= len(rows)*7 {
			return "nội dung cũ đúng loại: " + family.label
		}
	}
	return ""
}

type family struct {
	label string
	words []string
	fits  func(*world, *models.ItemAwardTemplate) bool
}

func itemTypeIn(types ...int) func(*world, *models.ItemAwardTemplate) bool {
	return func(w *world, row *models.ItemAwardTemplate) bool {
		it := w.itemByID[int(row.AwardID)]
		if int(row.Type) != typeItem || it == nil {
			return false
		}
		for _, t := range types {
			if int(it.Type) == t {
				return true
			}
		}
		return false
	}
}

func equipKindIn(kinds ...int) func(*world, *models.ItemAwardTemplate) bool {
	return func(w *world, row *models.ItemAwardTemplate) bool {
		eq := w.equipByID[int(row.AwardID)]
		if int(row.Type) != typeEquip || eq == nil {
			return false
		}
		for _, k := range kinds {
			if int(eq.Kind) == k {
				return true
			}
		}
		return false
	}
}

var families = []family{
	{"sách kỹ năng", []string{"ky nang", "yeu quyet"}, itemTypeIn(505, 506)},
	{"nội đơn / tẩy tủy đan", []string{"noi don", "tay tuy dan", "tay tuy"}, itemTypeIn(507)},
	{"trang bị", []string{"trang bi", "than binh", "vu khi", "trang suc", "phong ngu", "tro thu", "than khi", "phap khi", "phap bao"}, equipKindIn(1, 2, 3, 4, 8, 9)},
	{"thời trang", []string{"thoi trang", "hoang kim thanh y"}, equipKindIn(kindFashion)},
	{"phi hành", []string{"phi hanh", "vat pham bay", "phi long"}, equipKindIn(kindFlight)},
	{"cánh", []string{"canh"}, equipKindIn(kindWing)},
	{"pet", []string{"pet", "than thu", "thanh thu"}, func(_ *world, row *models.ItemAwardTemplate) bool { return int(row.Type) == typePet }},
	{"bảo thạch", []string{"bao thach"}, itemTypeIn(503)},
	{"chìa khóa", []string{"chia khoa"}, itemTypeIn(509)},
	{"công thức", []string{"cong thuc", "bi kip", "sach day nau"}, itemTypeIn(516)},
	{"linh vũ", []string{"long vu"}, itemTypeIn(518, 1401, 1402, 1403, 1404)},
}
