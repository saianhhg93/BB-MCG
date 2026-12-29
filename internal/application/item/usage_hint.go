// Items that are never consumed by a direct use: the player is told where the item belongs instead of
// getting an internal error or a wrong reward. 7329 is spent by the pet special view panel (activatePSV, 5 cards),
// and no client ships a look for the 7280 wing certificate, whose own text says it is not open for use yet.
// 4059 is spent by the RTMP handler once its battle has started, so it is never consumed here.
// The 11 Chân Hồn items (5303, 5304, 5305, 5342, 5351, 6187, 6196, 6201, 6295, 6527, 6528) are spent by
// app/prs/forms.go ActiveShowSpe, and 1540 (Chìa Khóa Long Hồn) is temporarily locked until its award table is sourced.
package item

import "mcgame-server/internal/gamedata/models"

const (
	PetSpecialViewCardID  = 7329
	SpaceWingCertificate  = 7280
	SummonStoneID         = 4059
	HonorTitleMedal5919ID = 5919
	DragonSoulKeyID       = 1540

	prsSoulItem5303 = 5303
	prsSoulItem5304 = 5304
	prsSoulItem5305 = 5305
	prsSoulItem5342 = 5342
	prsSoulItem5351 = 5351
	prsSoulItem6187 = 6187
	prsSoulItem6196 = 6196
	prsSoulItem6201 = 6201
	prsSoulItem6295 = 6295
	prsSoulItem6527 = 6527
	prsSoulItem6528 = 6528

	prsSoulHint      = "Hãy mở bảng Chân Hồn Thần Thú, mục Thần Hóa để kích hoạt hình dạng này. Vật phẩm được giữ nguyên trong túi."
	prsPasarHint     = "Thu thập đủ 30 Mảnh Pasar rồi mở bảng Chân Hồn Thần Thú, mục Thần Hóa để kích hoạt. Vật phẩm được giữ nguyên trong túi."
	dragonSoulKeyMsg = "Chìa Khóa Long Hồn tạm chưa mở sử dụng, vật phẩm được giữ nguyên trong túi."
)

var usageHints = map[int]string{
	PetSpecialViewCardID:  "Hãy mở bảng Pet, chọn Dị Tướng: dùng 5 Thẻ Kích Hoạt Dị Tướng để kích hoạt dị tướng cho pet.",
	SpaceWingCertificate:  "Chứng Nhận Cánh Du Hành Vũ Trụ chưa mở sử dụng, vật phẩm được giữ nguyên trong túi.",
	SummonStoneID:         "Hiện không thể triệu hồi quái thú, vật phẩm được giữ nguyên trong túi.",
	HonorTitleMedal5919ID: "Danh hiệu Kỳ Tài Dị Năng chưa mở, vật phẩm được giữ nguyên trong túi.",
	DragonSoulKeyID:       dragonSoulKeyMsg,
	prsSoulItem5303:       prsSoulHint,
	prsSoulItem5304:       prsSoulHint,
	prsSoulItem5305:       prsSoulHint,
	prsSoulItem5342:       prsSoulHint,
	prsSoulItem5351:       prsPasarHint,
	prsSoulItem6187:       prsSoulHint,
	prsSoulItem6196:       prsSoulHint,
	prsSoulItem6201:       prsSoulHint,
	prsSoulItem6295:       prsSoulHint,
	prsSoulItem6527:       prsSoulHint,
	prsSoulItem6528:       prsSoulHint,
}

func hasUsageHint(templateID int) bool {
	_, ok := usageHints[templateID]
	return ok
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
