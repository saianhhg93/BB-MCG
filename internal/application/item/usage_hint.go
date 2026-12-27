// Items that are never consumed by a direct use: the player is told where the item belongs instead of
// getting an internal error. 7329 is spent by the pet special view panel (activatePSV, 5 cards), and no
// client ships a look for the 7280 wing certificate, whose own text says it is not open for use yet.
// 4059 is spent by the RTMP handler once its battle has started, so it is never consumed here.
package item

import "mcgame-server/internal/gamedata/models"

const (
	PetSpecialViewCardID  = 7329
	SpaceWingCertificate  = 7280
	SummonStoneID         = 4059
	HonorTitleMedal5919ID = 5919
)

var usageHints = map[int]string{
	PetSpecialViewCardID:  "Hãy mở bảng Pet, chọn Dị Tướng: dùng 5 Thẻ Kích Hoạt Dị Tướng để kích hoạt dị tướng cho pet.",
	SpaceWingCertificate:  "Chứng Nhận Cánh Du Hành Vũ Trụ chưa mở sử dụng, vật phẩm được giữ nguyên trong túi.",
	SummonStoneID:         "Hiện không thể triệu hồi quái thú, vật phẩm được giữ nguyên trong túi.",
	HonorTitleMedal5919ID: "Danh hiệu Kỳ Tài Dị Năng chưa mở, vật phẩm được giữ nguyên trong túi.",
}

func usageHintResult(tpl *models.ItemTemplateTemplate) (*ItemEffectResult, bool) {
	hint, ok := usageHints[int(tpl.ID)]
	if !ok {
		return nil, false
	}
	result := NewEffectResult()
	result.ConsumeItem = false
	result.Message = hint
	return result, true
}
