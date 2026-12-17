// Temporary soul bag dissolution (transformExpInPanel) for single-slot and color-filtered batch exp conversion.
package soul

import (
	"context"
	"fmt"
	"strconv"
)

const defaultTempDissolveExp int64 = 20

func (s *Service) dissolveTempExp(sid int) int64 {
	if tpl := s.petSoulTemplate(sid); tpl != nil && tpl.Exp > 0 {
		return int64(tpl.Exp)
	}
	return defaultTempDissolveExp
}

func (s *Service) TransformTempSlot(ctx context.Context, charID int64, tempSlot int) (map[string]any, error) {
	state, err := s.loadCharState(ctx, charID)
	if err != nil {
		return nil, err
	}
	sid, ok := state.TempBag[tempSlot]
	if !ok || sid <= 0 {
		return nil, ErrSlotEmpty
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	char.SoulExp += s.dissolveTempExp(sid)
	char.SoulPoints += s.dissolveChip(sid)
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, fmt.Errorf("soul: credit temp dissolve: %w", err)
	}
	delete(state.TempBag, tempSlot)
	if err := s.saveCharState(ctx, charID, state); err != nil {
		return nil, err
	}
	return map[string]any{
		"index":   tempSlot,
		"soulExp": char.SoulExp,
		"chip":    char.SoulPoints,
	}, nil
}

func (s *Service) TransformAllTempByColor(ctx context.Context, charID int64, threshold int) (map[string]any, error) {
	if threshold <= 0 {
		threshold = 1
	}
	state, err := s.loadCharState(ctx, charID)
	if err != nil {
		return nil, err
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	dissolved := make(map[string]any)
	for slot, sid := range state.TempBag {
		if sid <= 0 {
			continue
		}
		tpl := s.petSoulTemplate(sid)
		if tpl != nil && int(tpl.Color) >= threshold {
			continue
		}
		char.SoulExp += s.dissolveTempExp(sid)
		char.SoulPoints += s.dissolveChip(sid)
		dissolved[strconv.Itoa(slot)] = map[string]any{"index": slot}
		delete(state.TempBag, slot)
	}
	if len(dissolved) > 0 {
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, fmt.Errorf("soul: credit temp dissolve-all: %w", err)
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
