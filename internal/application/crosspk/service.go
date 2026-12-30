// Application service for Cross PK (5v5) and Team Cross PK (enrollment, worship, bets, awards, transport).
package crosspk

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpk "mcgame-server/internal/domain/pk"
	domainfeature "mcgame-server/internal/domain/statfeature"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	CrossPKArenaMapID    = 75
	CrossPKMobaiItemCost = 3983
	TeamWorshipSilver    = int64(200000)
	WorshipGoldTier1     = int64(10)
	WorshipGoldTier2     = int64(100)
)

var (
	WorshipAwardItems = [3]int{3980, 3981, 3982}
	WorshipVotes      = [3]int64{1, 5, 25}
)

type Repository interface {
	UpsertCrossPKTeam(ctx context.Context, team domainpk.CrossPKTeamRecord) (int64, error)
	AddCrossPKVotes(ctx context.Context, seasonKey string, teamID, delta int64) (int64, error)
	ListCrossPKVotes(ctx context.Context, seasonKey string) ([]domainpk.CrossPKTeamRecord, error)
}

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
	UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error
}

type ItemManager interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
	ConsumeBagTemplate(ctx context.Context, charID int64, templateID, qty int) bool
}

type Service struct {
	repo        Repository
	charRepo    CharacterStore
	featureRepo domainfeature.Repository
	items       ItemManager
	logger      *zap.Logger
	mu          sync.RWMutex
	localTeams  map[int64]*domainpk.CrossPKTeamRecord
	pendingVote map[int64]bool
	nowFn       func() time.Time
}

func NewService(repo Repository, charRepo CharacterStore, featureRepo domainfeature.Repository, items ItemManager, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		repo:        repo,
		charRepo:    charRepo,
		featureRepo: featureRepo,
		items:       items,
		logger:      logger,
		localTeams:  make(map[int64]*domainpk.CrossPKTeamRecord),
		pendingVote: make(map[int64]bool),
		nowFn:       gametime.Now,
	}
}

func (s *Service) SeasonKey() string {
	return gametime.ISOWeekKey(s.nowFn())
}

func (s *Service) CrossPKMobai(ctx context.Context, charID int64, index int, teamID int64) (int, int64, *domainchar.Character) {
	if index < 0 || index > 2 || s.charRepo == nil || charID <= 0 {
		return 1, 0, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return 1, 0, nil
	}
	delta := WorshipVotes[index]
	deliver := func() error { return s.voteAndReward(ctx, charID, teamID, delta, WorshipAwardItems[index]) }
	if index == 0 {
		if s.items == nil || !s.items.ConsumeBagTemplate(ctx, charID, CrossPKMobaiItemCost, 1) {
			return 2, 0, char
		}
		if err := deliver(); err != nil {
			err = errors.Join(err, s.items.GrantItem(ctx, charID, CrossPKMobaiItemCost, 1))
			s.logger.Error("cross pk worship refunded", zap.Int64("char_id", charID), zap.Error(err))
			return 1, 0, char
		}
		return 0, delta, char
	}
	switch err := rewards.Settle(ctx, s.charRepo, char, worshipGold(index), deliver); {
	case errors.Is(err, rewards.ErrCannotPay):
		return 3, 0, char
	case err != nil:
		s.logger.Error("cross pk worship refunded", zap.Int64("char_id", charID), zap.Error(err))
		return 1, 0, char
	}
	return 0, delta, char
}

func (s *Service) voteAndReward(ctx context.Context, charID, teamID, votes int64, itemID int) error {
	voting := s.repo != nil && teamID > 0
	if voting {
		if _, err := s.repo.AddCrossPKVotes(ctx, s.SeasonKey(), teamID, votes); err != nil {
			return err
		}
	}
	err := rewards.Give(ctx, s.items, charID, rewards.Gift{TemplateID: itemID, Qty: 1})
	if err != nil && voting {
		_, undo := s.repo.AddCrossPKVotes(ctx, s.SeasonKey(), teamID, -votes)
		err = errors.Join(err, undo)
	}
	return err
}

