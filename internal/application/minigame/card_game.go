// Unified CardGamePoker (Crystal Cards) application logic: init, deal (1..6), swap, crystal-point award, and VIP play-time cap.
package minigame

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"

	domainchar "mcgame-server/internal/domain/character"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	defaultCardPlayMax   = 5
	baseCardPlayCap      = 10
	pmCardPlayCapPerLv   = 5
	cardFaceCount        = 6
	cardHandSize         = 5
	cardSwapGoldPerStep  = 5
	cardAddTimeBaseGold  = 20
	cardAddTimeStepGold  = 5
	cardAddTimeMaxGold   = 40
)

var (
	ErrCardRoundActive   = errors.New("minigame: card round already active")
	ErrCardRoundInactive = errors.New("minigame: no active card round")
	ErrCardPlayLimit     = errors.New("minigame: card play limit reached")
)

var cardRankBaseAward = [10]int64{
	0,
	144000,
	90000,
	54000,
	30000,
	18000,
	12000,
	7200,
	3600,
	600,
}

func validCardHand(cards []int) ([cardHandSize]int, bool) {
	var hand [cardHandSize]int
	if len(cards) != cardHandSize {
		return hand, false
	}
	for i := 0; i < cardHandSize; i++ {
		if cards[i] < 1 || cards[i] > cardFaceCount {
			return hand, false
		}
		hand[i] = cards[i]
	}
	return hand, true
}

func EvaluateCardHandRank(cards [cardHandSize]int) int {
	var counts [cardFaceCount + 1]int
	uniq := make([]int, 0, cardHandSize)
	for _, c := range cards {
		if c >= 1 && c <= cardFaceCount {
			if counts[c] == 0 {
				uniq = append(uniq, c)
			}
			counts[c]++
		}
	}
	sort.Ints(uniq)
	freqs := make([]int, 0, len(uniq))
	for _, v := range uniq {
		freqs = append(freqs, counts[v])
	}
	sort.Slice(freqs, func(i, j int) bool { return freqs[i] > freqs[j] })

	if len(freqs) == 0 {
		return 9
	}
	if freqs[0] == 5 {
		return 1
	}
	if len(uniq) == 5 && uniq[4]-uniq[0] == 4 {
		return 2
	}
	if freqs[0] == 4 {
		return 3
	}
	if freqs[0] == 3 && len(freqs) > 1 && freqs[1] == 2 {
		return 4
	}
	if (len(uniq) == 4 && uniq[3]-uniq[0] == 3) || (len(uniq) == 5 && (uniq[3]-uniq[0] == 3 || uniq[4]-uniq[1] == 3)) {
		return 5
	}
	if freqs[0] == 3 {
		return 6
	}
	if freqs[0] == 2 && len(freqs) > 1 && freqs[1] == 2 {
		return 7
	}
	if freqs[0] == 2 {
		return 8
	}
	return 9
}

func ComputeCardCrystalAward(rank, charLevel int) int64 {
	if rank < 1 || rank >= len(cardRankBaseAward) {
		rank = 9
	}
	base := float64(cardRankBaseAward[rank])
	mult := 1.0 + float64(charLevel-60)*0.0125
	award := int64(math.Ceil(base * mult / 2.0))
	if award < 1 {
		return 1
	}
	return award
}

func (s *Service) InitCardPlayPanel(ctx context.Context, charID int64) map[string]interface{} {
	unlock := s.lockCard(charID)
	defer unlock()

	st := s.loadDayState(ctx, charID)
	cg := mapFromState(st, "cardGame")
	now := intFromMap(cg, "now", 0)
	maxPlays := intFromMap(cg, "max", defaultCardPlayMax)
	active := boolFromMap(cg, "active", false)
	changeTime := intFromMap(cg, "changeTime", 0)
	hand, okHand := validCardHand(intSliceFromMap(cg, "cards"))

	if !active || !okHand {
		return map[string]interface{}{
			"flag": true,
			"now":  now,
			"max":  maxPlays,
		}
	}

	return map[string]interface{}{
		"flag":       false,
		"now":        now,
		"max":        maxPlays,
		"changeTime": changeTime,
		"s1":         hand[0],
		"s2":         hand[1],
		"s3":         hand[2],
		"s4":         hand[3],
		"s5":         hand[4],
	}
}

func (s *Service) StartGame(ctx context.Context, charID int64) map[string]interface{} {
	unlock := s.lockCard(charID)
	defer unlock()

	st := s.loadDayState(ctx, charID)
	cg := mapFromState(st, "cardGame")
	now := intFromMap(cg, "now", 0)
	maxPlays := intFromMap(cg, "max", defaultCardPlayMax)
	active := boolFromMap(cg, "active", false)
	if active || now >= maxPlays {
		return nil
	}

	now++
	cards := make([]int, cardHandSize)
	for i := 0; i < cardHandSize; i++ {
		cards[i] = s.randInt(cardFaceCount) + 1
	}

	cg["now"] = now
	cg["max"] = maxPlays
	cg["active"] = true
	cg["changeTime"] = 0
	cg["cards"] = cards
	if err := s.saveStateErr(ctx, charID, st); err != nil {
		return nil
	}

	return map[string]interface{}{
		"useTime":    now,
		"changeTime": 0,
		"s1":         cards[0],
		"s2":         cards[1],
		"s3":         cards[2],
		"s4":         cards[3],
		"s5":         cards[4],
	}
}

