// Curated wording fixes: phrases that descriptions use for a template whose real name is written differently, and
// the pools that a category phrase stands for. Every target is resolved by its real name or by template fields.
package main

import (
	"fmt"
	"strings"

	"mcgame-server/internal/gamedata/models"
)

const (
	goldWeekMinutes = 7 * 24 * 60
	gemType         = 503
	foodType        = 502
	recipeType      = 516
)

var phraseAliases = map[string]string{
	"Loa Lớn":                              "Loa",
	"Sách Tăng Kinh Nghiệm 3 Lần":          "Sách Tăng 3 Lần EXP (1 Giờ)",
	"Túi Sách x3 Exp (3 Giờ)":              "Sách Tăng 3 Lần EXP (3 Giờ)",
	"Sách x3 Exp (3 Giờ)":                  "Sách Tăng 3 Lần EXP (3 Giờ)",
	"Sách Luôn Gặp Địch":                   "Sách Gặp Địch Điên Cuồng (15 phút)",
	"Sách Vận Chuyển Mật Đạo":              "Sách Dịch Chuyển Mật Đạo",
	"Sách Mở Rộng Túi Pet":                 "Sách Mở Rộng Túi Đựng Pet",
	"Huy Chương Trầm Ngư Lạc Nhạn":         "Cúp Thủy Tinh Trầm Ngư Lạc Nhạn",
	"Thiên Hạ Chi Nhân":                    "Cúp Thủy Tinh Thiên Hạ Chi Nhân",
	"Phi Hành Tuần Lộc Trên Không 30 Ngày": "Vật Phẩm Bay Tuần Lộc Tinh Không 30 Ngày",
	"Linh Vũ Chi Thược":                    "Tinh Vũ Chi Thược",
	"Đá Ma Mắn Cam":                        "Đá May Mắn Cam",
	"Thánh Thú Bảo Hộ - Cương":             "Thánh Thú Hủy Diệt - Cương",
	"Thánh Thú Bảo Hộ - Linh":              "Thánh Thú Hủy Diệt - Linh",
	"Thánh Thú Bảo Hộ - Bích":              "Thánh Thú Hủy Diệt - Bích",
	"Kết Tinh Thần Dụ (500)":               "Kết Tinh Thần Dụ Siêu Lớn",
	"Mật Thư Tkhải Thị":                    "Mật Thư - Khải Thị",
	"Phi Hành Hiếm":                        "Túi Quà Phi Hành Hy Hữu",
	"Thiên Phú Thạch Cam Cấp 4":            "Túi Thiên Phú Thạch Cam",
}

func init() {
	for phrase, target := range map[string]string{
		"Sách x3 Exp (1 Giờ)":           "Sách Tăng 3 Lần EXP (1 Giờ)",
		"Sách Tăng 3 Lần EXP":           "Sách Tăng 3 Lần EXP (1 Giờ)",
		"Sách Tăng Thần Tu 2 Lần":       "Sách Tăng Thần Tu 2 Lần (1 Giờ)",
		"Sách Gặp Địch Tại Chỗ":         "Sách Gặp Địch Tại Chỗ (15 phút)",
		"Sách Gặp Địch Điên Cuồng":      "Sách Gặp Địch Điên Cuồng (15 phút)",
		"Chìa Khóa Ý Chí Chiến Thần":    "Chìa Khóa Ý Chí Chiến Hồn",
		"S ách Huấn Luyện Pet Cao Cấp":  "Sách Huấn Luyện Pet Cao Cấp",
		"Túi Quà Thần Thú Hủy Diệt":     "Túi Quà Quái Thú Hủy Diệt",
		"Túi Quà Thánh Thú Hủy Diệt":    "Túi Quà Quái Thú Hủy Diệt",
		"Hoàng Kim Lễ Đại":              "Hoàng Kim Lễ (Lớn)",
		"Sách X3 Exp Pet":               "Sách X3 Exp Pet (1 Giờ)",
		"Sách X3 Kinh Nghiệm Pet":       "Sách X3 Exp Pet (1 Giờ)",
		"Thuốc Tăng Trưởng Pet A":       "Thuốc Tăng Trưởng Pet Loại A",
		"Huy Chương Xuân Nhật Hoa Khai": "Huy Chương Xuân Nhật Hoa Khai (24 Ngày)",
		"Canh Gan Dê":                   "Xúp Gan Dê",
		"Hồn Thumbelina (15 Ngày)":      "Thumbelina (15 Ngày)",
		"Chân Hồn Thỏ Peter (15 Ngày)":  "Hồn Thỏ Peter",
		"Đá Thiên Phú Cam":              "Túi Thiên Phú Thạch Cam",
		"Thần Khí Kinh Điển Mới":        "Túi Quà Tân Thần Khí Kinh Điểm",
		"Tân Mệnh Hồn Kinh Điển":        "Túi Quà Mệnh Hồn Kinh Điển Mới",
		"Tinh Túy Linh Giáp Siêu Cấp":   "Túi Quà Lớn Tinh Túy Linh Giáp",
		"Chìa Khóa Pha Lê":              "Chìa Khóa Thủy Tinh",
	} {
		phraseAliases[phrase] = target
	}
}

