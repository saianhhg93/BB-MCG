// Angel Blessing (type 12, FIX_103) quest accept gate and rollback coordination.
package quest

import (
	"context"
	"errors"

	appangel "mcgame-server/internal/application/angel"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
)

type AngelQuestGate interface {
	ClaimOfferForAccept(ctx context.Context, charID int64, questID int) (*appangel.AcceptClaim, error)
	RollbackAccept(ctx context.Context, charID int64, claim *appangel.AcceptClaim)
}

func (s *Service) SetAngelQuestGate(gate AngelQuestGate) {
	s.angelGate = gate
}

func (s *Service) findActiveAngelQuestUnlocked(ctx context.Context, charID int64) (*quest.QuestProgress, error) {
	if s.questRepo == nil || s.gameDataManager == nil {
		return nil, nil
	}
	active, err := s.questRepo.FindActiveByCharacter(ctx, charID)
	if err != nil {
		return nil, err
	}
	for _, qp := range active {
		if qp == nil || qp.Status != quest.QuestStatusActive {
			continue
		}
		if tpl := s.gameDataManager.GetQuest(qp.QuestID); tpl != nil && int(tpl.Type) == predef.QuestTypeAngel {
			return qp, nil
		}
	}
	return nil, nil
}

func mapAngelRuleError(err error) error {
	if err == nil {
		return nil
	}
	for _, known := range []error{
		appangel.ErrNoOffer,
		appangel.ErrOfferMismatch,
		appangel.ErrAlreadyActive,
		appangel.ErrDailyLimit,
	} {
		if errors.Is(err, known) {
			return &QuestRuleError{Message: known.Error(), Err: err}
		}
	}
	return err
}

func (s *Service) prepareAngelQuestAcceptUnlocked(ctx context.Context, charID int64, questTpl *models.QuestTemplate) (*appangel.AcceptClaim, error) {
	if questTpl == nil || int(questTpl.Type) != predef.QuestTypeAngel {
		return nil, nil
	}
	if s.angelGate == nil {
		return nil, &QuestRuleError{Message: appangel.ErrNoOffer.Error(), Err: appangel.ErrNoOffer}
	}
	active, err := s.findActiveAngelQuestUnlocked(ctx, charID)
	if err != nil {
		return nil, err
	}
	if active != nil {
		return nil, &QuestRuleError{Message: appangel.ErrAlreadyActive.Error(), Err: appangel.ErrAlreadyActive}
	}
	claim, err := s.angelGate.ClaimOfferForAccept(ctx, charID, int(questTpl.ID))
	if err != nil {
		return nil, mapAngelRuleError(err)
	}
	return claim, nil
}

func (s *Service) revertAngelQuestAccept(ctx context.Context, charID int64, claim *appangel.AcceptClaim) {
	if claim == nil || s.angelGate == nil {
		return
	}
	s.angelGate.RollbackAccept(ctx, charID, claim)
}
