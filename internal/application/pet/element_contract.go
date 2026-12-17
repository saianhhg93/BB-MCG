// Pet element switching (elementPet) and gold contract training (ensureBuyContractPet).
package pet

import (
	"context"
	"math"

	domainchar "mcgame-server/internal/domain/character"
	domainelement "mcgame-server/internal/domain/element"
	domainfeature "mcgame-server/internal/domain/statfeature"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	contractStoneTID     = 4979
	contractStoneGold    = int64(10)
	contractMaxLevel     = 50
	contractExpPerAction = 100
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
	Type      int
	NewLvl    int
	NewExp    int
	GoldSpent int64
	Char      *domainchar.Character
}

func (s *Service) ElementPet(ctx context.Context, charID, petID int64, targetElement int) (*ElementPetResult, error) {
	if targetElement < 0 || targetElement > 6 || s.charRepo == nil || s.petRepo == nil {
		return nil, pkgerrors.ErrInvalidInput
	}
	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, pkgerrors.ErrNotFound
	}

	cost := int64(math.Round(float64(p.Level*p.Level) * 1.0))
	if cost < 100 {
		cost = 100
	}
	if err := deductSilverAuto(char, cost); err != nil {
		return nil, err
	}

	elem := domainelement.NormalizeClientElementID(targetElement)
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

func (s *Service) EnsureBuyContractPet(ctx context.Context, charID int64, selectType int) (*ContractPetResult, error) {
	trackKey, ok := contractTrackKeys[selectType]
	if !ok || s.statFeatureRepo == nil || s.charRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrInvalidInput
	}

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
		return nil, pkgerrors.ErrInvalidInput
	}

	tpl := s.gameDataManager.GetPetContract(curLvl + 1)
	if tpl == nil {
		return nil, pkgerrors.ErrNotFound
	}
	reqNum := int(tpl.ReqNum)
	if reqNum <= 0 {
		reqNum = 1
	}
	reqExp := int(tpl.ReqExp)
	if reqExp <= 0 {
		reqExp = 100
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, pkgerrors.ErrNotFound
	}
	goldCost := int64(reqNum) * contractStoneGold
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, goldCost); err != nil {
		return nil, pkgerrors.ErrInsufficientFunds
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}

	curExp += contractExpPerAction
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
		GoldSpent: goldCost,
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
