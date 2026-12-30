// One event action as a single order: gold to pay, progress to save, items and currency to give. Nothing is written
// before commit, and commit either does all of it or puts everything back, so a player never pays or uses up a claim
// for something that did not arrive.
//
// After commit the maps taken from state earlier are stale when it failed. Build the answer for the client from
// o.state and o.char, which then hold the values from before the action.
package phase6events

import (
	"context"
	"errors"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap"
)

var errNoCharacter = errors.New("character could not be loaded")

type order struct {
	svc    *Service
	ctx    context.Context
	charID int64
	state  map[string]interface{}
	before map[string]interface{}
	char   *domainchar.Character
	saved  *domainchar.Character
	gifts  []rewards.Gift
	err    error
}

func (s *Service) open(ctx context.Context, charID int64) *order {
	before := s.loadState(ctx, charID)
	return &order{svc: s, ctx: ctx, charID: charID, before: before, state: rewards.CloneState(before)}
}

func (o *order) who() *domainchar.Character {
	if o.saved == nil {
		o.saved = o.svc.loadChar(o.ctx, o.charID)
		o.char = o.saved.Clone()
	}
	return o.char
}

func (o *order) pay(gold int64) bool {
	c := o.who()
	if c == nil {
		return false
	}
	if gold <= 0 {
		return true
	}
	if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, gold); err != nil {
		return false
	}
	o.svc.recordSpend(o.state, gold)
	return true
}

func (o *order) give(templateID, qty int) {
	o.gifts = append(o.gifts, rewards.Gift{TemplateID: templateID, Qty: qty})
}

func (o *order) credit(kind int, amount int64) {
	if amount <= 0 {
		return
	}
	c := o.who()
	if c == nil {
		o.err = errNoCharacter
		return
	}
	_, _ = c.AddBasicCurrency(kind, amount)
}

func (o *order) earn(moneyBind, exp int64, curType, curAmt int) {
	c := o.who()
	if c == nil {
		o.err = errNoCharacter
		return
	}
	o.credit(domainchar.BasicCurrencyMoneyBind, moneyBind)
	if exp > 0 {
		c.GainExperience(exp)
	}
	if curType > 0 && curAmt > 0 {
		o.err = errors.Join(o.err, c.AddCurrency(curType, curAmt))
	}
}

func (o *order) commit() bool {
	err := o.err
	if err == nil {
		err = rewards.Claim(
			func() error { return o.svc.putState(o.ctx, o.charID, o.state) },
			o.settle,
			func() error { return o.svc.putState(o.ctx, o.charID, o.before) })
	}
	if err == nil {
		return true
	}
	o.svc.logger.Error("event action undone", zap.Int64("char_id", o.charID), zap.Any("gifts", o.gifts), zap.Error(err))
	o.state, o.char = rewards.CloneState(o.before), o.saved
	if o.svc.onFailure != nil {
		o.svc.onFailure(o.charID)
	}
	return false
}

func (o *order) settle() error {
	give := func() error { return rewards.Give(o.ctx, o.svc.items, o.charID, o.gifts...) }
	if o.saved == nil {
		return give()
	}
	return rewards.Settle(o.ctx, o.svc.charRepo, o.saved, func(c *domainchar.Character) error {
		*c = *o.char
		return nil
	}, give)
}

func (s *Service) putState(ctx context.Context, charID int64, state map[string]interface{}) error {
	if err := rewards.Savable(state); err != nil {
		return err
	}
	if s.featureRepo == nil {
		s.memMu.Lock()
		s.memStates[charID] = state
		s.memMu.Unlock()
		return nil
	}
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureEventsPhase6C,
		State:       state,
	})
}
