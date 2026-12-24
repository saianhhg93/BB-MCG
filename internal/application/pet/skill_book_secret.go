// Books of the Mật Thư (secret), Cấm Kỵ (forbidden) and Thánh Thú Hủy Diệt (guardian) groups.
//
// The prerequisites are the "Cần có" lines of the books 4762-4774 in data_tbl_item_template. A prerequisite counts at any
// level of the skill; learning removes all of them. The five Thánh Thú books (4775-4779) name none in either client or the
// database, so they only need a free slot. A skill
// cannot be learned again once every upgrade that needs it is owned; one that another upgrade still needs can.
package pet

import (
	"fmt"
	"slices"
	"strings"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

var secretBookPrerequisites = map[string][]string{
	"Mật Thư - Linh Tư":            {"Báo Chi Tấn Tiệp Siêu Cấp", "Thụ Bì Ngoại Sáo Siêu Cấp"},
	"Mật Thư - Thần Tuệ":           {"Trí Tuệ Thiên Nhiên Siêu Cấp", "Cổ Long Chi Hồn Siêu Cấp"},
	"Mật Thư - Kết Giới Pháp Trận": {"Long Lân Chi Giáp Siêu Cấp", "Vỏ Ngoài Phóng Điện Siêu Cấp"},
	"Mật Thư - Hộ Giáp Linh Động":  {"Ngạnh Xác Hóa Siêu Cấp", "Vẻ Ngoài Yếu Ớt Siêu Cấp"},
	"Mật Thư - Giác Ngộ":           {"Tinh Thần Tập Trung Siêu Cấp", "Thú Tính Tỉnh Ngộ Siêu Cấp"},
	"Mật Thư - Thần Ảnh":           {"Thần Thánh Phủ Định Siêu Cấp", "Thuấn Ảnh Siêu Cấp"},
	"Mật Thư - Khải Thị":           {"Thần Thánh Phủ Định Siêu Cấp", "Trì Độn Siêu Cấp"},
	"Cấm Kỵ - Liệt":                {"Trực Giác Dã Thú Siêu Cấp", "Mật Thư - Linh Tư"},
	"Cấm Kỵ - Tài":                 {"Ma Tâm Siêu Cấp", "Mật Thư - Thần Tuệ"},
	"Cấm Kỵ - Cực":                 {"Mật Thư - Kết Giới Pháp Trận", "Mật Thư - Hộ Giáp Linh Động"},
	"Cấm Kỵ - Diệt":                {"Man Lực Siêu Cấp", "Mật Thư - Giác Ngộ"},
	"Cấm Kỵ - Giải":                {"Trì Độn Siêu Cấp", "Mật Thư - Thần Ảnh"},
	"Cấm Kỵ - Tán":                 {"Thuấn Ảnh Siêu Cấp", "Mật Thư - Khải Thị"},
}

func normalSkillName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

func (s *Service) petSkillSlotsByName(p *domainpet.Pet) map[string][]int {
	owned := map[string][]int{}
	for _, learned := range p.LearnedSkillSlots() {
		if skill := s.gameDataManager.GetSkill(learned.ID); skill != nil {
			name := normalSkillName(skill.Name)
			owned[name] = append(owned[name], learned.Slot)
		}
	}
	return owned
}

func (s *Service) checkSecretBookPrerequisites(p *domainpet.Pet, learnedSkill *models.SkillTemplate) (removeSlots []int, message string) {
	owned := s.petSkillSlotsByName(p)
	name := normalSkillName(learnedSkill.Name)
	if len(owned[name]) > 0 && isSecretBookSkill(name) {
		return nil, fmt.Sprintf("Pet đã học kỹ năng [%s] rồi!", name)
	}
	higher := supersedingSkill(owned, name)
	if family, tier := skillTierInfo(name); higher == "" && tier != skillTierSuper {
		higher = supersedingSkill(owned, family+" Siêu Cấp")
	}
	if higher != "" {
		return nil, fmt.Sprintf("Pet đã có kỹ năng bậc cao hơn [%s], không thể học lại [%s].", higher, name)
	}
	var missing []string
	for _, required := range secretBookPrerequisites[name] {
		if len(owned[required]) == 0 {
			missing = append(missing, "["+required+"]")
		}
		removeSlots = append(removeSlots, owned[required]...)
	}
	if len(missing) > 0 {
		return nil, fmt.Sprintf("Không thể học [%s]! Pet còn thiếu kỹ năng: %s.", name, strings.Join(missing, ", "))
	}
	return removeSlots, ""
}

func isSecretBookSkill(name string) bool {
	return len(secretBookPrerequisites[name]) > 0 || strings.HasPrefix(name, "Thánh Thú Bảo Hộ - ")
}

func supersedingSkill(owned map[string][]int, name string) string {
	blocker := ""
	for _, higher := range secretSkillsNeeding(name) {
		above := higher
		if len(owned[higher]) == 0 {
			above = supersedingSkill(owned, higher)
		}
		if above == "" {
			return ""
		}
		blocker = above
	}
	return blocker
}

func secretSkillsNeeding(name string) []string {
	var result []string
	for higher, required := range secretBookPrerequisites {
		if slices.Contains(required, name) {
			result = append(result, higher)
		}
	}
	slices.Sort(result)
	return result
}
