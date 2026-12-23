// Pet element switching (elementPet) and contract training (contractPet, contractPetTen, ensureBuyContractPet).
// Switching costs 10% of the level's basic money; one training gives 20 exp with a chance of double or triple exp.
package pet

import (
	"context"
	"math"
	"sort"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainelement "mcgame-server/internal/domain/element"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/predef"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	contractStoneTID      = 4979
	contractStoneGold     = int64(10)
	contractMaxLevel      = 50
	contractExpPerAction  = 20
	contractDoublePercent = 15
	contractTriplePercent = 5
	petElementCostRate    = 0.1
)

var contractTrackKeys = map[int]string{
	1: "hp",
	2: "speed",
	3: "physics",
	4: "magic",
}

type ElementPetResult struct {
	PetID   int64
	Element int
	Char    *domainchar.Character
}

type ContractPetResult struct {
	Type            int
	NewLvl          int
	NewExp          int
	GoldSpent       int64
	NeedConfirmGold int64
	Consumed        []appitem.MaterialDelta
	Char            *domainchar.Character
}

func (s *Service) ElementPet(ctx context.Context, charID, petID int64, targetElement int) (*ElementPetResult, error) {
	if targetElement < 0 || targetElement > 6 || s.charRepo == nil || s.petRepo == nil {
		return nil, pkgerrors.ErrInvalidInput
	}
	defer s.lockPetUpgrade(charID)()

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	elem := domainelement.NormalizeClientElementID(targetElement)
	if elem == domainelement.NormalizeClientElementID(p.Element) {
		return nil, newPetOperationError("Pet đã mang nguyên tố này!", pkgerrors.ErrInvalidInput)
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, pkgerrors.ErrNotFound
	}

	if err := deductSilverAuto(char, petElementCost(p.Level)); err != nil {
		return nil, newPetOperationError("Không đủ bạc để đổi nguyên tố!", err)
	}

	p.Element = elem
	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}
	p.Property["element"] = elem
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}
	return &ElementPetResult{
		PetID:   p.ID,
		Element: domainelement.NormalizeClientElementID(p.Element),
		Char:    char,
	}, nil
}

func petElementCost(level int) int64 {
	level = min(max(level, 0), len(predef.BasicGetMoney)-1)
	return int64(math.Round(float64(predef.BasicGetMoney[level]) * petElementCostRate))
}

func (s *Service) rollContractExp() int {
	switch roll := s.rollPetValue(100); {
	case roll < contractTriplePercent:
		return contractExpPerAction * 3
	case roll < contractTriplePercent+contractDoublePercent:
		return contractExpPerAction * 2
	default:
		return contractExpPerAction
	}
}

func (s *Service) EnsureBuyContractPet(ctx context.Context, charID int64, selectType int) (*ContractPetResult, error) {
	return s.TrainContractPet(ctx, charID, selectType, true, 1)
}

