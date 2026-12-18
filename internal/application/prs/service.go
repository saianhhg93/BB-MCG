// Open-sourced by BaoLT

// PRS — "Chân Hồn Thần Thú" (Pet Real Soul) — panel application service.
// Persists character_feature_states (feature_key='prs'), upgrades soul-tree nodes via
// TBL_PRS_TREE NextID and CostStone, moves chips between chipBag and excBag, and
// exchanges realSoulCrystal for chips. Collect draws live in collect.go, 3-distinct-chip
// swaps live in swap.go, and divine-form activation/equip live in forms.go.
package prs

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	featureKey      = domainfeature.FeaturePRS
	maxChipBagSlots = 100
	directionToExc  = 1
	directionToChip = 2
)

var (
	ErrCharacterMissing    = errors.New("prs: không tìm thấy nhân vật")
	ErrMaxTree             = errors.New("prs: cây chân hồn đã đạt tối đa")
	ErrInsufficientStone   = errors.New("prs: không đủ chân hồn thạch")
	ErrInsufficientCrystal = errors.New("prs: không đủ kết tinh thần dụ")
	ErrInsufficientWater   = errors.New("prs: không đủ lộ thu thập")
	ErrUnknownChip         = errors.New("prs: mảnh vỡ không hợp lệ")
	ErrUnknownShow         = errors.New("prs: hình dạng không hợp lệ")
	ErrInsufficientChips   = errors.New("prs: không đủ mảnh vỡ")
	ErrAlreadyActivated    = errors.New("prs: hình dạng đã kích hoạt")
	ErrChipBagFull         = errors.New("prs: túi mảnh vỡ đã đầy")
	ErrInvalidArgs         = errors.New("prs: tham số không hợp lệ")
)

type ItemConsumer interface {
	ConsumeItemsByTemplateID(ctx context.Context, charID int64, templateID int, count int) (bool, error)
}

type TreeUpgradeResult struct {
	State      *State
	StoneSpent int
	StoneAfter int
}

type ExchangeChipResult struct {
	State        *State
	Reward       *ChipReward
	CrystalSpent int
	CrystalAfter int
}

type ChipReward struct {
	TableID int
	ID      int
	Num     int
}

type Service struct {
	featureRepo  domainfeature.Repository
	charRepo     domainchar.Repository
	gameData     *gamedata.Manager
	logger       *zap.Logger
	mu           sync.Mutex
	rng          *rand.Rand
	nowFn        func() time.Time
	itemConsumer ItemConsumer
}

func (s *Service) SetItemConsumer(ic ItemConsumer) {
	if s == nil || ic == nil {
		return
	}
	s.itemConsumer = ic
}

func NewService(featureRepo domainfeature.Repository, charRepo domainchar.Repository, gameData *gamedata.Manager, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		featureRepo: featureRepo,
		charRepo:    charRepo,
		gameData:    gameData,
		logger:      logger,
		rng:         rand.New(rand.NewSource(time.Now().UnixNano())),
		nowFn:       gametime.Now,
	}
}

func (s *Service) SetNowFunc(fn func() time.Time) {
	if fn != nil {
		s.nowFn = fn
	}
}

func (s *Service) SetRandSource(src rand.Source) {
	if src == nil {
		return
	}
	s.rng = rand.New(src)
}

func (s *Service) loadState(ctx context.Context, charID int64) (*State, error) {
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("prs: load feature states: %w", err)
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == featureKey {
			return stateFromMap(st.State), nil
		}
	}
	return defaultState(), nil
}

func (s *Service) saveState(ctx context.Context, charID int64, state *State) error {
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  featureKey,
		State:       state.toPersist(),
	})
}

func (s *Service) loadChar(ctx context.Context, charID int64) (*domainchar.Character, error) {
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("prs: load character: %w", err)
	}
	if char == nil {
		return nil, ErrCharacterMissing
	}
	return char, nil
}

func (s *Service) GetPanel(ctx context.Context, charID int64) (map[string]interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	return state.toWire(), nil
}

func (s *Service) ChipBagWire(ctx context.Context, charID int64) (map[string]interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	return chipBagToWire(state.ChipBag), nil
}

