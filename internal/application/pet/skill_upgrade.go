// Pet skill level up (petUpSkill). Level 1->2 costs 1 training book and 2->3 costs 3; the book depends on
// the pet qLevel (1365/1366/1367). The next skill shares code_name with level+1.
package pet

import (
	"context"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const petSkillMaxLevel = 3

var (
	petSkillUpgradeBooks = map[int]int{1: 1365, 2: 1366, 3: 1367}
	petSkillUpgradeCosts = map[int]int{1: 1, 2: 3}
)

type PetSkillUpgradeResult struct {
	Pet     *domainpet.Pet
	Slot    int
	SlotKey string
	SkillID int
	Level   int
	Books   []PetMaterialUse
}

func (s *Service) UpgradePetSkill(ctx context.Context, charID, petID int64, slot int) (*PetSkillUpgradeResult, error) {
	if s.petRepo == nil || s.itemRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrSystemError
	}
	if slot < 1 || slot > domainpet.TotalPetSkillSlots {
		return nil, newPetOperationError("Ô kỹ năng không hợp lệ!", pkgerrors.ErrInvalidInput)
	}
	defer s.lockPetUpgrade(charID)()

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	currentID := petSkillSlotValue(p, slot)
	if currentID <= 0 {
		return nil, newPetOperationError("Ô này chưa có kỹ năng!", pkgerrors.ErrInvalidInput)
	}
	current := s.gameDataManager.GetSkill(currentID)
	if current == nil {
		return nil, newPetOperationError("Kỹ năng không tồn tại!", pkgerrors.ErrNotFound)
	}
	if int(current.Level) >= petSkillMaxLevel {
		return nil, newPetOperationError("Kỹ năng đã đạt cấp tối đa!", pkgerrors.ErrInvalidInput)
	}
	next := s.nextPetSkillLevel(current)
	cost := petSkillUpgradeCosts[int(current.Level)]
	bookTID := petSkillUpgradeBooks[s.petSkillQualityLevel(p)]
	if next == nil || cost <= 0 || bookTID <= 0 {
		return nil, newPetOperationError("Kỹ năng này không thể thăng cấp!", pkgerrors.ErrInvalidInput)
	}

	original := p.Clone()
	setPetSkillSlotValue(p, slot, next.GetID())
	s.enrichPetPreservingVitals(ctx, p)
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}
	books, err := s.consumeBagTemplate(ctx, charID, bookTID, cost)
	if err != nil {
		s.restorePet(ctx, original)
		if pkgerrors.Is(err, pkgerrors.ErrInsufficientItems) {
			return nil, newPetOperationError("Không đủ sách thăng cấp kỹ năng pet!", err)
		}
		return nil, err
	}

	s.logger.Info("Pet skill upgraded",
		zap.Int64("character_id", charID),
		zap.Int64("pet_id", petID),
		zap.Int("slot", slot),
		zap.Int("old_skill_id", currentID),
		zap.Int("new_skill_id", next.GetID()),
		zap.Int("book_tid", bookTID),
		zap.Int("books", cost))
	return &PetSkillUpgradeResult{
		Pet:     p,
		Slot:    slot,
		SlotKey: petSkillSlotKey(slot),
		SkillID: next.GetID(),
		Level:   int(next.Level),
		Books:   books,
	}, nil
}

func (s *Service) nextPetSkillLevel(current *models.SkillTemplate) *models.SkillTemplate {
	var best *models.SkillTemplate
	bestScore := -1
	for _, candidate := range s.gameDataManager.GetAllSkills() {
		if candidate == nil || int(candidate.Level) != int(current.Level)+1 || int(candidate.Kind) != int(current.Kind) {
			continue
		}
		if current.CodeName == "" {
			if candidate.CodeName != "" || candidate.Name != current.Name {
				continue
			}
		} else if candidate.CodeName != current.CodeName {
			continue
		}
		score := 0
		if candidate.CreKind == current.CreKind {
			score += 4
		}
		if candidate.UseEnv == current.UseEnv {
			score += 2
		}
		if candidate.Name == current.Name {
			score++
		}
		if score > bestScore || score == bestScore && closerSkillID(current, candidate, best) {
			best, bestScore = candidate, score
		}
	}
	return best
}

func closerSkillID(current, candidate, best *models.SkillTemplate) bool {
	distance := func(skill *models.SkillTemplate) int {
		delta := skill.GetID() - current.GetID()
		if delta < 0 {
			return -delta
		}
		return delta
	}
	left, right := distance(candidate), distance(best)
	return left < right || left == right && candidate.GetID() < best.GetID()
}
