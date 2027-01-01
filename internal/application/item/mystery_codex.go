// Item service hook for Bí Điển (6306-6437) mystery codex unlocks.
package item

import (
	"context"
	"fmt"

	appmystre "mcgame-server/internal/application/mysterytreasure"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

type MysteryCodexUnlocker interface {
	CanUnlockThreeStar(ctx context.Context, charID int64, kind, level int) error
	UnlockRandomThreeStar(ctx context.Context, charID int64, kind, level int) (*appmystre.UnlockResult, error)
	RollbackUnlockThreeStar(ctx context.Context, charID int64, kind, mysID int, kindOpened bool) error
}

func (s *Service) SetMysteryCodexUnlocker(u MysteryCodexUnlocker) {
	s.mysteryCodex = u
}

func (s *Service) CheckMysteryCodexAvailable(ctx context.Context, char *character.Character, tpl *models.ItemTemplateTemplate) error {
	if char == nil || tpl == nil {
		return pkgerrors.ErrCannotUseItem
	}
	if char.Level < int(tpl.ReqLevel) {
		return pkgerrors.ErrInsufficientLevel
	}
	if s.mysteryCodex == nil {
		return pkgerrors.ErrSystemError
	}
	kind, level, ok := appmystre.BiDienKindLevel(int(tpl.ID))
	if !ok {
		return pkgerrors.ErrCannotUseItem
	}
	return s.mysteryCodex.CanUnlockThreeStar(ctx, char.ID, kind, level)
}

func (s *Service) useMysteryCodex(ctx context.Context, charID int64, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if s.mysteryCodex == nil {
		return nil, pkgerrors.ErrSystemError
	}
	kind, level, ok := appmystre.BiDienKindLevel(int(tpl.ID))
	if !ok {
		return nil, pkgerrors.ErrCannotUseItem
	}
	unlocked, err := s.mysteryCodex.UnlockRandomThreeStar(ctx, charID, kind, level)
	if err != nil {
		return nil, err
	}
	result := NewEffectResult()
	result.UnlockedMysteryCodex = unlocked
	result.RefreshCharacterView = true
	if unlocked.MysName != "" {
		result.Message = fmt.Sprintf("Kích hoạt thành công Bí Bảo 3 sao: %s!", unlocked.MysName)
	} else {
		result.Message = fmt.Sprintf("Kích hoạt thành công Bí Bảo 3 sao (#%d)!", unlocked.MysID)
	}
	result.Rollback = func(rctx context.Context) error {
		return s.mysteryCodex.RollbackUnlockThreeStar(rctx, charID, unlocked.Kind, unlocked.MysID, unlocked.KindOpened)
	}
	return result, nil
}
