// Buffs that belong to one place, such as the charms of Ảo Cảnh Tầm Bảo, are taken off when the player leaves it.
package buff

import (
	"context"
	"errors"
	"slices"
)

func (s *Service) RemoveOf(ctx context.Context, characterID int64, buffIDs ...int) (removed []int64, err error) {
	if s == nil || s.repo == nil {
		return nil, nil
	}
	defer s.lockCharacter(characterID)()
	all, err := s.repo.ListByCharacter(ctx, characterID)
	for _, b := range all {
		if b == nil || !slices.Contains(buffIDs, b.BuffID) {
			continue
		}
		if failed := s.repo.Delete(ctx, b.ID); failed != nil {
			err = errors.Join(err, failed)
			continue
		}
		removed = append(removed, b.ID)
	}
	return removed, err
}
