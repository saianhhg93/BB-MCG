// Open-sourced by BaoLT

package item

import (
	"context"
	"fmt"
	"strings"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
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
	result := NewEffectResult()
	if tpl.ID == 128 || tpl.ID == 2137 || strings.Contains(strings.ToLower(tpl.Name), "mật đạo") {
		result.TeleportMapID = 140106
		result.ConsumeItem = true
		result.Message = fmt.Sprintf("Đang dịch chuyển tới Mật Đạo bằng %s.", tpl.Name)
		return result, nil
	}
	result.Message = fmt.Sprintf("Đã sử dụng %s.", tpl.Name)
	return result, nil
}