func (s *Service) AddSoulTreeLvl(ctx context.Context, charID int64) (*TreeUpgradeResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.gameData == nil {
		return nil, ErrMaxTree
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	currentTid, _ := strconv.Atoi(state.Tid)
	if currentTid <= 0 {
		currentTid = 1
	}
	curTpl := s.gameData.GetPrsTree(currentTid)
	if curTpl == nil {
		return nil, ErrMaxTree
	}
	nextTid := int(curTpl.NextID)
	if nextTid <= 0 || s.gameData.GetPrsTree(nextTid) == nil {
		return nil, ErrMaxTree
	}

	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	cost := int(curTpl.CostStone)
	if cost > 0 {
		if err := char.DeductCurrency(domainchar.CurrencyRealSoulStone, cost); err != nil {
			return nil, ErrInsufficientStone
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, fmt.Errorf("prs: deduct soul stone: %w", err)
		}
	}

	state.Tid = strconv.Itoa(nextTid)
	if err := s.saveState(ctx, charID, state); err != nil {
		if cost > 0 {
			_ = char.AddCurrency(domainchar.CurrencyRealSoulStone, cost)
			_ = s.charRepo.Update(ctx, char)
		}
		return nil, err
	}
	return &TreeUpgradeResult{
		State:      state,
		StoneSpent: cost,
		StoneAfter: char.RealSoulStone,
	}, nil
}

func (s *Service) MoveChip(ctx context.Context, charID int64, fromPos, toPos, direction int) (*State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if fromPos <= 0 || toPos <= 0 {
		return nil, ErrInvalidArgs
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	switch direction {
	case directionToExc:
		if fromPos > maxChipBagSlots || toPos > excBagSlots {
			return nil, ErrInvalidArgs
		}
		swapChipSlots(state.ChipBag, fromPos, state.ExcBag, toPos)
	case directionToChip:
		if fromPos > excBagSlots || toPos > maxChipBagSlots {
			return nil, ErrInvalidArgs
		}
		swapChipSlots(state.ExcBag, fromPos, state.ChipBag, toPos)
	default:
		return nil, ErrInvalidArgs
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state, nil
}

func (s *Service) ExchangeChip(ctx context.Context, charID int64, chipID int) (*ExchangeChipResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.gameData == nil {
		return nil, ErrUnknownChip
	}
	tpl := s.gameData.GetPrsChip(chipID)
	if tpl == nil {
		return nil, ErrUnknownChip
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	clonedBag := cloneChipBag(state.ChipBag)
	if !addChipToBag(clonedBag, chipID, 1) {
		return nil, ErrChipBagFull
	}

	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	cost := int(tpl.CostCrystal)
	if err := char.DeductCurrency(domainchar.CurrencyRealSoulCrystal, cost); err != nil {
		return nil, ErrInsufficientCrystal
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, fmt.Errorf("prs: deduct crystal: %w", err)
	}
	state.ChipBag = clonedBag
	if err := s.saveState(ctx, charID, state); err != nil {
		if cost > 0 {
			_ = char.AddCurrency(domainchar.CurrencyRealSoulCrystal, cost)
			_ = s.charRepo.Update(ctx, char)
		}
		return nil, err
	}
	reward := &ChipReward{TableID: tpl.TableID(), ID: chipID, Num: 1}
	return &ExchangeChipResult{
		State:        state,
		Reward:       reward,
		CrystalSpent: cost,
		CrystalAfter: char.RealSoulCrystal,
	}, nil
}

func swapChipSlots(fromBag map[int]ChipSlot, fromPos int, toBag map[int]ChipSlot, toPos int) {
	fromSlot, fromOK := fromBag[fromPos]
	toSlot, toOK := toBag[toPos]
	if toOK {
		fromBag[fromPos] = toSlot
	} else {
		delete(fromBag, fromPos)
	}
	if fromOK {
		toBag[toPos] = fromSlot
	} else {
		delete(toBag, toPos)
	}
}

func addChipToBag(bag map[int]ChipSlot, chipID, num int) bool {
	for pos, slot := range bag {
		if slot.ChipID == chipID {
			slot.ChipNum += num
			bag[pos] = slot
			return true
		}
	}
	pos := firstFreeChipPos(bag, maxChipBagSlots)
	if pos == 0 {
		return false
	}
	bag[pos] = ChipSlot{ChipID: chipID, ChipNum: num}
	return true
}

func consumeChips(bag map[int]ChipSlot, chipID, num int) bool {
	total := 0
	for _, slot := range bag {
		if slot.ChipID == chipID {
			total += slot.ChipNum
		}
	}
	if total < num {
		return false
	}
	remaining := num
	for pos, slot := range bag {
		if slot.ChipID != chipID || remaining <= 0 {
			continue
		}
		take := min(slot.ChipNum, remaining)
		slot.ChipNum -= take
		remaining -= take
		if slot.ChipNum <= 0 {
			delete(bag, pos)
		} else {
			bag[pos] = slot
		}
	}
	return true
}