var petAliasFixes = map[string]int{"ma nhan": 2074, "dai thanh": 2145}

func addAliases(idx *nameIndex) {
	for phrase, target := range phraseAliases {
		if e := idx.exact[joinWords(tokenize(target))]; e != nil {
			idx.exact[joinWords(tokenize(phrase))] = e
		}
	}
}

func (idx *nameIndex) put(name string, rewards []reward) {
	if len(rewards) > 0 {
		idx.exact[joinWords(tokenize(name))] = &entry{rewards: rewards, name: name, set: len(rewards) > 1}
	}
}

func (w *world) namedItems(names ...string) []reward {
	wanted := make(map[string]bool, len(names))
	for _, name := range names {
		wanted[plainOf(name)] = true
	}
	return w.itemSet(func(it *models.ItemTemplateTemplate) bool { return wanted[plainOf(it.Name)] })
}

func (w *world) equipSet(keep func(*models.EquiptTemplateTemplate) bool) []reward {
	var rewards []reward
	for _, eq := range w.equips {
		if keep(eq) {
			rewards = append(rewards, reward{Type: typeEquip, ID: int(eq.ID), Count: 1})
		}
	}
	return rewards
}

func addPools(idx *nameIndex, w *world) {
	addRecipePools(idx, w)
	addGatherGloves(idx, w)
	for from := 1; from <= 5; from++ {
		for to := from + 1; to <= 6; to++ {
			var diamonds []reward
			for level := from; level <= to; level++ {
				diamonds = append(diamonds, reward{Type: typeItem, ID: itemDiamond, Count: 1, Quality: levelQuality(level)})
			}
			idx.put(fmt.Sprintf("Kim Cương Từ Cấp %d Đến Cấp %d", from, to), diamonds)
		}
	}
	for _, days := range []int{3, 7, 30} {
		var names []string
		for _, medal := range []string{"Viên Ngọc Tri Thức", "Người Tiên Phong", "Ý Chí Kiên Cường", "Vô Kiên Bất Diệt"} {
			names = append(names, fmt.Sprintf("Huy Chương %s (%d Ngày)", medal, days))
		}
		idx.put(fmt.Sprintf("Tân Huy Chương (%d Ngày)", days), w.namedItems(names...))
	}
	for _, prefix := range []string{"Bánh Trung Thu", "Bánh Ú"} {
		head := plainOf(prefix) + " "
		idx.put(prefix, w.itemSet(func(it *models.ItemTemplateTemplate) bool {
			return int(it.Type) == foodType && strings.HasPrefix(plainOf(it.Name), head)
		}))
	}
	pills := w.itemSet(func(it *models.ItemTemplateTemplate) bool {
		return int(it.ID) >= purplePillIDs[0] && int(it.ID) <= purplePillIDs[len(purplePillIDs)-1]
	})
	idx.put("Tẩy Tủy Đan", pills)
	fineGems := w.itemSet(func(it *models.ItemTemplateTemplate) bool {
		return int(it.Type) == gemType && strings.HasPrefix(plainOf(it.Name), "thuong hang ")
	})
	idx.put("Bảo Thạch Thượng Hạng", fineGems)
	idx.put("Bảo Thạch Thượng Hạng Tím", fineGems)
	golden := w.equipSet(func(eq *models.EquiptTemplateTemplate) bool {
		return int(eq.Kind) == kindFashion && strings.HasSuffix(plainOf(eq.Name), " hoang kim 30 ngay")
	})
	idx.put("Hoàng Kim Thánh Y", golden)
	idx.put("Chân Hồn", w.itemSet(func(it *models.ItemTemplateTemplate) bool {
		text := plainOf(it.Name + " " + it.Description)
		return !isContainerName(it.Name) && strings.Contains(text, "chan hon pet than hoa pet") && strings.Contains(text, "15 ngay")
	}))
	idx.put("Thời Trang Hoàng Kim 30 Ngày", golden)
	idx.put("Vật Phẩm Bay Bất Kỳ Có Thời Hạn 1 Tuần", w.equipSet(func(eq *models.EquiptTemplateTemplate) bool {
		return int(eq.Kind) == kindFlight && int(eq.T) == goldWeekMinutes && !strings.Contains(plainOf(eq.Name), "tan thu")
	}))
}

