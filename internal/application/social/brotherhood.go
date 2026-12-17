// Phase 4 social wiring ports, dependency setters, and Brotherhood logic (beginBrother, updateBrotherTitle).
package social

import (
	"context"
	"encoding/json"
	"strings"
	"unicode"

	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	domainsocial "mcgame-server/internal/domain/social"
	domainfeature "mcgame-server/internal/domain/statfeature"
	pkgerrors "mcgame-server/pkg/errors"
)

const brotherTitleID = 153

type CharStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	FindByName(ctx context.Context, name string) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type FeatureStore interface {
	ListCharacterFeatureStates(ctx context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error)
	UpsertCharacterFeatureState(ctx context.Context, state *domainfeature.CharacterFeatureState) error
}

type Phase4Store interface {
	CreateBrotherhood(ctx context.Context, leaderID int64, memberIDs []int64) (int64, error)
	UpdateBrotherhoodTitle(ctx context.Context, charID int64, title string) (int64, []int64, error)
	GetCharacterBrotherhood(ctx context.Context, charID int64) (*domainsocial.Brotherhood, error)
	UpsertShowtimeVote(ctx context.Context, candidateID, count int64) error
	ListShowtimeVotes(ctx context.Context) ([]*domainsocial.ShowtimeEntry, error)
	SubmitSocialInviter(ctx context.Context, charID int64, serverID int, inviterCID int64, inviterName string) error
	CountSocialInvites(ctx context.Context, inviterCID int64) (int, error)
	InsertGMReport(ctx context.Context, charID int64, kind string, payload json.RawMessage) (int64, error)
}

type GroupLookup interface {
	GetGroupByMember(ctx context.Context, charID int64) (*domaingroup.Group, error)
	Join(ctx context.Context, leaderID int64, joinerID int64) (*domaingroup.Group, error)
}

type TitleGranter interface {
	GrantTitle(ctx context.Context, characterID int64, titleID int) error
}

type ItemStackConsumer interface {
	GetAllItems(ctx context.Context, charID int64) ([]*domainitem.Item, error)
	ConsumeItemStackByID(ctx context.Context, charID, itemID int64, count int) (*domainitem.Item, bool, error)
}

func (s *Service) SetCharacterRepository(r CharStore)    { s.charRepo = r }
func (s *Service) SetFeatureRepository(r FeatureStore)  { s.featureRepo = r }
func (s *Service) SetPhase4Repository(r Phase4Store)    { s.phase4Repo = r }
func (s *Service) SetGroupService(g GroupLookup)        { s.groupSvc = g }
func (s *Service) SetTitleGranter(t TitleGranter)       { s.titleSvc = t }
func (s *Service) SetItemConsumer(i ItemStackConsumer)  { s.itemSvc = i }

func validateSocialText(s string, maxLen int) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || len([]rune(trimmed)) > maxLen {
		return false
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func deductSocialSilverAuto(char *domainchar.Character, cost int64) error {
	if cost <= 0 {
		return nil
	}
	if char == nil || char.MoneyBind+char.Money < cost {
		return pkgerrors.ErrInsufficientFunds
	}
	bindUse := cost
	if bindUse > char.MoneyBind {
		bindUse = char.MoneyBind
	}
	if bindUse > 0 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, bindUse); err != nil {
			return err
		}
	}
	rem := cost - bindUse
	if rem > 0 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyMoney, rem); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) BeginBrother(ctx context.Context, leaderID int64) ([]int64, *domainchar.Character, error) {
	if s.groupSvc == nil || s.charRepo == nil || s.phase4Repo == nil {
		return nil, nil, pkgerrors.ErrSystemError
	}
	grp, err := s.groupSvc.GetGroupByMember(ctx, leaderID)
	if err != nil || grp == nil || grp.LeaderID != leaderID || len(grp.Members) < 2 {
		return nil, nil, pkgerrors.ErrInvalidInput
	}
	memberIDs := make([]int64, 0, len(grp.Members))
	namesByID := make(map[int64]string, len(grp.Members))
	for _, m := range grp.Members {
		if m.CharID <= 0 {
			continue
		}
		if existing, _ := s.phase4Repo.GetCharacterBrotherhood(ctx, m.CharID); existing != nil {
			return nil, nil, pkgerrors.ErrInvalidInput
		}
		memberIDs = append(memberIDs, m.CharID)
		namesByID[m.CharID] = m.Name
	}
	if len(memberIDs) < 2 {
		return nil, nil, pkgerrors.ErrInvalidInput
	}
	char, err := s.charRepo.FindByID(ctx, leaderID)
	if err != nil || char == nil {
		return nil, nil, pkgerrors.ErrCharacterNotFound
	}
	cost := int64(2000000) * int64(len(memberIDs))
	if err := deductSocialSilverAuto(char, cost); err != nil {
		return nil, nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, nil, err
	}
	if _, err := s.phase4Repo.CreateBrotherhood(ctx, leaderID, memberIDs); err != nil {
		return nil, nil, err
	}
	for _, a := range memberIDs {
		for _, b := range memberIDs {
			if a == b || s.repo == nil {
				continue
			}
			exists, _ := s.repo.Exists(ctx, a, b, domainsocial.RelationshipTypeBrother)
			if !exists {
				_ = s.repo.Create(ctx, &domainsocial.Relationship{
					CharacterID: a,
					OtherID:     b,
					OtherName:   namesByID[b],
					Type:        domainsocial.RelationshipTypeBrother,
				})
			}
		}
	}
	return memberIDs, char, nil
}

func (s *Service) UpdateBrotherTitle(ctx context.Context, charID int64, rawTitle string) ([]int64, string, *domainchar.Character, error) {
	title := strings.TrimSpace(rawTitle)
	if !validateSocialText(title, 30) {
		return nil, "", nil, pkgerrors.ErrInvalidInput
	}
	if s.charRepo == nil || s.phase4Repo == nil {
		return nil, "", nil, pkgerrors.ErrSystemError
	}
	bro, err := s.phase4Repo.GetCharacterBrotherhood(ctx, charID)
	if err != nil || bro == nil {
		return nil, "", nil, pkgerrors.ErrNotFound
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, "", nil, pkgerrors.ErrCharacterNotFound
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, 300); err != nil {
		return nil, "", nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, "", nil, err
	}
	_, memberIDs, err := s.phase4Repo.UpdateBrotherhoodTitle(ctx, charID, title)
	if err != nil {
		return nil, "", nil, err
	}
	if s.titleSvc != nil {
		for _, mid := range memberIDs {
			_ = s.titleSvc.GrantTitle(ctx, mid, brotherTitleID)
		}
	}
	return memberIDs, title, char, nil
}
