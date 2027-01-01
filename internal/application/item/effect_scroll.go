package item

import (
	"context"
	"fmt"

	appmystre "mcgame-server/internal/application/mysterytreasure"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

type scrollEffectHandler struct {
	service *Service
}

func (h *scrollEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	return int(tpl.Type) == 500
}

func (h *scrollEffectHandler) Apply(ctx context.Context, uctx *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if book, ok := levellingBooks[int(tpl.ID)]; ok {
		return h.service.readLevellingBook(ctx, char.ID, tpl, book)
	}
	if appmystre.IsBiDien(int(tpl.ID)) {
		return h.service.useMysteryCodex(ctx, char.ID, tpl)
	}
	if tpl.ID == 128 || tpl.ID == 2137 {
		return nil, pkgerrors.ErrCannotUseItem
	}
	result := NewEffectResult()
	result.Message = fmt.Sprintf("Đã sử dụng %s.", tpl.Name)
	return result, nil
}
