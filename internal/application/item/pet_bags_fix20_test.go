// Regression tests for FIX_20.4 creatureSummonAliases bracket stripping and Vietnamese color disambiguation.
package item

import (
	"slices"
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestCreatureSummonAliases_StripsCJKAndASCIILabelsBeforeNormalize(t *testing.T) {
	aliases := creatureSummonAliases("Ma Hồn【Kiếp Nạn Vô Ưu - Ma Hồn】")
	if !slices.Contains(aliases, "ma hon") {
		t.Fatalf("expected bracket-stripped alias 'ma hon', got %v", aliases)
	}
	aliases2 := creatureSummonAliases("Pharaoh (Kho Báu)")
	if !slices.Contains(aliases2, "pharaoh") {
		t.Fatalf("expected bracket-stripped alias 'pharaoh', got %v", aliases2)
	}
}

func TestInferPetGiftQuality_DoesNotFalseMatchDiacritics(t *testing.T) {
	forbidden := &models.ItemTemplateTemplate{
		ID:          7018,
		Name:        "Khu Vực Cấm",
		Description: "Bí cảnh khu vực cấm dùng để thử nghiệm.",
		Color:       0,
	}
	if got := parseExactPetQuality(forbidden); got != 0 {
		t.Fatalf("expected 0 for 'cấm' without quality color, got %v", got)
	}

	orange := &models.ItemTemplateTemplate{
		ID:          9999,
		Name:        "Túi Quà Pet",
		Description: "Mở nhận được 1 pet phẩm chất cam cực hiếm.",
		Color:       0,
	}
	if got := parseExactPetQuality(orange); got != 2.5 {
		t.Fatalf("expected 2.5 for 'phẩm chất cam', got %v", got)
	}
}
