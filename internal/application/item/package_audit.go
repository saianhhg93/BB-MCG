// Read-only view of the package runtime for scripts/gen_gift_box_awards, so the audit tool resolves pets and
// pet growth exactly like the server does and never writes award rows over boxes that code already serves.
package item

import (
	"strings"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

func PetAliasIndex(mgr *gamedata.Manager) map[string]int {
	index := make(map[string]int)
	for _, entry := range buildCreatureCatalog(mgr).exactEntries {
		alias := stripBaoBaoSuffix(entry.Alias)
		if _, exists := index[alias]; !exists && alias != "" {
			index[alias] = entry.TemplateID
		}
	}
	return index
}

func PackagePetQuality(tpl *models.ItemTemplateTemplate) int {
	return parseGiftBoxQuality(tpl)
}

func PackageRuntimeReason(tpl *models.ItemTemplateTemplate) string {
	if tpl == nil {
		return ""
	}
	id := int(tpl.ID)
	switch {
	case isMonsterHeartBoxID(id):
		return "Ma Tâm (FIX_36)"
	case id == superPetGiftBoxTemplateID, id == 3239, id == 6831:
		return "bảng chọn dựng trong code"
	case len(petStoneChoiceBagIDs(id)) > 0:
		return "Thiên Phú Thạch / Thú Thạch (FIX_42)"
	}
	if _, _, _, ok := parseTalentStoneBag(tpl); ok {
		return "Thiên Phú Thạch / Thú Thạch (FIX_42)"
	}
	if _, _, ok := parseGearStoneBag(tpl); ok {
		return "Thiên Phú Thạch / Thú Thạch (FIX_42)"
	}
	if strings.HasPrefix(strings.ToLower(tpl.Name), "ma tâm (") {
		return "Ma Tâm (FIX_36)"
	}
	return ""
}