func (w *world) addPetAliases() {
	for alias, id := range petAliasFixes {
		if _, exists := w.petAlias[alias]; !exists && w.petNames[id] != "" {
			w.petAlias[alias] = id
		}
	}
}

func addRecipePools(idx *nameIndex, w *world) {
	world := []string{"Thái Cổ Thần Binh", "Thái Cổ Chiến Trang", "Thái Cổ Pháp Sức", "Cổ Tích Vô Ưu", "Di Vật Thánh Điện"}
	dungeons := []string{"Hang Động", "Đại Mạc", "Di Cảnh", "Liệt Diễm", "Lang Huyệt", "Lạc Viên"}
	byDungeon := make(map[string][]reward)
	var lowLevels []reward
	for level := 1; level <= 6; level++ {
		var worldNames []string
		for _, name := range world {
			worldNames = append(worldNames, fmt.Sprintf("Bí Kíp Chế Tạo %s Cấp %d", name, level))
		}
		worldSet := w.namedItems(worldNames...)
		var dungeonSet []reward
		for _, name := range dungeons {
			one := w.namedItems(fmt.Sprintf("Bí Kíp Chế Tạo Mật Bảo %s Cấp %d", name, level))
			byDungeon[name] = append(byDungeon[name], one...)
			dungeonSet = append(dungeonSet, one...)
		}
		idx.put(fmt.Sprintf("Bí Kíp Mật Bảo Cấp %d", level), worldSet)
		idx.put(fmt.Sprintf("Bí Kíp Chế Tạo Mật Bảo Vô Ưu Cấp %d", level), worldSet)
		idx.put(fmt.Sprintf("Bí Kíp Chế Tạo Mật Bảo Phụ Bản Cấp %d", level), dungeonSet)
		if level <= 4 {
			lowLevels = append(append(lowLevels, worldSet...), dungeonSet...)
		}
	}
	for _, name := range dungeons {
		idx.put("Bí Kíp Mật Bảo "+name+" Cấp 1 - 6", byDungeon[name])
	}
	idx.put("Bí Kíp Mật Bảo Cấp 1-4", lowLevels)
}

func addGatherGloves(idx *nameIndex, w *world) {
	gloves := w.equipSet(func(eq *models.EquiptTemplateTemplate) bool {
		return plainOf(eq.Name) == "thu thap ho thu vip tang cuong"
	})
	if len(gloves) != 1 {
		return
	}
	for grade, gradeName := range []string{"Bình Thường", "Cường Hóa", "Tinh Xảo", "Hoàn Mỹ", "Trác Việt"} {
		for color, colorName := range []string{"Lục", "Lam", "Tím", "Cam"} {
			glove := gloves[0]
			glove.Quality = color*5 + grade + 1
			idx.put(fmt.Sprintf("Găng Thu Thập bản tăng cường phẩm chất %s %s", gradeName, colorName), []reward{glove})
		}
	}
}
