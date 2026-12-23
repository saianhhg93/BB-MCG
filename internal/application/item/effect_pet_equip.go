// Pet gear upgrade materials (item types 512/513) are only spent through the pet equipment panel RPCs,
// so using them directly from the bag is refused instead of consuming them without effect.
package item

import (
	"context"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	petEquipmentKind          = 9
	petEquipmentPositionFirst = 50
	petEquipmentPositionLast  = 57
)

func (s *Service) isPetEquipmentItem(it *domainitem.Item) bool {
	if s.gameDataRec == nil || it == nil {
		return false
	}
	tpl := s.gameDataRec.GetEquipment(it.TemplateID)
	return tpl != nil && int(tpl.Kind) == petEquipmentKind &&
		int(tpl.Position) >= petEquipmentPositionFirst && int(tpl.Position) <= petEquipmentPositionLast
}

type petEquipMaterialHandler struct{}

func (h *petEquipMaterialHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	return int(tpl.Type) == 512 || int(tpl.Type) == 513
}

func (h *petEquipMaterialHandler) Apply(context.Context, *UseContext, *character.Character, *domainitem.Item, *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	return nil, pkgerrors.ErrCannotUseItem
}
