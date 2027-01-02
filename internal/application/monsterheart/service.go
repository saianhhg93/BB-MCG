// Monster Heart application service: panel state load, slot placement, and slot removal.
package monsterheart

import (
	"context"
	"errors"
	"fmt"
	"sync"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

var (
	ErrInvalidBox      = errors.New("invalid box index")
	ErrInvalidHole     = errors.New("invalid hole index")
	ErrItemNotInBag    = errors.New("item not in monster-heart bag")
	ErrSlotAlreadyFull = errors.New("target hole already occupied")
	ErrSlotEmpty       = errors.New("target hole already empty")
)

type RateProvider interface {
	MonsterHeartRates() (baseRate int, jingshiBonus int)
}

type Service struct {
	repo         domainfeature.Repository
	charRepo     domainchar.Repository
	itemService  *appitem.Service
	gameData     *gamedata.Manager
	rateProvider RateProvider
	logger       *zap.Logger
	lockMu       sync.Mutex
	charLocks    map[int64]*sync.Mutex
}

func (s *Service) lockCharacter(charID int64) func() {
	s.lockMu.Lock()
	if s.charLocks == nil {
		s.charLocks = make(map[int64]*sync.Mutex)
	}
	mu := s.charLocks[charID]
	if mu == nil {
		mu = &sync.Mutex{}
		s.charLocks[charID] = mu
	}
	s.lockMu.Unlock()
	mu.Lock()
	return mu.Unlock
}

func (s *Service) resolveHeartCategory(itemID int) string {
	if s != nil && s.gameData != nil {
		if tpl := s.gameData.GetCreaturehHeart(itemID); tpl != nil && tpl.Type > 0 {
			return CategoryFromHeartType(int(tpl.Type))
		}
	}
	return "te"
}

func NewService(repo domainfeature.Repository, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{repo: repo, logger: logger}
}

func (s *Service) SetCharacterRepository(repo domainchar.Repository) {
	s.charRepo = repo
}

func (s *Service) SetItemService(svc *appitem.Service) {
	s.itemService = svc
}

func (s *Service) SetGameDataManager(mgr *gamedata.Manager) {
	s.gameData = mgr
}

func (s *Service) SetRateProvider(p RateProvider) {
	s.rateProvider = p
}

func (s *Service) Load(ctx context.Context, charID int64) (*State, error) {
	if s == nil || s.repo == nil {
		return NewState(), nil
	}
	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("monsterheart: load feature state: %w", err)
	}
	for _, st := range states {
		if st == nil || st.FeatureKey != domainfeature.FeatureMonsterHeart {
			continue
		}
		return DecodeState(st.State), nil
	}
	return NewState(), nil
}

func (s *Service) saveState(ctx context.Context, charID int64, state *State) error {
	if s == nil || s.repo == nil {
		return nil
	}
	encoded := state.Encode()
	return s.repo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureMonsterHeart,
		State:       encoded,
	})
}

func (s *Service) SetSlot(ctx context.Context, charID int64, bagItemID, holePos, box int) (*State, error) {
	if !IsValidBox(box) {
		return nil, ErrInvalidBox
	}
	if !IsValidHole(holePos) {
		return nil, ErrInvalidHole
	}

	unlock := s.lockCharacter(charID)
	defer unlock()

	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}

	existing := state.GetHoleItem(box, holePos)
	if existing != EmptySlot && existing != 0 {
		return nil, ErrSlotAlreadyFull
	}

	if _, ok := state.TakeBagItem(bagItemID); !ok {
		return nil, ErrItemNotInBag
	}

	state.PlaceInHole(box, holePos, bagItemID)
	s.recomputeCombines(state, box)

	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, fmt.Errorf("monsterheart: save after set: %w", err)
	}

	s.logger.Info("monsterheart: slot set",
		zap.Int64("char_id", charID),
		zap.Int("bag_item_id", bagItemID),
		zap.Int("box", box),
		zap.Int("hole_pos", holePos))

	return state, nil
}

func (s *Service) RemoveSlot(ctx context.Context, charID int64, holePos, box int) (*State, error) {
	if !IsValidBox(box) {
		return nil, ErrInvalidBox
	}
	if !IsValidHole(holePos) {
		return nil, ErrInvalidHole
	}

	unlock := s.lockCharacter(charID)
	defer unlock()

	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}

	existing := state.GetHoleItem(box, holePos)
	if existing == EmptySlot || existing == 0 {
		return nil, ErrSlotEmpty
	}

	prev := state.ClearHole(box, holePos)
	state.ReturnBagItem(s.resolveHeartCategory(prev), prev)
	s.recomputeCombines(state, box)

	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, fmt.Errorf("monsterheart: save after remove: %w", err)
	}

	s.logger.Info("monsterheart: slot removed",
		zap.Int64("char_id", charID),
		zap.Int("box", box),
		zap.Int("hole_pos", holePos))

	return state, nil
}

func (s *Service) AddToBag(ctx context.Context, charID int64, heartType, heartTemplateID, count int) (*State, error) {
	if heartTemplateID <= 0 || count <= 0 {
		return nil, ErrInvalidBox
	}
	unlock := s.lockCharacter(charID)
	defer unlock()

	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}
	cat := CategoryFromHeartType(heartType)
	state.AddBagItem(cat, heartTemplateID, count)
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, fmt.Errorf("monsterheart: save after add bag: %w", err)
	}
	return state, nil
}

func (s *Service) AddHeartToBag(ctx context.Context, charID int64, heartType, heartTemplateID, count int) (map[string]interface{}, error) {
	state, err := s.AddToBag(ctx, charID, heartType, heartTemplateID, count)
	if err != nil {
		return nil, err
	}
	return state.Encode(), nil
}

func (s *Service) RemoveFromBag(ctx context.Context, charID int64, heartType, heartTemplateID, count int) (*State, error) {
	if heartTemplateID <= 0 || count <= 0 {
		return nil, ErrInvalidBox
	}
	unlock := s.lockCharacter(charID)
	defer unlock()

	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}
	cat := CategoryFromHeartType(heartType)
	if entry, ok := state.Bag[cat][heartTemplateID]; !ok || entry.N < count {
		foundCat, found := state.CategoryOf(heartTemplateID)
		if !found || state.Bag[foundCat][heartTemplateID].N < count {
			return nil, ErrItemNotInBag
		}
		cat = foundCat
	}
	consumeStateBagHeart(state, cat, heartTemplateID, count)
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, fmt.Errorf("monsterheart: save after remove bag: %w", err)
	}
	return state, nil
}

func (s *Service) RemoveHeartFromBag(ctx context.Context, charID int64, heartType, heartTemplateID, count int) error {
	_, err := s.RemoveFromBag(ctx, charID, heartType, heartTemplateID, count)
	return err
}
