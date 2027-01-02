// Medal (Ấn Chương) application service: panel state persistence, per-character locking,
// and bag grant/removal/arrange operations.
package medal

import (
	"context"
	"errors"
	"fmt"
	"sync"

	domainchar "mcgame-server/internal/domain/character"
	domainmedal "mcgame-server/internal/domain/medal"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

const featureKey = domainfeature.FeatureMedal

var (
	ErrInvalidArgs   = errors.New("ấn chương: tham số không hợp lệ")
	ErrSlotEmpty     = errors.New("ấn chương: ô trống")
	ErrSlotOccupied  = errors.New("ấn chương: ô đã có ấn chương")
	ErrBagFull       = errors.New("Túi Ấn Chương đã đầy")
	ErrUnknownMedal  = errors.New("ấn chương: ấn chương không hợp lệ")
	ErrWrongSlot     = errors.New("Vị trí không đúng")
	ErrLevelTooLow   = errors.New("Cấp độ không đủ")
	ErrUpLevelTooLow = errors.New("Cấp độ nhân vật không đủ")
	ErrMaxLevel      = errors.New("Đã đạt cấp cao nhất")
	ErrInsufficient  = errors.New("Không đủ kinh nghiệm thăng cấp")
	ErrRareProtected = errors.New("ban")
)

type CharacterReader interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
}

type Service struct {
	featureRepo domainfeature.Repository
	charReader  CharacterReader
	gameData    *gamedata.Manager
	logger      *zap.Logger
	charLocks   sync.Map
}

func (s *Service) lockChar(charID int64) func() {
	v, _ := s.charLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func NewService(featureRepo domainfeature.Repository, gameData *gamedata.Manager, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{featureRepo: featureRepo, gameData: gameData, logger: logger}
}

func (s *Service) SetCharacterReader(reader CharacterReader) {
	s.charReader = reader
}

func (s *Service) characterLevel(ctx context.Context, charID int64) (int, error) {
	if s.charReader == nil {
		return -1, nil
	}
	char, err := s.charReader.FindByID(ctx, charID)
	if err != nil {
		return 0, fmt.Errorf("medal: load character: %w", err)
	}
	if char == nil {
		return 0, ErrInvalidArgs
	}
	return char.Level, nil
}

func (s *Service) loadState(ctx context.Context, charID int64) (*State, error) {
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("medal: load feature states: %w", err)
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == featureKey {
			return stateFromMap(st.State), nil
		}
	}
	return defaultState(), nil
}

func (s *Service) loadNormalizedState(ctx context.Context, charID int64) (*State, bool, error) {
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, false, err
	}
	changed := domainmedal.NormalizeState(state, s.gameData)
	return state, changed, nil
}

func (s *Service) saveState(ctx context.Context, charID int64, state *State) error {
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  featureKey,
		State:       state.ToPersist(),
	})
}

func (s *Service) GetInfo(ctx context.Context, charID int64) (map[string]interface{}, error) {
	defer s.lockChar(charID)()
	state, changed, err := s.loadNormalizedState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if changed {
		if err := s.saveState(ctx, charID, state); err != nil {
			return nil, err
		}
	}
	return state.InfoWire(), nil
}

func (s *Service) AddMedalToBag(ctx context.Context, charID int64, tid, count int) (int, int, error) {
	if tid <= 0 || count <= 0 {
		return 0, 0, ErrInvalidArgs
	}
	if s.gameData == nil || !domainmedal.IsEquippableMedal(s.gameData.GetMedal(tid)) {
		return 0, 0, ErrUnknownMedal
	}
	defer s.lockChar(charID)()
	state, _, err := s.loadNormalizedState(ctx, charID)
	if err != nil {
		return 0, 0, err
	}
	slot, total, ok := state.PlaceInBag(tid, count)
	if !ok {
		return 0, 0, ErrBagFull
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return 0, 0, err
	}
	return slot, total, nil
}

func (s *Service) RemoveMedalFromBag(ctx context.Context, charID int64, tid, count int) error {
	if tid <= 0 || count <= 0 {
		return ErrInvalidArgs
	}
	defer s.lockChar(charID)()
	state, _, err := s.loadNormalizedState(ctx, charID)
	if err != nil {
		return err
	}
	if slot := state.FindInventoryStackSlot(tid); slot > 0 {
		entry := state.Bag[slot]
		if entry.N <= count {
			delete(state.Bag, slot)
		} else {
			entry.N -= count
			state.Bag[slot] = entry
		}
		return s.saveState(ctx, charID, state)
	}
	return nil
}

func (s *Service) ArrangeBag(ctx context.Context, charID int64) (map[string]interface{}, error) {
	defer s.lockChar(charID)()
	state, _, err := s.loadNormalizedState(ctx, charID)
	if err != nil {
		return nil, err
	}
	ordered := orderedInventory(state)
	for slot := range state.Bag {
		if isInventory(slot) {
			delete(state.Bag, slot)
		}
	}
	for i, entry := range ordered {
		slot := i + 1
		entry.I = slot
		state.Bag[slot] = entry
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state.BagToWire(), nil
}

func orderedInventory(state *State) []BagEntry {
	ordered := make([]BagEntry, 0, len(state.Bag))
	for slot := 1; slot <= bagDisplayCap; slot++ {
		if entry, ok := state.Bag[slot]; ok {
			ordered = append(ordered, entry)
		}
	}
	for slot := bagDisplayCap + 1; slot <= bagMaxID; slot++ {
		if entry, ok := state.Bag[slot]; ok {
			ordered = append(ordered, entry)
		}
	}
	return ordered
}
