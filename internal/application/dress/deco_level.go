// One Hon Khi upgrade attempt and its price, plus the 16 rune holes a level opens.
//
// TBL_DECO_HOLE.cost_num is the Bi Ngan price (character decoSilver) and cost_sil the Ngan Phieu price (moneyBind): the
// panel prints them as "Bi ngan can" and "Ngan phieu can" and both clients compare decoSilver with costNum. Both are
// spent whether the roll succeeds or not. Rune holes are drawn from activeFlag.r (non-zero = open). The levels come
// from the panel's own text (DECORATE_PANEL 66..73); odd holes take character runes and even holes pet runes.
package dress

import (
	"encoding/json"
	"errors"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

var (
	ErrDecoHoleInsufficientMoneyBind = errors.New("deco: not enough bound silver")
	ErrRuneSlotLocked                = errors.New("deco: rune slot is locked")

	runeSlotPairLevels = [8]int{5, 10, 15, 20, 25, 30, 40, 50}
)

type decoSpend struct {
	silver    int64
	moneyBind int64
}

func (d *decoSpend) add(other decoSpend) {
	d.silver += other.silver
	d.moneyBind += other.moneyBind
}

func (d decoSpend) any() bool {
	return d.silver > 0 || d.moneyBind > 0
}

func RuneSlotUnlockLevel(slotIdx int) int {
	if slotIdx < 0 || slotIdx >= 2*len(runeSlotPairLevels) {
		return 0
	}
	return runeSlotPairLevels[slotIdx/2]
}

func (s *DecoHoleService) runeSlotOpen(hole *HolePosition, slotIdx int) bool {
	need := RuneSlotUnlockLevel(slotIdx)
	return need > 0 && s.holeLevel(hole.Hid) >= need
}

func (s *DecoHoleService) syncRuneSlotFlags(hole *HolePosition) {
	doc := parseActiveFlagDoc(hole.ActiveFlag)
	for i := range doc.R {
		doc.R[i] = 0
		if s.runeSlotOpen(hole, i) || hole.R[i] != 0 {
			doc.R[i] = 1
		}
	}
	if raw, err := json.Marshal(doc); err == nil {
		hole.ActiveFlag = string(raw)
	}
}

func (s *DecoHoleService) nextLevel(hole *HolePosition) (current, next *models.DecoHoleTemplate) {
	current = s.gameDataMgr.GetDecoHole(int(hole.Hid))
	if current == nil || current.NextID <= 0 {
		return nil, nil
	}
	next = s.gameDataMgr.GetDecoHole(int(current.NextID))
	if next == nil {
		return nil, nil
	}
	return current, next
}

func payDecoLevel(char *domainchar.Character, tpl *models.DecoHoleTemplate) (decoSpend, error) {
	price := decoSpend{silver: int64(tpl.CostNum), moneyBind: int64(tpl.CostSil)}
	if int64(char.DecoSilver) < price.silver {
		return decoSpend{}, ErrDecoHoleInsufficientSil
	}
	if char.MoneyBind < price.moneyBind {
		return decoSpend{}, ErrDecoHoleInsufficientMoneyBind
	}
	if price.moneyBind > 0 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, price.moneyBind); err != nil {
			return decoSpend{}, ErrDecoHoleInsufficientMoneyBind
		}
	}
	char.DecoSilver -= int(price.silver)
	return price, nil
}

func (s *DecoHoleService) rollLevel(rate int) bool {
	if rate <= 0 {
		return true
	}
	s.rngMu.Lock()
	defer s.rngMu.Unlock()
	return s.rng.Intn(100) < rate
}

func (s *DecoHoleService) attemptLevel(char *domainchar.Character, hole *HolePosition) (decoSpend, bool, error) {
	current, next := s.nextLevel(hole)
	if current == nil {
		return decoSpend{}, false, nil
	}
	spent, err := payDecoLevel(char, current)
	if err != nil {
		return decoSpend{}, false, err
	}
	if s.rollLevel(int(current.Rate)) {
		hole.Hid = next.ID
		hole.Cid = char.ID
		hole.ShowLvl = showLvlAfterUpgrade(hole.ShowLvl, int(current.Level), int(next.Level))
		s.syncRuneSlotFlags(hole)
	}
	return spent, true, nil
}

func levelResult(state *DecoHoleState, char *domainchar.Character, spent decoSpend) *DecoHoleLevelResult {
	return &DecoHoleLevelResult{
		State:           state,
		SpentDecoSilver: spent.silver,
		DecoSilverAfter: int64(char.DecoSilver),
		SpentMoneyBind:  spent.moneyBind,
		MoneyBindAfter:  char.MoneyBind,
	}
}