func worshipGold(index int) func(*domainchar.Character) error {
	cost := WorshipGoldTier1
	if index == 2 {
		cost = WorshipGoldTier2
	}
	return func(c *domainchar.Character) error {
		_, err := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost)
		return err
	}
}

func (s *Service) TeamCrossPKMobai(ctx context.Context, charID int64, index int) (int, *domainchar.Character) {
	if index < 0 || index > 2 || s.charRepo == nil || charID <= 0 {
		return 39, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return 39, nil
	}
	pay, poor := worshipGold(index), 41
	if index == 0 {
		pay, poor = paySilver(TeamWorshipSilver), 40
	}
	err = rewards.Settle(ctx, s.charRepo, char, pay, func() error {
		return rewards.Give(ctx, s.items, charID, rewards.Gift{TemplateID: WorshipAwardItems[index], Qty: 1})
	})
	switch {
	case errors.Is(err, rewards.ErrCannotPay):
		return poor, char
	case err != nil:
		s.logger.Error("team cross pk worship refunded", zap.Int64("char_id", charID), zap.Error(err))
		return 39, char
	}
	return 38, char
}

func (s *Service) ListVotes(ctx context.Context) map[string]interface{} {
	out := make(map[string]interface{})
	if s.repo == nil {
		return out
	}
	rows, err := s.repo.ListCrossPKVotes(ctx, s.SeasonKey())
	if err != nil {
		return out
	}
	for _, r := range rows {
		out[strconv.FormatInt(r.TeamID, 10)] = int(r.Votes)
	}
	return out
}

func (s *Service) EnrollTeam(ctx context.Context, leaderID int64, rawName string) map[string]interface{} {
	name := strings.TrimSpace(rawName)
	runes := []rune(name)
	if len(runes) < 1 || len(runes) > 8 || leaderID <= 0 {
		return map[string]interface{}{"flag": false, "data": 1}
	}
	rec := domainpk.CrossPKTeamRecord{
		SeasonKey: s.SeasonKey(),
		GroupCode: "A",
		LeaderID:  leaderID,
		TeamName:  name,
		MemberIDs: []int64{leaderID},
		Status:    1,
		AwardTier: 6,
	}
	if s.repo != nil {
		if tid, err := s.repo.UpsertCrossPKTeam(ctx, rec); err == nil {
			rec.TeamID = tid
		}
	}
	s.mu.Lock()
	s.localTeams[leaderID] = &rec
	s.mu.Unlock()
	return map[string]interface{}{"flag": true, "tname": name}
}

func (s *Service) RecordMemberAgree(charID int64, agree bool) map[string]interface{} {
	s.mu.Lock()
	s.pendingVote[charID] = agree
	s.mu.Unlock()
	if !agree {
		return map[string]interface{}{"flag": false, "data": -5}
	}
	return map[string]interface{}{"flag": true, "tname": ""}
}

func (s *Service) ClaimTeamAward(ctx context.Context, charID int64, awardIndex int) (*domainchar.Character, map[string]interface{}) {
	if awardIndex < 1 || awardIndex > 8 || s.charRepo == nil || charID <= 0 {
		return nil, map[string]interface{}{"flag": false}
	}
	s.mu.RLock()
	team := s.localTeams[charID]
	s.mu.RUnlock()
	if team == nil || team.AwardTier <= 0 || awardIndex < team.AwardTier {
		return nil, map[string]interface{}{"flag": false}
	}
	st := s.loadFeature(ctx, charID, domainfeature.FeatureCrossPK)
	claimKey := fmt.Sprintf("claimed_%s_%d", s.SeasonKey(), awardIndex)
	if claimed, _ := st[claimKey].(bool); claimed {
		return nil, map[string]interface{}{"flag": false}
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, map[string]interface{}{"flag": false}
	}
	medalReward := 10
	if awardIndex <= 3 {
		medalReward = (4-awardIndex)*5 + 10
	}
	itemIdx := 0
	if awardIndex <= 2 {
		itemIdx = 2
	} else if awardIndex <= 5 {
		itemIdx = 1
	}
	err = s.payClaim(ctx, char, st, claimKey, WorshipAwardItems[itemIdx], func(c *domainchar.Character) error {
		return errors.Join(
			c.AddCurrency(domainchar.CurrencyAchillesMedal, medalReward),
			c.AddCurrency(domainchar.CurrencyGroupPvpMedal, medalReward))
	})
	if err != nil {
		return nil, map[string]interface{}{"flag": false}
	}
	return char, map[string]interface{}{"flag": true}
}

