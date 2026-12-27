// FIX_77 Part A1-A3: loop quest rewards (EXP, silver, spirituality), daily reset gating,
// and 200-round accept fee constants and helpers.
package quest

import (
	"context"
	"math"
	"math/rand"
	"strconv"
	"time"

	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/pkg/gametime"
)

const (
	MsgDailyLoopAlreadyTaken    = "Hôm nay bạn đã nhận nhiệm vụ này, hãy quay lại vào ngày mai."
	Loop200FeePerLevel          = int64(1000)
	Loop200ID                   = 9
	LoopTriAnID                 = 4
	LoopPetTrainID              = 5
	LoopSpiritualityID          = 7
	LoopPetMaxLevelAhead        = 5
	LoopTriAnExpBattlePerRound  = int64(50)
	LoopTriAnExpBattleMaxRounds = 3
)

var DailyLoopIDs = map[int]bool{
	2:  true,
	4:  true,
	5:  true,
	6:  true,
	16: true,
}

func IsDailyLoop(lid int) bool {
	return DailyLoopIDs[lid]
}

type MedalGranter interface {
	AddMedalToBag(ctx context.Context, charID int64, tid, count int) (int, int, error)
	RemoveMedalFromBag(ctx context.Context, charID int64, tid, count int) error
}

type LoopRoundReward struct {
	CharExp      int64
	PetExp       int64
	PetOnly      bool
	Money        int64
	Spirituality int64
	ExpBattle    int64
}

type BuffChecker interface {
	HasActiveBuff(ctx context.Context, characterID int64, buffID int) bool
}

func (s *Service) SetBuffChecker(bc BuffChecker) {
	s.buffChecker = bc
}

func (s *Service) SetMedalGranter(mg MedalGranter) {
	s.medalGranter = mg
}

func (s *Service) SetNowFunc(fn func() time.Time) {
	s.nowFn = fn
}

func (s *Service) SetRNGFunc(fn func(int) int) {
	s.rngFn = fn
}

func (s *Service) now() time.Time {
	if s != nil && s.nowFn != nil {
		return s.nowFn()
	}
	return gametime.Now()
}

func (s *Service) nowMs() int64 {
	return s.now().UnixMilli()
}

func (s *Service) roll(n int) int {
	if n <= 0 {
		return 0
	}
	if s != nil && s.rngFn != nil {
		v := s.rngFn(n)
		if v < 0 {
			return 0
		}
		if v >= n {
			return n - 1
		}
		return v
	}
	return rand.Intn(n)
}

func CalcLoopRoundRewards(loopID, level, round int) LoopRoundReward {
	if round <= 0 {
		return LoopRoundReward{}
	}
	if level < 0 {
		level = 0
	}
	if level > 160 {
		level = 160
	}
	idx := (round - 1) % 10
	switch loopID {
	case 2, 6, 16:
		exp := predef.CalcClassQuestExp(level, idx)
		return LoopRoundReward{CharExp: exp, PetExp: exp}
	case LoopTriAnID:
		exp := predef.CalcClassQuestExp(level, idx)
		money := predef.CalcClassQuestMoney(level, idx)
		var expBattle int64
		if round >= 1 && round <= LoopTriAnExpBattleMaxRounds {
			expBattle = LoopTriAnExpBattlePerRound
		}
		return LoopRoundReward{CharExp: exp, PetExp: exp, Money: money, ExpBattle: expBattle}
	case LoopPetTrainID:
		exp := predef.CalcClassQuestExp(level, idx)
		return LoopRoundReward{PetExp: exp, PetOnly: true}
	case LoopSpiritualityID:
		spirit := int64(math.Round(float64(level*100) * predef.ClassQuestMoneyExpNum[idx]))
		return LoopRoundReward{Spirituality: spirit}
	case Loop200ID:
		base := predef.CalcClassQuestExp(level, round%10)
		mult := 1.0 + 0.05*float64(round/10)
		exp := int64(math.Round(float64(base) * mult))
		return LoopRoundReward{CharExp: exp, PetExp: exp}
	default:
		return LoopRoundReward{}
	}
}

func (s *Service) applyLoopRoundRewards(
	ctx context.Context,
	charID int64,
	loopID int,
	charLevel int,
	round int,
	rewards map[string]interface{},
) (*character.Character, *domainpet.Pet, error) {
	lr := CalcLoopRoundRewards(loopID, charLevel, round)
	var char *character.Character
	if s.charRepo != nil {
		updatedChar, err := s.charRepo.FindByID(ctx, charID)
		if err != nil {
			return nil, nil, err
		}
		if updatedChar != nil {
			char = updatedChar
			currencyChanges, _ := rewards["currencyChanges"].(map[string]int64)
			if currencyChanges == nil {
				currencyChanges = make(map[string]int64)
			}
			if lr.CharExp > 0 {
				if char.GainExperience(lr.CharExp) {
					rewards["levelUp"] = true
				}
				rewards["exp"] = lr.CharExp
				rewards["newLevel"] = char.Level
			}
			if lr.Money > 0 {
				_, _ = char.AddBasicCurrency(character.BasicCurrencyMoney, lr.Money)
				currencyChanges["money"] += lr.Money
				rewards["money"] = lr.Money
			}
			if lr.Spirituality > 0 {
				if loopID == LoopSpiritualityID && s.buffChecker != nil && s.buffChecker.HasActiveBuff(ctx, charID, domainbuff.DoubleSpiritualityBuffID) {
					lr.Spirituality *= 2
				}
				if err := char.AddCurrency(character.CurrencySpirituality, int(lr.Spirituality)); err != nil {
					return char, nil, err
				}
				totalSp, _ := strconv.ParseInt(char.Spirituality, 10, 64)
				rewards["spiritualityDelta"] = lr.Spirituality
				rewards["spiritualityTotal"] = totalSp
			}
			if lr.ExpBattle > 0 {
				if err := char.AddCurrency(character.CurrencyExpBattle, int(lr.ExpBattle)); err != nil {
					return char, nil, err
				}
				currencyChanges["expBattle"] += lr.ExpBattle
			}
			if err := s.charRepo.Update(ctx, char); err != nil {
				return char, nil, err
			}
			rewards["currencyChanges"] = currencyChanges
			rewards["char"] = char
		}
	}

	var activePetSnap *domainpet.Pet
	if lr.PetExp > 0 && s.petService != nil {
		activePet, petErr := s.petService.GetActivePet(ctx, charID)
		if petErr == nil && activePet != nil {
			if lr.PetOnly && char != nil && activePet.Level >= char.Level+LoopPetMaxLevelAhead {
				notices, _ := rewards["notices"].([]string)
				rewards["notices"] = append(notices, "Thú cưng cao hơn nhân vật từ 5 cấp trở lên, không nhận được kinh nghiệm.")
			} else {
				cp := *activePet
				activePetSnap = &cp
				if updatedPet, petLeveledUp, gErr := s.petService.GainExperience(ctx, charID, activePet.ID, lr.PetExp); gErr == nil && updatedPet != nil {
					rewards["activePet"] = updatedPet.ToDTO()
					rewards["activePetLevelUp"] = petLeveledUp
				}
			}
		} else if lr.PetOnly {
			notices, _ := rewards["notices"].([]string)
			rewards["notices"] = append(notices, "Không có thú cưng tham chiến, không nhận được kinh nghiệm thú cưng.")
		}
	}
	return char, activePetSnap, nil
}
