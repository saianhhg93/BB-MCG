// Decoration Show activation, expiration cleanup, 10x hole upgrade batch, and display-level changes.
package dress

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

type decoShowGameData interface {
	GetDecoShow(id int) *models.DecoShowTemplate
}

type DecoShowResult struct {
	State     *DecoHoleState
	GoldAfter int64
	GoldSpent int64
}

type DecoExpireResult struct {
	State            *DecoHoleState
	RemovedPositions []int
}

type ChangeShowLvlResult struct {
	State           *DecoHoleState
	ShouldBroadcast bool
}

func (s *DecoHoleService) EquipDecoShow(ctx context.Context, charID int64, showID, position int) (*DecoHoleState, error) {
	if position < decoHolePositionMin || position > decoHolePositionMax || showID <= 0 {
		return nil, ErrDecoHoleInvalidPosition
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	hole := state.Positions[position]
	if hole == nil {
		return nil, ErrDecoHoleInvalidPosition
	}
	doc := parseActiveFlagDoc(hole.ActiveFlag)
	if doc.S[strconv.Itoa(showID)] == 0 {
		return state, errors.New("deco_show: show not activated")
	}
	hole.Did = int64(showID)
	hole.IsShow = 1
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state, nil
}

func (s *DecoHoleService) EquipOffDecoShow(ctx context.Context, charID int64, showID, position int) (*DecoHoleState, error) {
	if position < decoHolePositionMin || position > decoHolePositionMax {
		return nil, ErrDecoHoleInvalidPosition
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	hole := state.Positions[position]
	if hole == nil {
		return nil, ErrDecoHoleInvalidPosition
	}
	if showID <= 0 || hole.Did == int64(showID) {
		hole.Did = 0
		if err := s.saveState(ctx, charID, state); err != nil {
			return nil, err
		}
	}
	return state, nil
}

func (s *DecoHoleService) HideDecoShow(ctx context.Context, charID int64, position int) (*DecoHoleState, error) {
	if position < decoHolePositionMin || position > decoHolePositionMax {
		return nil, ErrDecoHoleInvalidPosition
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	hole := state.Positions[position]
	if hole == nil {
		return nil, ErrDecoHoleInvalidPosition
	}
	hole.IsShow = 0
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state, nil
}

func (s *DecoHoleService) ShowDecoShow(ctx context.Context, charID int64, position int) (*DecoHoleState, error) {
	if position < decoHolePositionMin || position > decoHolePositionMax {
		return nil, ErrDecoHoleInvalidPosition
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	hole := state.Positions[position]
	if hole == nil {
		return nil, ErrDecoHoleInvalidPosition
	}
	hole.IsShow = 1
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state, nil
}

func (s *DecoHoleService) ActiveDecoShow(ctx context.Context, charID int64, decoShowID, position int) (*DecoShowResult, error) {
	if position < decoHolePositionMin || position > decoHolePositionMax || decoShowID <= 0 {
		return nil, ErrDecoHoleInvalidPosition
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	hole := state.Positions[position]
	if hole == nil {
		return nil, ErrDecoHoleInvalidPosition
	}

	doc := parseActiveFlagDoc(hole.ActiveFlag)
	key := strconv.Itoa(decoShowID)
	if doc.S[key] == 1 {
		char, _ := s.charRepo.FindByID(ctx, charID)
		var g int64
		if char != nil {
			g = char.Gold
		}
		return &DecoShowResult{State: state, GoldAfter: g}, nil
	}

	goldCost := int64(0)
	if provider, ok := s.gameDataMgr.(decoShowGameData); ok && provider != nil {
		if tpl := provider.GetDecoShow(decoShowID); tpl != nil && tpl.ActiveGold > 0 {
			goldCost = int64(tpl.ActiveGold)
		}
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, errors.New("deco_show: character not found")
	}
	if goldCost > 0 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, goldCost); err != nil {
			return nil, ErrInsufficientGold
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, err
		}
	}

	doc.S[key] = 1
	rawFlag, _ := json.Marshal(doc)
	hole.ActiveFlag = string(rawFlag)
	if hole.Did == 0 {
		hole.Did = int64(decoShowID)
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}

	return &DecoShowResult{
		State:     state,
		GoldAfter: char.Gold,
		GoldSpent: goldCost,
	}, nil
}

func (s *DecoHoleService) UpdateActiveDecoShow(ctx context.Context, charID int64, expired map[int][]int) (*DecoExpireResult, error) {
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	var removedPositions []int
	changed := false
	for pos, showIDs := range expired {
		if pos < decoHolePositionMin || pos > decoHolePositionMax {
			continue
		}
		hole := state.Positions[pos]
		if hole == nil {
			continue
		}
		doc := parseActiveFlagDoc(hole.ActiveFlag)
		for _, sid := range showIDs {
			k := strconv.Itoa(sid)
			if _, exists := doc.S[k]; exists {
				delete(doc.S, k)
				changed = true
			}
			if int(hole.Did) == sid {
				hole.Did = 0
				removedPositions = append(removedPositions, pos)
				changed = true
			}
		}
		rawFlag, _ := json.Marshal(doc)
		hole.ActiveFlag = string(rawFlag)
	}
	if changed {
		if err := s.saveState(ctx, charID, state); err != nil {
			return nil, err
		}
	}
	return &DecoExpireResult{State: state, RemovedPositions: removedPositions}, nil
}

func (s *DecoHoleService) AddDecoHoleLevelTenTimes(ctx context.Context, charID int64, position int) (*DecoHoleLevelResult, error) {
	if position < decoHolePositionMin || position > decoHolePositionMax {
		return nil, ErrDecoHoleInvalidPosition
	}
	unlock := s.lockChar(charID)
	defer unlock()
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, fmt.Errorf("deco_hole: load character: %w", err)
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	hole, ok := state.Positions[position]
	if !ok || hole == nil {
		return nil, ErrDecoHoleInvalidPosition
	}

	var totalSpent int64
	attempts := 0
	for i := 0; i < 10; i++ {
		tpl := s.gameDataMgr.GetDecoHole(int(hole.Hid))
		if tpl == nil || tpl.NextID <= 0 {
			break
		}
		nextTpl := s.gameDataMgr.GetDecoHole(int(tpl.NextID))
		if nextTpl == nil {
			break
		}
		costSil := int(tpl.CostSil)
		if costSil > 0 {
			if char.DecoSilver < costSil {
				if attempts == 0 {
					return nil, ErrDecoHoleInsufficientSil
				}
				break
			}
			if err := char.DeductCurrency(domainchar.CurrencyDecoSilver, costSil); err != nil {
				break
			}
			totalSpent += int64(costSil)
		}
		attempts++
		passed := true
		if int(tpl.Rate) > 0 {
			s.rngMu.Lock()
			roll := s.rng.Intn(100)
			s.rngMu.Unlock()
			passed = roll < int(tpl.Rate)
		}
		if passed {
			hole.Hid = int64(tpl.NextID)
			hole.Cid = charID
			hole.ShowLvl = int(nextTpl.Level)
		}
	}

	if totalSpent > 0 {
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, fmt.Errorf("deco_hole: persist character after batch: %w", err)
		}
	}
	if attempts > 0 {
		if err := s.saveState(ctx, charID, state); err != nil {
			return nil, fmt.Errorf("deco_hole: persist state after batch: %w", err)
		}
	}
	return &DecoHoleLevelResult{
		State:           state,
		SpentDecoSilver: totalSpent,
		DecoSilverAfter: int64(char.DecoSilver),
	}, nil
}

func (s *DecoHoleService) ChangeShowLvl(ctx context.Context, charID int64, showLvl, position int) (*ChangeShowLvlResult, error) {
	if position < decoHolePositionMin || position > decoHolePositionMax {
		return nil, ErrDecoHoleInvalidPosition
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	hole := state.Positions[position]
	if hole == nil {
		return nil, ErrDecoHoleInvalidPosition
	}
	holeLevel := 0
	if tpl := s.gameDataMgr.GetDecoHole(int(hole.Hid)); tpl != nil {
		holeLevel = int(tpl.Level)
	}
	maxAllowed := 1
	if holeLevel >= 50 {
		maxAllowed = 3
	} else if holeLevel >= 30 {
		maxAllowed = 2
	}
	if showLvl < 1 {
		showLvl = 1
	}
	if showLvl > maxAllowed {
		showLvl = maxAllowed
	}
	hole.ShowLvl = showLvl
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return &ChangeShowLvlResult{
		State:           state,
		ShouldBroadcast: hole.Did > 0 && hole.IsShow > 0,
	}, nil
}

func intFromAny(v interface{}) (int, bool) {
	switch typed := v.(type) {
	case int:
		return typed, true
	case int32:
		return int(typed), true
	case int64:
		return int(typed), true
	case float32:
		return int(typed), true
	case float64:
		return int(typed), true
	case json.Number:
		n, err := typed.Int64()
		if err == nil {
			return int(n), true
		}
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(typed))
		if err == nil {
			return n, true
		}
	}
	return 0, false
}

type activeFlagDoc struct {
	R []int          `json:"r"`
	S map[string]int `json:"s"`
}

func parseActiveFlagDoc(raw string) activeFlagDoc {
	doc := activeFlagDoc{
		R: make([]int, 16),
		S: make(map[string]int),
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "{r:{},s:{}}" {
		return doc
	}
	var parsed struct {
		R interface{}    `json:"r"`
		S map[string]int `json:"s"`
	}
	if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
		if arr, ok := parsed.R.([]interface{}); ok {
			for i := 0; i < 16 && i < len(arr); i++ {
				if v, okInt := intFromAny(arr[i]); okInt {
					doc.R[i] = v
				}
			}
		}
		if parsed.S != nil {
			doc.S = parsed.S
		}
		return doc
	}
	return doc
}

func normalizeActiveFlag(raw string) string {
	doc := parseActiveFlagDoc(raw)
	b, err := json.Marshal(doc)
	if err != nil {
		return defaultActiveFlag
	}
	return string(b)
}
