// Evolution Book (PetHandbook / Activity 29) NLTN and Gold activation logic.
package pet

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
)

const (
	defaultHandbookRequiredNLTN = 1500
	handbookGoldToNLTNRate      = 5
)

var (
	ErrHandbookNotFound         = errors.New("handbook entry not found")
	ErrHandbookAlreadyActivated = errors.New("handbook entry already activated")
	ErrHandbookInsufficientNLTN = errors.New("insufficient NLTN")
	ErrHandbookVIPRequired      = errors.New("VIP required for gold activation")
	ErrHandbookInsufficientGold = errors.New("insufficient gold")
	ErrHandbookUnavailable      = errors.New("handbook service unavailable")
)

type HandbookActivateResult struct {
	PID            int
	ActivedNum     int
	Actived        bool
	NewlyActivated bool
	Spent          int
	Balance        int64
	MoneyType      string
	FullState      map[string]interface{}
}

func (s *Service) lockHandbookChar(charID int64) func() {
	v, _ := s.handbookLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) loadActivePetState(ctx context.Context, charID int64) map[string]interface{} {
	out := map[string]interface{}{}
	if s.statFeatureRepo == nil || charID <= 0 {
		return out
	}
	states, err := s.statFeatureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return out
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == domainfeature.FeatureActivePet && st.State != nil {
			for k, v := range st.State {
				out[k] = v
			}
			break
		}
	}
	return out
}

func readHandbookEntry(state map[string]interface{}, handbookID int) (int, bool) {
	raw, ok := state[strconv.Itoa(handbookID)]
	if !ok || raw == nil {
		return 0, false
	}
	m, ok := raw.(map[string]interface{})
	if !ok {
		return 0, false
	}
	num := 0
	switch v := m["activedNum"].(type) {
	case int:
		num = v
	case int64:
		num = int(v)
	case float64:
		num = int(v)
	}
	actived, _ := m["actived"].(bool)
	return num, actived
}

func (s *Service) handbookRequiredNLTN(handbookID int) (int, error) {
	if s.gameDataManager == nil {
		return 0, ErrHandbookUnavailable
	}
	tpl := s.gameDataManager.GetCreatureHandbook(handbookID)
	if tpl == nil {
		return 0, ErrHandbookNotFound
	}
	req := int(tpl.ActiveNum1)
	if req <= 0 {
		req = defaultHandbookRequiredNLTN
	}
	return req, nil
}

func (s *Service) ActivateHandbookPet(ctx context.Context, charID int64, handbookID, num int) (*HandbookActivateResult, error) {
	if charID <= 0 || handbookID <= 0 || num <= 0 {
		return nil, ErrHandbookNotFound
	}
	if s.charRepo == nil || s.statFeatureRepo == nil {
		return nil, ErrHandbookUnavailable
	}
	required, err := s.handbookRequiredNLTN(handbookID)
	if err != nil {
		return nil, err
	}

	unlock := s.lockHandbookChar(charID)
	defer unlock()

	state := s.loadActivePetState(ctx, charID)
	curNum, actived := readHandbookEntry(state, handbookID)
	if actived || curNum >= required {
		return nil, ErrHandbookAlreadyActivated
	}

	spend := num
	if curNum+spend > required {
		spend = required - curNum
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, ErrHandbookUnavailable
	}
	if err := char.DeductCurrency(domainchar.CurrencyNpPoint, spend); err != nil {
		return nil, ErrHandbookInsufficientNLTN
	}

	newNum := curNum + spend
	newActived := newNum >= required
	state[strconv.Itoa(handbookID)] = map[string]interface{}{
		"activedNum": newNum,
		"actived":    newActived,
	}

	if err := s.statFeatureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureActivePet,
		State:       state,
	}); err != nil {
		return nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}

	balance, _ := char.GetGameCurrencyTotal(domainchar.CurrencyNpPoint)
	return &HandbookActivateResult{
		PID:            handbookID,
		ActivedNum:     newNum,
		Actived:        newActived,
		NewlyActivated: newActived,
		Spent:          spend,
		Balance:        int64(balance),
		MoneyType:      "npPnt",
		FullState:      state,
	}, nil
}

func (s *Service) ActivateHandbookPetByGold(ctx context.Context, charID int64, handbookID int, moneyType string) (*HandbookActivateResult, error) {
	if charID <= 0 || handbookID <= 0 {
		return nil, ErrHandbookNotFound
	}
	if s.charRepo == nil || s.statFeatureRepo == nil {
		return nil, ErrHandbookUnavailable
	}
	required, err := s.handbookRequiredNLTN(handbookID)
	if err != nil {
		return nil, err
	}

	unlock := s.lockHandbookChar(charID)
	defer unlock()

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, ErrHandbookUnavailable
	}
	if char.CurrentPMLevel(time.Now()) <= 0 {
		return nil, ErrHandbookVIPRequired
	}

	state := s.loadActivePetState(ctx, charID)
	curNum, actived := readHandbookEntry(state, handbookID)
	if actived || curNum >= required {
		return nil, ErrHandbookAlreadyActivated
	}

	remaining := required - curNum
	goldCost := int64((remaining + handbookGoldToNLTNRate - 1) / handbookGoldToNLTNRate)
	currencyID := domainchar.BasicCurrencyGold
	outKey := "gold"
	if moneyType == "goldBind" {
		currencyID = domainchar.BasicCurrencyGoldBind
		outKey = "goldBind"
	}

	balance, err := char.DeductBasicCurrency(currencyID, goldCost)
	if err != nil {
		return nil, ErrHandbookInsufficientGold
	}

	state[strconv.Itoa(handbookID)] = map[string]interface{}{
		"activedNum": required,
		"actived":    true,
	}

	if err := s.statFeatureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureActivePet,
		State:       state,
	}); err != nil {
		return nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}

	return &HandbookActivateResult{
		PID:            handbookID,
		ActivedNum:     required,
		Actived:        true,
		NewlyActivated: true,
		Spent:          int(goldCost),
		Balance:        balance,
		MoneyType:      outKey,
		FullState:      state,
	}, nil
}