func (s *Service) TrainContractPet(ctx context.Context, charID int64, selectType int, autoBuy bool, times int) (*ContractPetResult, error) {
	trackKey, ok := contractTrackKeys[selectType]
	if !ok || s.statFeatureRepo == nil || s.charRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrInvalidInput
	}
	if times <= 0 {
		times = 1
	}
	defer s.lockPetUpgrade(charID)()

	stateMap := map[string]interface{}{
		"hp": 0, "hpExp": 0,
		"speed": 0, "speedExp": 0,
		"physics": 0, "physicsExp": 0,
		"magic": 0, "magicExp": 0,
	}
	states, err := s.statFeatureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, err
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == domainfeature.FeatureContractPet {
			for k, v := range st.State {
				stateMap[k] = v
			}
			break
		}
	}

	curLvl := contractInt(stateMap[trackKey])
	curExp := contractInt(stateMap[trackKey+"Exp"])
	if curLvl >= contractMaxLevel {
		return nil, newPetOperationError("Khế ước đã đạt cấp cao nhất!", pkgerrors.ErrInvalidInput)
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, pkgerrors.ErrNotFound
	}

	var stoneItems []*domainitem.Item
	availStones := 0
	if s.itemService != nil {
		if all, itErr := s.itemService.GetAllItems(ctx, charID); itErr == nil {
			for _, it := range all {
				if it != nil && it.SlotType == domainitem.SlotTypeBag && it.TemplateID == contractStoneTID && it.StackCount > 0 {
					stoneItems = append(stoneItems, it)
					availStones += it.StackCount
				}
			}
			sort.SliceStable(stoneItems, func(i, j int) bool { return stoneItems[i].SlotIndex < stoneItems[j].SlotIndex })
		}
	}

	var consumed []appitem.MaterialDelta
	var goldSpent int64
	progressed := 0

	for i := 0; i < times && curLvl < contractMaxLevel; i++ {
		tpl := s.gameDataManager.GetPetContract(curLvl + 1)
		if tpl == nil {
			if progressed == 0 {
				return nil, pkgerrors.ErrNotFound
			}
			break
		}
		reqNum := int(tpl.ReqNum)
		if reqNum <= 0 {
			reqNum = 1
		}
		reqExp := int(tpl.ReqExp)
		if reqExp <= 0 {
			reqExp = 100
		}

		missing := reqNum - availStones
		if missing < 0 {
			missing = 0
		}
		if missing > 0 && !autoBuy {
			if progressed == 0 {
				return &ContractPetResult{
					Type:            selectType,
					NewLvl:          curLvl,
					NewExp:          curExp,
					NeedConfirmGold: int64(missing) * contractStoneGold,
					Char:            char,
				}, nil
			}
			break
		}

		needGold := int64(missing) * contractStoneGold
		if needGold > 0 {
			if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, needGold); err != nil {
				if progressed == 0 {
					return nil, newPetOperationError("Không đủ Vàng để mua Đá Khế Ước!", pkgerrors.ErrInsufficientFunds)
				}
				break
			}
			goldSpent += needGold
		}

		useStones := reqNum - missing
		for _, it := range stoneItems {
			if useStones <= 0 {
				break
			}
			if it.StackCount <= 0 {
				continue
			}
			take := useStones
			if it.StackCount < take {
				take = it.StackCount
			}
			updated, deleted, consErr := s.itemService.ConsumeItemStackByID(ctx, charID, it.ID, take)
			if consErr != nil {
				if progressed == 0 {
					return nil, consErr
				}
				useStones = -1
				break
			}
			rem := 0
			if !deleted && updated != nil {
				rem = updated.StackCount
			}
			it.StackCount = rem
			consumed = append(consumed, appitem.MaterialDelta{Item: it, Deleted: deleted, Remaining: rem})
			availStones -= take
			useStones -= take
		}
		if useStones < 0 {
			break
		}

		curExp += s.rollContractExp()
		for curLvl < contractMaxLevel {
			nextTpl := s.gameDataManager.GetPetContract(curLvl + 1)
			needExp := reqExp
			if nextTpl != nil && nextTpl.ReqExp > 0 {
				needExp = int(nextTpl.ReqExp)
			}
			if curExp < needExp {
				break
			}
			curExp -= needExp
			curLvl++
		}
		progressed++
	}

	if goldSpent > 0 {
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, err
		}
	}

	stateMap[trackKey] = curLvl
	stateMap[trackKey+"Exp"] = curExp
	if err := s.statFeatureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureContractPet,
		State:       stateMap,
	}); err != nil {
		return nil, err
	}

	return &ContractPetResult{
		Type:      selectType,
		NewLvl:    curLvl,
		NewExp:    curExp,
		GoldSpent: goldSpent,
		Consumed:  consumed,
		Char:      char,
	}, nil
}

func contractInt(v interface{}) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	}
	return 0
}

func deductSilverAuto(char *domainchar.Character, cost int64) error {
	if cost <= 0 {
		return nil
	}
	total := char.MoneyBind + char.Money
	if total < cost {
		return pkgerrors.ErrInsufficientFunds
	}
	if char.MoneyBind >= cost {
		char.MoneyBind -= cost
		return nil
	}
	rem := cost - char.MoneyBind
	char.MoneyBind = 0
	char.Money -= rem
	return nil
}
