// NPCs that answer a talk at random: they hand over the item, bless, prank, or start a fight. All members share the count.
package dungeonrun

import (
	"context"
	"math/rand"
)

type TalkKind int

const (
	TalkGift TalkKind = iota
	TalkBless
	TalkPrank
	TalkFight
)

type TalkOutcome struct {
	Kind   TalkKind
	Weight int
	HPPct  int
	Text   string
}

func (s *Service) SetRoll(fn func(n int) int) {
	s.mu.Lock()
	s.roll = fn
	s.mu.Unlock()
}

func (s *Service) rollN(n int) int {
	s.mu.RLock()
	fn := s.roll
	s.mu.RUnlock()
	if fn == nil {
		fn = rand.Intn
	}
	return fn(n)
}

func drawTalk(outcomes []TalkOutcome, roll func(n int) int) TalkOutcome {
	total := 0
	for _, o := range outcomes {
		total += o.Weight
	}
	if total <= 0 {
		return TalkOutcome{Kind: TalkGift}
	}
	left := roll(total)
	for _, o := range outcomes {
		if left < o.Weight {
			return o
		}
		left -= o.Weight
	}
	return outcomes[len(outcomes)-1]
}

func (s *Service) Talk(ctx context.Context, runID int64, rule ActionRule, spawn Spawn) (TalkOutcome, int, error) {
	outcome := drawTalk(rule.Talk, s.rollN)
	switch outcome.Kind {
	case TalkFight:
		return outcome, 0, nil
	case TalkGift:
		total, err := s.Collect(ctx, runID, rule, spawn)
		return outcome, total, err
	}
	return outcome, 0, s.takeSpawn(ctx, runID, spawn, nil)
}

func (o TalkOutcome) ChangeHP(hp, maxHP int) int {
	if hp <= 0 {
		return hp
	}
	changed := hp + maxHP*o.HPPct/FullPercent
	if o.HPPct < 0 {
		return max(changed, 1)
	}
	return max(hp, min(changed, maxHP))
}
