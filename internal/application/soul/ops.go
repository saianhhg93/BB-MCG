// Open-sourced by BaoLT

// Soul exp-pool operations: levelling a gem (soulLevelUp, char + pet variants),
// pouring soul exp into a gem (putInToExp), and dissolving gems back into the
// soul-exp / chip pools (transformExp single + bulk).
//
// Model (PetSoulPanel, TipSoul, SoulExpPanel): each TBL_PET_SOUL row is one gem at one level and the next
// level is the next id. A gem keeps the exp poured into it; it reaches the next level when that exp is at
// least the row's up_exp, so a level-up spends up_exp minus what the gem already holds. Both clients show
// slot exp + row exp as the gem's worth, which is what dissolving returns, plus the row's chips. putInToExp
// carries the slider as a fraction of min(missing exp, pool). Locked gems cannot be dissolved.
package soul

import (
	"context"
	"fmt"
	"math"

	domainchar "mcgame-server/internal/domain/character"
)

const maxSoulLevel = 10

func (s *Service) loadChar(ctx context.Context, charID int64) (*domainchar.Character, error) {
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char == nil {
		return nil, ErrCharacterNotFound
	}
	return char, nil
}

func (s *Service) nextSoulID(sid int) (int, bool) {
	current, next := s.petSoulTemplate(sid), s.petSoulTemplate(sid+1)
	if current == nil || next == nil || current.Level >= maxSoulLevel || next.Level != current.Level+1 {
		return 0, false
	}
	return sid + 1, true
}

func (s *Service) missingExp(gem SoulSlot) int64 {
	return max(0, s.upExpFor(gem.Sid)-gem.Exp)
}

func (s *Service) promoteGem(gem SoulSlot) SoulSlot {
	if next, ok := s.nextSoulID(gem.Sid); ok && s.missingExp(gem) == 0 {
		gem.Sid = next
	}
	return gem
}

func (s *Service) pourExp(ctx context.Context, charID int64, gem SoulSlot, amountOf func(missing, pool int64) int64) (SoulSlot, int64, error) {
	if gem.Sid <= 0 {
		return gem, 0, ErrSlotEmpty
	}
	if _, ok := s.nextSoulID(gem.Sid); !ok {
		return gem, 0, ErrSoulMaxLevel
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return gem, 0, err
	}
	amount := amountOf(s.missingExp(gem), char.SoulExp)
	if amount < 0 || char.SoulExp < amount {
		return gem, 0, ErrInsufficientExp
	}
	char.SoulExp -= amount
	if err := s.charRepo.Update(ctx, char); err != nil {
		return gem, 0, fmt.Errorf("soul: spend soul exp: %w", err)
	}
	gem.Exp += amount
	return s.promoteGem(gem), char.SoulExp, nil
}

func wholeLevel(missing, _ int64) int64 { return missing }

func (s *Service) SoulLevelUp(ctx context.Context, charID int64, slot int) (map[string]any, int64, error) {
	return s.pourIntoBag(ctx, charID, slot, wholeLevel)
}

func (s *Service) PutInToExp(ctx context.Context, charID int64, slot int, ratio float64) (map[string]any, int64, error) {
	if math.IsNaN(ratio) || ratio <= 0 || ratio > 1 {
		return nil, 0, ErrInsufficientExp
	}
	return s.pourIntoBag(ctx, charID, slot, func(missing, pool int64) int64 {
		if amount := int64(math.Round(float64(min(missing, pool)) * ratio)); amount > 0 {
			return amount
		}
		return -1
	})
}

func (s *Service) pourIntoBag(ctx context.Context, charID int64, slot int, amountOf func(missing, pool int64) int64) (map[string]any, int64, error) {
	state, err := s.loadCharState(ctx, charID)
	if err != nil {
		return nil, 0, err
	}
	gem, soulExp, err := s.pourExp(ctx, charID, state.Slots[slot], amountOf)
	if err != nil {
		return nil, 0, err
	}
	state.Slots[slot] = gem
	if err := s.saveCharState(ctx, charID, state); err != nil {
		return nil, 0, err
	}
	return slotWire(slot, gem, 0), soulExp, nil
}

func (s *Service) SoulLevelUpPet(ctx context.Context, charID, petID int64, slot int) (map[string]any, int64, error) {
	slot = stripPetWire(slot)
	state, err := s.ownedPetState(ctx, charID, petID)
	if err != nil {
		return nil, 0, err
	}
	gem, soulExp, err := s.pourExp(ctx, charID, state.Slots[slot], wholeLevel)
	if err != nil {
		return nil, 0, err
	}
	state.Slots[slot] = gem
	if err := s.savePetState(ctx, petID, state); err != nil {
		return nil, 0, err
	}
	return slotWire(slot, gem, petSoulWireOffset), soulExp, nil
}

func (s *Service) dissolveExp(gem SoulSlot) int64 {
	if tpl := s.petSoulTemplate(gem.Sid); tpl != nil {
		return gem.Exp + int64(tpl.Exp)
	}
	return gem.Exp
}

func (s *Service) TransformExp(ctx context.Context, charID int64, slot int) (map[string]any, error) {
	state, err := s.loadCharState(ctx, charID)
	if err != nil {
		return nil, err
	}
	gem, ok := state.Slots[slot]
	if !ok {
		return nil, ErrSlotEmpty
	}
	if gem.Lock {
		return nil, ErrSlotLocked
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	char.SoulExp += s.dissolveExp(gem)
	char.SoulPoints += s.dissolveChip(gem.Sid)
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, fmt.Errorf("soul: credit dissolve: %w", err)
	}
	delete(state.Slots, slot)
	if err := s.saveCharState(ctx, charID, state); err != nil {
		return nil, err
	}
	return map[string]any{
		"f":       1,
		"index":   slot,
		"soulExp": char.SoulExp,
		"chip":    char.SoulPoints,
	}, nil
}

func (s *Service) TransformAllExp(ctx context.Context, charID int64, threshold int) (map[string]any, error) {
	state, err := s.loadCharState(ctx, charID)
	if err != nil {
		return nil, err
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	dissolved := map[string]any{}
	for idx, gem := range state.Slots {
		if tpl := s.petSoulTemplate(gem.Sid); gem.Lock || tpl == nil || int(tpl.Color) >= max(threshold, 1) {
			continue
		}
		char.SoulExp += s.dissolveExp(gem)
		char.SoulPoints += s.dissolveChip(gem.Sid)
		delete(state.Slots, idx)
		dissolved[formatInt(idx)] = map[string]any{"f": 1, "index": idx}
	}
	if len(dissolved) > 0 {
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, fmt.Errorf("soul: credit dissolve-all: %w", err)
		}
		if err := s.saveCharState(ctx, charID, state); err != nil {
			return nil, err
		}
	}
	return map[string]any{
		"data":    dissolved,
		"soulExp": char.SoulExp,
		"chip":    char.SoulPoints,
	}, nil
}