func (s *Service) ChangeCard(ctx context.Context, charID int64, flags [cardHandSize]bool) (*domainchar.Character, map[string]interface{}, error) {
	unlock := s.lockCard(charID)
	defer unlock()

	anySelected := false
	for _, f := range flags {
		if f {
			anySelected = true
			break
		}
	}
	if !anySelected {
		return nil, nil, pkgerrors.ErrInvalidArgs
	}

	st := s.loadDayState(ctx, charID)
	cg := mapFromState(st, "cardGame")
	active := boolFromMap(cg, "active", false)
	hand, okHand := validCardHand(intSliceFromMap(cg, "cards"))
	if !active || !okHand {
		return nil, nil, ErrCardRoundInactive
	}

	changeTime := intFromMap(cg, "changeTime", 0)
	cost := int64(changeTime) * cardSwapGoldPerStep
	var updatedChar *domainchar.Character
	if cost > 0 {
		if s.charRepo == nil {
			return nil, nil, pkgerrors.ErrSystemError
		}
		c, err := s.charRepo.FindByID(ctx, charID)
		if err != nil || c == nil {
			return nil, nil, pkgerrors.ErrCharacterNotFound
		}
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
			return nil, nil, err
		}
		if err := s.charRepo.Update(ctx, c); err != nil {
			_, _ = c.AddBasicCurrency(domainchar.BasicCurrencyGold, cost)
			return nil, nil, err
		}
		updatedChar = c
	}

	nextChangeTime := changeTime + 1
	resp := map[string]interface{}{
		"changeTime": nextChangeTime,
	}
	newCards := make([]int, cardHandSize)
	for i := 0; i < cardHandSize; i++ {
		newCards[i] = hand[i]
		if flags[i] {
			val := s.randInt(cardFaceCount) + 1
			newCards[i] = val
			resp[fmt.Sprintf("s%d", i+1)] = val
		}
	}

	cg["changeTime"] = nextChangeTime
	cg["cards"] = newCards
	if err := s.saveStateErr(ctx, charID, st); err != nil {
		cg["changeTime"] = changeTime
		oldCards := make([]int, cardHandSize)
		copy(oldCards, hand[:])
		cg["cards"] = oldCards
		if updatedChar != nil {
			_, _ = updatedChar.AddBasicCurrency(domainchar.BasicCurrencyGold, cost)
			_ = s.charRepo.Update(ctx, updatedChar)
		}
		return nil, nil, err
	}

	return updatedChar, resp, nil
}

func (s *Service) GetCardAward(ctx context.Context, charID int64) (*domainchar.Character, int64, bool) {
	unlock := s.lockCard(charID)
	defer unlock()

	if s.charRepo == nil {
		return nil, 0, false
	}
	c, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || c == nil {
		return nil, 0, false
	}

	st := s.loadDayState(ctx, charID)
	cg := mapFromState(st, "cardGame")
	active := boolFromMap(cg, "active", false)
	hand, okHand := validCardHand(intSliceFromMap(cg, "cards"))
	if !active || !okHand {
		return nil, 0, false
	}

	prevChangeTime := intFromMap(cg, "changeTime", 0)
	prevCards := make([]int, cardHandSize)
	copy(prevCards, hand[:])

	rank := EvaluateCardHandRank(hand)
	award := ComputeCardCrystalAward(rank, c.Level)

	cg["active"] = false
	cg["changeTime"] = 0
	delete(cg, "cards")
	if err := s.saveStateErr(ctx, charID, st); err != nil {
		return nil, 0, false
	}

	c.SoulPoints += award
	if err := s.charRepo.Update(ctx, c); err != nil {
		c.SoulPoints -= award
		cg["active"] = true
		cg["changeTime"] = prevChangeTime
		cg["cards"] = prevCards
		_ = s.saveStateErr(ctx, charID, st)
		return nil, 0, false
	}

	return c, award, true
}

func (s *Service) AddCardPlayTime(ctx context.Context, charID int64) (*domainchar.Character, int) {
	unlock := s.lockCard(charID)
	defer unlock()

	if s.charRepo == nil {
		return nil, 0
	}
	c, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || c == nil {
		return nil, 0
	}

	st := s.loadDayState(ctx, charID)
	cg := mapFromState(st, "cardGame")
	maxPlays := intFromMap(cg, "max", defaultCardPlayMax)

	playCap := baseCardPlayCap
	if pmLv := c.CurrentPMLevel(s.nowFn()); pmLv > 0 {
		playCap += pmLv * pmCardPlayCapPerLv
	}
	if maxPlays >= playCap {
		return nil, 0
	}

	cost := int64(cardAddTimeBaseGold + (maxPlays-defaultCardPlayMax)*cardAddTimeStepGold)
	if cost < cardAddTimeBaseGold {
		cost = cardAddTimeBaseGold
	}
	if cost > cardAddTimeMaxGold {
		cost = cardAddTimeMaxGold
	}
	if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
		return nil, 0
	}
	if err := s.charRepo.Update(ctx, c); err != nil {
		_, _ = c.AddBasicCurrency(domainchar.BasicCurrencyGold, cost)
		return nil, 0
	}

	newMax := maxPlays + 1
	cg["max"] = newMax
	if err := s.saveStateErr(ctx, charID, st); err != nil {
		cg["max"] = maxPlays
		_, _ = c.AddBasicCurrency(domainchar.BasicCurrencyGold, cost)
		_ = s.charRepo.Update(ctx, c)
		return nil, 0
	}

	return c, newMax
}
