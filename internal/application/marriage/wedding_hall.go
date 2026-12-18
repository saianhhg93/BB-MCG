// Wedding hall helpers, ring ceremony consent coordination, and paid ring upgrades.
package marriage

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
	domainmarriage "mcgame-server/internal/domain/marriage"
	pkgerrors "mcgame-server/pkg/errors"
)

func (s *Service) GetMarriage(ctx context.Context, charID int64) (*domainmarriage.MarriageRecord, error) {
	if s.repo == nil || charID <= 0 {
		return nil, pkgerrors.ErrInvalidInput
	}
	return s.repo.FindByPartner(ctx, charID)
}

func (s *Service) ListWeddingBookings(ctx context.Context) ([]map[string]interface{}, error) {
	if s.weddingRepo == nil {
		return []map[string]interface{}{}, nil
	}
	rows, err := s.weddingRepo.ListBookings(ctx)
	if err != nil {
		return nil, err
	}
	return formatBookingDTOs(rows), nil
}

func (s *Service) UpgradeRingWithCost(ctx context.Context, charID int64) (int, *domainchar.Character, error) {
	if s.repo == nil || s.characterRepo == nil || charID <= 0 {
		return 0, nil, pkgerrors.ErrSystemError
	}
	rec, err := s.repo.FindByPartner(ctx, charID)
	if err != nil || rec == nil {
		return 0, nil, pkgerrors.ErrNotFound
	}
	if rec.RingType >= 3 {
		return rec.RingType, nil, pkgerrors.ErrInvalidInput
	}
	nextTier := rec.RingType + 1
	if nextTier < 2 {
		nextTier = 2
	}
	cost := int64(500000)
	if nextTier >= 3 {
		cost = 1000000
	}
	char, err := s.characterRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return 0, nil, pkgerrors.ErrCharacterNotFound
	}
	if err := deductMarriageSilver(char, cost); err != nil {
		return 0, nil, err
	}
	if err := s.characterRepo.Update(ctx, char); err != nil {
		return 0, nil, err
	}
	ok, err := s.repo.UpgradeRing(ctx, charID, nextTier)
	if err != nil || !ok {
		return 0, char, pkgerrors.ErrSystemError
	}
	return nextTier, char, nil
}

func (s *Service) StartRingCeremony(ctx context.Context, charID int64) (int64, bool, int, error) {
	if s.repo == nil || charID <= 0 {
		return 0, false, 0, pkgerrors.ErrInvalidInput
	}
	rec, err := s.repo.FindByPartner(ctx, charID)
	if err != nil || rec == nil {
		return 0, false, 0, pkgerrors.ErrNotFound
	}
	partnerID := rec.Partner1ID
	if partnerID == charID {
		partnerID = rec.Partner2ID
	}
	charIsMale := true
	if s.characterRepo != nil {
		if ch, chErr := s.characterRepo.FindByID(ctx, charID); chErr == nil && ch != nil {
			charIsMale = ch.Gender == 1
		}
	}
	s.ceremonyMu.Lock()
	if s.ceremonyConsent == nil {
		s.ceremonyConsent = make(map[int64]map[int64]bool)
	}
	s.ceremonyConsent[rec.ID] = map[int64]bool{}
	s.ceremonyMu.Unlock()
	return partnerID, charIsMale, rec.RingType, nil
}

func (s *Service) ConfirmChangeRing(ctx context.Context, charID int64) (bool, int64, int, error) {
	if s.repo == nil || charID <= 0 {
		return false, 0, 0, pkgerrors.ErrInvalidInput
	}
	rec, err := s.repo.FindByPartner(ctx, charID)
	if err != nil || rec == nil {
		return false, 0, 0, pkgerrors.ErrNotFound
	}
	partnerID := rec.Partner1ID
	if partnerID == charID {
		partnerID = rec.Partner2ID
	}
	s.ceremonyMu.Lock()
	if s.ceremonyConsent == nil {
		s.ceremonyConsent = make(map[int64]map[int64]bool)
	}
	consents := s.ceremonyConsent[rec.ID]
	if consents == nil {
		consents = make(map[int64]bool)
		s.ceremonyConsent[rec.ID] = consents
	}
	consents[charID] = true
	bothConfirmed := consents[rec.Partner1ID] && consents[rec.Partner2ID]
	if bothConfirmed {
		delete(s.ceremonyConsent, rec.ID)
	}
	s.ceremonyMu.Unlock()
	return bothConfirmed, partnerID, rec.RingType, nil
}
