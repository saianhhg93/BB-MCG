// Open-sourced by BaoLT

// PRS chip collect draws:
// - freePRSCollect: deducts 1 realSoulWater (228), grants +25 realSoulStone (226), 10% chip.
// - goldPRSCollect: deducts 148 gold, grants +25 realSoulStone, 20% chip else +148 realSoulCrystal (227).
// - goldPRSCollectThree: deducts 888 gold, grants +150 realSoulStone, 6 rolls with >=1 guaranteed chip and +148 crystal per miss.
package prs

import (
	"context"
	"errors"
	"fmt"
	"sort"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	freeCollectWaterCost       = 1
	freeCollectStoneGain       = 25
	freeCollectChipChancePct   = 10
	goldCollectCost            = 148
	goldCollectStoneGain       = 25
	goldCollectChipChancePct   = 20
	goldCollectMissCrystalGain = 148
	goldCollectThreeCost       = 888
	goldCollectThreeRolls      = 6
	goldCollectThreeStoneGain  = 150
	freeCollectDailyLimit      = 5
	dayLayout                  = "2006-01-02"
)

var (
	ErrInsufficientGold = errors.New("prs: không đủ vàng")
	ErrFreeCollectLimit = errors.New("prs: đã hết lượt nhận miễn phí hôm nay")
	ErrNoChipPool       = errors.New("prs: không có mảnh vỡ trong kho dữ liệu")
)

type CollectResult struct {
	State         *State
	Rewards       []ChipReward
	GoldSpent     int64
	GoldAfter     int64
	WaterSpent    int
	WaterAfter    int
	StoneGained   int
	StoneAfter    int
	CrystalGained int
	CrystalAfter  int
}

var chipDrawWeights = map[int]int{
	1:  1,
	2:  1,
	3:  1,
	4:  1,
	5:  1,
	6:  1,
	7:  1,
	8:  1,
	9:  1,
	10: 1,
}

type weightedChip struct {
	id     int
	weight int
}