func (s *Service) payClaim(ctx context.Context, char *domainchar.Character, st map[string]interface{}, claimKey string, itemID int, add func(*domainchar.Character) error) error {
	save := func() error { return s.saveFeature(ctx, char.ID, domainfeature.FeatureCrossPK, st) }
	err := rewards.Claim(func() error {
		st[claimKey] = true
		return save()
	}, func() error {
		return rewards.Settle(ctx, s.charRepo, char, add, func() error {
			return rewards.Give(ctx, s.items, char.ID, rewards.Gift{TemplateID: itemID, Qty: 1})
		})
	}, func() error {
		delete(st, claimKey)
		return save()
	})
	if err != nil {
		s.logger.Error("cross pk reward not paid", zap.Int64("char_id", char.ID), zap.String("claim", claimKey), zap.Error(err))
	}
	return err
}

func (s *Service) GetBetData(ctx context.Context) map[string]interface{} {
	teams := make(map[string]interface{})
	bracket := make([]map[string]interface{}, 0)
	if s.repo != nil {
		if rows, err := s.repo.ListCrossPKVotes(ctx, s.SeasonKey()); err == nil {
			for _, r := range rows {
				teams[strconv.FormatInt(r.TeamID, 10)] = map[string]interface{}{"tname": r.TeamName}
			}
			for i := 0; i+1 < len(rows) && len(bracket) < 4; i += 2 {
				bracket = append(bracket, map[string]interface{}{
					"match": len(bracket) + 1,
					"teamA": rows[i].TeamName,
					"teamB": rows[i+1].TeamName,
				})
			}
		}
	}
	return map[string]interface{}{
		"basicOpen": true,
		"basicGet":  false,
		"data":      map[string]interface{}{},
		"team":      teams,
		"bracket":   bracket,
	}
}

func (s *Service) TransportToArena(ctx context.Context, charID int64) {
	if s.charRepo != nil && charID > 0 {
		_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{MapID: CrossPKArenaMapID, X: 900, Y: 700})
	}
}

func (s *Service) loadFeature(ctx context.Context, charID int64, featureKey string) map[string]interface{} {
	out := make(map[string]interface{})
	if s.featureRepo == nil || charID <= 0 {
		return out
	}
	list, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return rewards.Unread(out)
	}
	for _, st := range list {
		if st != nil && st.FeatureKey == featureKey {
			return rewards.CloneState(st.State)
		}
	}
	return out
}

func (s *Service) saveFeature(ctx context.Context, charID int64, featureKey string, state map[string]interface{}) error {
	if s.featureRepo == nil || charID <= 0 {
		return nil
	}
	if err := rewards.Savable(state); err != nil {
		return err
	}
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  featureKey,
		State:       state,
	})
}

func paySilver(cost int64) func(*domainchar.Character) error {
	return func(c *domainchar.Character) error {
		if !deductSilverAuto(c, cost) {
			return pkgerrors.ErrInsufficientFunds
		}
		return nil
	}
}

func deductSilverAuto(c *domainchar.Character, cost int64) bool {
	if c == nil || c.MoneyBind+c.Money < cost {
		return false
	}
	bindUse := cost
	if bindUse > c.MoneyBind {
		bindUse = c.MoneyBind
	}
	if bindUse > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, bindUse); err != nil {
			return false
		}
	}
	rem := cost - bindUse
	if rem > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoney, rem); err != nil {
			return false
		}
	}
	return true
}

func UnusedItemTypeCheck() domainitem.ItemType {
	return domainitem.ItemTypeMaterial
}