func (s *Service) drawPool() ([]weightedChip, int) {
	ids := make([]int, 0, len(chipDrawWeights))
	for id := range chipDrawWeights {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	pool := make([]weightedChip, 0, len(ids))
	total := 0
	for _, id := range ids {
		weight := chipDrawWeights[id]
		if weight <= 0 {
			continue
		}
		if s.gameData == nil || s.gameData.GetPrsChip(id) == nil {
			continue
		}
		pool = append(pool, weightedChip{id: id, weight: weight})
		total += weight
	}
	return pool, total
}

func (s *Service) drawChip() (int, bool) {
	pool, total := s.drawPool()
	if total <= 0 {
		return 0, false
	}
	roll := s.rng.Intn(total)
	for _, wc := range pool {
		roll -= wc.weight
		if roll < 0 {
			return wc.id, true
		}
	}
	return pool[len(pool)-1].id, true
}

func (s *Service) chipTableID(chipID int) int {
	if s.gameData == nil {
		return 0
	}
	if tpl := s.gameData.GetPrsChip(chipID); tpl != nil {
		return tpl.TableID()
	}
	return 0
}

func (s *Service) today() string {
	return gametime.DayKey(s.nowFn())
}

func (s *Service) FreeCollect(ctx context.Context, charID int64) (*CollectResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, total := s.drawPool(); total <= 0 {
		return nil, ErrNoChipPool
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char.RealSoulWater < freeCollectWaterCost {
		return nil, ErrInsufficientWater
	}

	clonedBag := cloneChipBag(state.ChipBag)
	var rewards []ChipReward
	if s.rng.Intn(100) < freeCollectChipChancePct {
		rewards, err = s.applyDrawsToBag(clonedBag, 1)
		if err != nil {
			return nil, err
		}
	}

	if err := char.DeductCurrency(domainchar.CurrencyRealSoulWater, freeCollectWaterCost); err != nil {
		return nil, ErrInsufficientWater
	}
	_ = char.AddCurrency(domainchar.CurrencyRealSoulStone, freeCollectStoneGain)
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, fmt.Errorf("prs: update currency for free collect: %w", err)
	}

	state.ChipBag = clonedBag
	if err := s.saveState(ctx, charID, state); err != nil {
		_ = char.AddCurrency(domainchar.CurrencyRealSoulWater, freeCollectWaterCost)
		_ = char.DeductCurrency(domainchar.CurrencyRealSoulStone, freeCollectStoneGain)
		_ = s.charRepo.Update(ctx, char)
		return nil, err
	}

	return &CollectResult{
		State:       state,
		Rewards:     rewards,
		WaterSpent:  freeCollectWaterCost,
		WaterAfter:  char.RealSoulWater,
		StoneGained: freeCollectStoneGain,
		StoneAfter:  char.RealSoulStone,
	}, nil
}

func (s *Service) GoldCollect(ctx context.Context, charID int64) (*CollectResult, error) {
	return s.goldCollect(ctx, charID, goldCollectCost, 1, goldCollectStoneGain, false)
}

func (s *Service) GoldCollectThree(ctx context.Context, charID int64) (*CollectResult, error) {
	return s.goldCollect(ctx, charID, goldCollectThreeCost, goldCollectThreeRolls, goldCollectThreeStoneGain, true)
}

func (s *Service) goldCollect(ctx context.Context, charID int64, goldCost int64, rolls int, stoneGain int, guaranteeChip bool) (*CollectResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, total := s.drawPool(); total <= 0 {
		return nil, ErrNoChipPool
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char.Gold < goldCost {
		return nil, ErrInsufficientGold
	}

	chipsWon := 0
	crystalMisses := 0
	for i := 0; i < rolls; i++ {
		if s.rng.Intn(100) < goldCollectChipChancePct {
			chipsWon++
		} else {
			crystalMisses++
		}
	}
	if guaranteeChip && chipsWon == 0 && rolls > 0 {
		chipsWon = 1
		if crystalMisses > 0 {
			crystalMisses--
		}
	}

	clonedBag := cloneChipBag(state.ChipBag)
	var rewards []ChipReward
	if chipsWon > 0 {
		rewards, err = s.applyDrawsToBag(clonedBag, chipsWon)
		if err != nil {
			return nil, err
		}
	}

	crystalGain := crystalMisses * goldCollectMissCrystalGain
	char.Gold -= goldCost
	_ = char.AddCurrency(domainchar.CurrencyRealSoulStone, stoneGain)
	if crystalGain > 0 {
		_ = char.AddCurrency(domainchar.CurrencyRealSoulCrystal, crystalGain)
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, fmt.Errorf("prs: deduct gold: %w", err)
	}

	state.ChipBag = clonedBag
	if err := s.saveState(ctx, charID, state); err != nil {
		s.logger.Error("prs: gold deducted but chip save failed",
			zap.Int64("char_id", charID), zap.Int64("cost", goldCost), zap.Error(err))
		char.Gold += goldCost
		_ = char.DeductCurrency(domainchar.CurrencyRealSoulStone, stoneGain)
		if crystalGain > 0 {
			_ = char.DeductCurrency(domainchar.CurrencyRealSoulCrystal, crystalGain)
		}
		_ = s.charRepo.Update(ctx, char)
		return nil, err
	}

	return &CollectResult{
		State:         state,
		Rewards:       rewards,
		GoldSpent:     goldCost,
		GoldAfter:     char.Gold,
		StoneGained:   stoneGain,
		StoneAfter:    char.RealSoulStone,
		CrystalGained: crystalGain,
		CrystalAfter:  char.RealSoulCrystal,
	}, nil
}

func (s *Service) applyDrawsToBag(bag map[int]ChipSlot, qty int) ([]ChipReward, error) {
	rewards := make([]ChipReward, 0, qty)
	for i := 0; i < qty; i++ {
		chipID, ok := s.drawChip()
		if !ok {
			return nil, ErrNoChipPool
		}
		if !addChipToBag(bag, chipID, 1) {
			return nil, ErrChipBagFull
		}
		rewards = append(rewards, ChipReward{TableID: s.chipTableID(chipID), ID: chipID, Num: 1})
	}
	return mergeRewards(rewards), nil
}

func mergeRewards(rewards []ChipReward) []ChipReward {
	if len(rewards) <= 1 {
		return rewards
	}
	index := map[int]int{}
	merged := make([]ChipReward, 0, len(rewards))
	for _, r := range rewards {
		if pos, ok := index[r.ID]; ok {
			merged[pos].Num += r.Num
			continue
		}
		index[r.ID] = len(merged)
		merged = append(merged, r)
	}
	return merged
}
