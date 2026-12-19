// Pet Evolution (toPetEnvolution) and Feather (toPetFeather / toPetFeatherNextStep) matching Flash PetEvolutionPanel.
package pet

import (
	"context"
	"math"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	petFeatherCostParam = 5
	petFeatherMaxRound  = 2
	petFeatherMaxStage  = 9
)

var petFeatherCostTable = [3][9]int{
	{10, 10, 10, 20, 20, 20, 30, 30, 30},
	{15, 15, 15, 30, 30, 30, 45, 45, 45},
	{20, 20, 20, 40, 40, 40, 60, 60, 60},
}

type featherStepProfile [5][3][10]int

var (
	featherProfile1407 = featherStepProfile{
		{{0, 0, 0, 0, 60, 135, 135, 254, 404, 404}, {404, 404, 404, 404, 508, 658, 658, 882, 1151, 1151}, {1151, 1151, 1151, 1151, 1300, 1614, 1614, 1614, 1614, 1614}},
		{{0, 0, 0, 60, 60, 60, 149, 149, 149, 287}, {287, 287, 287, 376, 376, 376, 513, 513, 513, 752}, {752, 752, 752, 872, 872, 872, 1088, 1328, 1582, 1883}},
		{{0, 22, 22, 73, 73, 73, 137, 137, 137, 272}, {272, 309, 309, 403, 403, 403, 553, 553, 553, 792}, {792, 844, 844, 982, 982, 982, 1169, 1364, 1603, 1883}},
		{{0, 0, 66, 66, 66, 66, 156, 156, 156, 261}, {261, 261, 371, 371, 371, 371, 491, 491, 491, 640}, {640, 640, 796, 796, 796, 796, 960, 1140, 1349, 1614}},
		{{0, 0, 0, 0, 95, 220, 220, 388, 571, 571}, {571, 571, 571, 571, 725, 907, 907, 1163, 1448, 1448}, {1448, 1448, 1448, 1448, 1660, 1973, 1973, 1973, 1973, 1973}},
	}
	featherProfile1409 = featherStepProfile{
		{{0, 0, 0, 0, 65, 155, 155, 275, 424, 424}, {424, 424, 424, 424, 514, 633, 633, 761, 895, 895}, {895, 895, 895, 895, 1010, 1161, 1161, 1161, 1435, 1435}},
		{{0, 0, 0, 0, 90, 199, 199, 368, 550, 550}, {550, 550, 550, 550, 719, 932, 932, 1163, 1417, 1417}, {1417, 1417, 1417, 1417, 1507, 1671, 1671, 1883, 1883, 1883}},
		{{0, 0, 66, 66, 66, 66, 137, 137, 137, 226}, {226, 226, 337, 337, 337, 337, 457, 578, 578, 787}, {787, 787, 942, 942, 1099, 1099, 1263, 1465, 1671, 1883}},
		{{0, 22, 22, 73, 73, 73, 142, 142, 142, 249}, {249, 286, 286, 381, 381, 381, 517, 517, 683, 862}, {862, 914, 914, 1022, 1022, 1172, 1337, 1591, 1860, 2152}},
		{{0, 0, 0, 60, 60, 60, 164, 164, 164, 344}, {344, 344, 344, 433, 433, 433, 583, 583, 583, 822}, {822, 822, 822, 972, 972, 972, 1211, 1211, 1211, 1614}},
	}
	featherProfile1411 = featherStepProfile{
		{{0, 22, 22, 73, 73, 73, 178, 178, 178, 387}, {387, 424, 424, 530, 530, 650, 829, 829, 1039, 1337}, {1337, 1389, 1389, 1558, 1558, 1558, 1812, 1812, 1812, 2152}},
		{{0, 0, 0, 60, 60, 60, 124, 124, 124, 205}, {205, 205, 205, 283, 372, 372, 479, 479, 479, 629}, {629, 629, 706, 796, 915, 1042, 1252, 1476, 1794, 1794}},
		{{0, 0, 66, 66, 66, 66, 141, 141, 141, 228}, {228, 228, 338, 338, 338, 338, 458, 458, 458, 637}, {637, 637, 715, 715, 715, 797, 902, 1051, 1256, 1794}},
		{{0, 0, 0, 0, 80, 179, 179, 321, 486, 486}, {486, 486, 486, 486, 570, 678, 678, 917, 1247, 1247}, {1247, 1247, 1247, 1247, 1347, 1347, 1347, 1347, 1614, 1614}},
		{{0, 0, 0, 0, 75, 175, 175, 321, 489, 489}, {489, 489, 489, 489, 573, 677, 677, 918, 918, 918}, {918, 918, 918, 918, 1060, 1316, 1316, 1614, 1614, 1614}},
	}
	featherProfile1413 = featherStepProfile{
		{{0, 0, 0, 0, 74, 164, 164, 299, 448, 448}, {448, 448, 448, 448, 568, 732, 732, 971, 1240, 1240}, {1240, 1240, 1240, 1240, 1240, 1525, 1525, 1525, 1525, 1525}},
		{{0, 0, 36, 80, 80, 80, 172, 172, 172, 295}, {295, 295, 359, 432, 432, 432, 576, 576, 576, 785}, {785, 785, 877, 973, 973, 973, 1197, 1436, 1733, 2063}},
		{{0, 0, 0, 0, 81, 190, 190, 344, 526, 526}, {526, 526, 526, 526, 665, 833, 833, 1074, 1358, 1358}, {1358, 1358, 1358, 1358, 1614, 1614, 1614, 1614, 1614, 1614}},
		{{0, 22, 22, 52, 52, 52, 128, 128, 128, 265}, {265, 302, 302, 361, 361, 361, 498, 498, 498, 677}, {677, 729, 729, 808, 808, 898, 1033, 1242, 1466, 1830}},
		{{0, 0, 30, 68, 68, 68, 145, 145, 145, 262}, {262, 262, 308, 361, 361, 361, 486, 486, 486, 725}, {725, 725, 788, 871, 962, 1068, 1233, 1456, 1695, 1937}},
	}
	featherProfile1414 = featherStepProfile{
		{{0, 0, 66, 66, 66, 66, 156, 156, 156, 293}, {293, 293, 404, 404, 404, 404, 538, 680, 680, 890}, {890, 890, 1045, 1045, 1202, 1202, 1366, 1636, 1934, 2242}},
		{{0, 0, 0, 60, 60, 60, 149, 149, 149, 269}, {269, 269, 269, 364, 364, 364, 498, 498, 498, 737}, {737, 737, 737, 936, 936, 936, 1175, 1175, 1175, 1525}},
		{{0, 22, 22, 73, 73, 73, 137, 137, 137, 257}, {257, 294, 294, 383, 383, 383, 520, 520, 670, 849}, {849, 901, 901, 961, 961, 1110, 1304, 1304, 1304, 1525}},
		{{0, 0, 0, 0, 65, 155, 155, 275, 424, 424}, {424, 424, 424, 424, 514, 633, 633, 761, 895, 895}, {895, 895, 895, 895, 985, 1136, 1136, 1315, 1525, 1525}},
		{{0, 0, 0, 0, 90, 199, 199, 368, 565, 565}, {565, 565, 565, 565, 734, 946, 946, 1165, 1434, 1434}, {1434, 1434, 1434, 1434, 1549, 1714, 1714, 1908, 2152, 2152}},
	}
	featherProfile1417 = featherStepProfile{
		{{0, 0, 0, 0, 78, 176, 176, 324, 503, 503}, {503, 503, 503, 503, 642, 821, 821, 1060, 1329, 1329}, {1329, 1329, 1329, 1329, 1509, 1733, 1733, 1973, 1973, 1973}},
		{{0, 0, 66, 66, 66, 66, 131, 131, 131, 238}, {238, 238, 349, 349, 349, 349, 483, 483, 483, 692}, {692, 692, 847, 847, 847, 847, 1057, 1282, 1669, 2063}},
		{{0, 22, 22, 73, 73, 73, 163, 163, 163, 282}, {282, 319, 319, 384, 384, 384, 491, 491, 491, 670}, {670, 722, 722, 831, 831, 831, 966, 1115, 1280, 1471}},
		{{0, 0, 0, 0, 77, 178, 178, 319, 471, 471}, {471, 471, 471, 471, 591, 744, 744, 984, 1269, 1269}, {1269, 1269, 1269, 1269, 1451, 1692, 1692, 1692, 1973, 1973}},
		{{0, 0, 0, 60, 60, 60, 149, 149, 149, 299}, {299, 299, 299, 419, 419, 419, 583, 583, 583, 822}, {822, 822, 822, 972, 972, 972, 1196, 1196, 1196, 1489}},
	}
)

var featherProfileByEvoID = map[int]*featherStepProfile{
	1407: &featherProfile1407, 1408: &featherProfile1407,
	1409: &featherProfile1409, 1410: &featherProfile1409,
	1411: &featherProfile1411, 1412: &featherProfile1411,
	1413: &featherProfile1413, 1416: &featherProfile1413, 1422: &featherProfile1413,
	1414: &featherProfile1414, 1415: &featherProfile1414, 1426: &featherProfile1414,
	1417: &featherProfile1417, 1419: &featherProfile1417, 2250: &featherProfile1417,
	1418: &featherProfile1411, 1420: &featherProfile1407, 1421: &featherProfile1407,
	1423: &featherProfile1409, 1424: &featherProfile1407, 1425: &featherProfile1407,
	1427: &featherProfile1409, 1428: &featherProfile1411, 1675: &featherProfile1409,
	1677: &featherProfile1409, 2072: &featherProfile1407, 2146: &featherProfile1411,
	2222: &featherProfile1409, 2247: &featherProfile1409, 2274: &featherProfile1411,
	2278: &featherProfile1409, 2280: &featherProfile1411, 2282: &featherProfile1411,
	2291: &featherProfile1417, 2293: &featherProfile1417,
}

type PetEvolutionResult struct {
	Pet  *domainpet.Pet
	PID  int64
	TID  int
	Envo map[string]interface{}
}

type PetFeatherResult struct {
	Pet      *domainpet.Pet
	Num      int
	PID      int64
	Success  bool
	Round    int
	Stage    int
	Protect  bool
	NewNpPnt int64
	SpentNP  bool
}

func (s *Service) EvolvePetWithHandbook(ctx context.Context, charID, petID int64) (*PetEvolutionResult, error) {
	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}

	evoTID := s.findHandbookEvolutionTarget(p.TemplateID)
	if evoTID > 0 && s.gameDataManager != nil {
		evoCreature := s.gameDataManager.GetCreature(evoTID)
		if evoCreature != nil {
			if p.Property == nil {
				p.Property = make(map[string]interface{})
			}
			if curEnvo := readEnvoMap(p.Property["envoInfo"]); contractInt(curEnvo["envo"]) > 0 {
				return nil, pkgerrors.ErrInvalidInput
			}
			p.TemplateID = evoTID
			p.EvolutionLv = 1
			p.SetCreatureData(evoCreature)
			if p.AptStrength > 0 {
				p.AptStrength = int(math.Round(float64(p.AptStrength) * 1.2))
			} else {
				p.AptStrength = int(math.Round(evoCreature.AptStrength * 1.2))
			}
			if p.AptAgility > 0 {
				p.AptAgility = int(math.Round(float64(p.AptAgility) * 1.2))
			} else {
				p.AptAgility = int(math.Round(evoCreature.AptAgility * 1.2))
			}
			if p.AptStamina > 0 {
				p.AptStamina = int(math.Round(float64(p.AptStamina) * 1.2))
			} else {
				p.AptStamina = int(math.Round(evoCreature.AptStamina * 1.2))
			}
			if p.AptIntelligence > 0 {
				p.AptIntelligence = int(math.Round(float64(p.AptIntelligence) * 1.2))
			} else {
				p.AptIntelligence = int(math.Round(evoCreature.AptIntelligence * 1.2))
			}
			if p.AptEnergy > 0 {
				p.AptEnergy = int(math.Round(float64(p.AptEnergy) * 1.2))
			} else {
				p.AptEnergy = int(math.Round(evoCreature.AptEnergy * 1.2))
			}
			envo := map[string]interface{}{"envo": 1, "round": 0, "stage": 0}
			p.Property["envoInfo"] = envo
			applyFeatherEvolutionAptitudes(p, 0, 0)
			s.enrichPetPreservingVitals(ctx, p)
			if err := s.petRepo.Save(ctx, p); err != nil {
				return nil, err
			}
			return &PetEvolutionResult{Pet: p, PID: p.ID, TID: p.TemplateID, Envo: envo}, nil
		}
	}

	if !p.Evolve() {
		return nil, pkgerrors.ErrInvalidInput
	}
	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}
	envo := map[string]interface{}{"envo": p.EvolutionLv, "round": 0, "stage": 0}
	p.Property["envoInfo"] = envo
	s.enrichPetPreservingVitals(ctx, p)
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}
	return &PetEvolutionResult{Pet: p, PID: p.ID, TID: p.TemplateID, Envo: envo}, nil
}

func (s *Service) FeatherPet(ctx context.Context, charID, petID int64, useProtect bool) (*PetFeatherResult, error) {
	return s.advancePetFeather(ctx, charID, petID, useProtect, false)
}

func (s *Service) FeatherPetNextStep(ctx context.Context, charID, petID int64) (*PetFeatherResult, error) {
	return s.advancePetFeather(ctx, charID, petID, false, true)
}

func (s *Service) advancePetFeather(ctx context.Context, charID, petID int64, useProtect, nextRound bool) (*PetFeatherResult, error) {
	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}
	envo := readEnvoMap(p.Property["envoInfo"])
	if contractInt(envo["envo"]) <= 0 && p.EvolutionLv <= 0 {
		return nil, pkgerrors.ErrInvalidInput
	}
	round := contractInt(envo["round"])
	stage := contractInt(envo["stage"])
	if round < 0 {
		round = 0
	}
	if stage < 0 {
		stage = 0
	}
	if round > petFeatherMaxRound || (round == petFeatherMaxRound && stage >= petFeatherMaxStage) {
		return nil, pkgerrors.ErrInvalidInput
	}

	var newNpPnt int64
	spentNP := false
	if !nextRound {
		if stage >= petFeatherMaxStage {
			return nil, pkgerrors.ErrInvalidInput
		}
		if s.charRepo != nil {
			char, cErr := s.charRepo.FindByID(ctx, charID)
			if cErr != nil || char == nil {
				return nil, pkgerrors.ErrNotFound
			}
			cost := petFeatherCostParam * petFeatherCostTable[round][stage]
			if err := char.DeductCurrency(domainchar.CurrencyNpPoint, cost); err != nil {
				return nil, pkgerrors.ErrInsufficientFunds
			}
			if err := s.charRepo.Update(ctx, char); err != nil {
				return nil, err
			}
			bal, _ := char.GetGameCurrencyTotal(domainchar.CurrencyNpPoint)
			newNpPnt = int64(bal)
			spentNP = true
		}
		stage++
	} else {
		if stage < petFeatherMaxStage || round >= petFeatherMaxRound {
			return nil, pkgerrors.ErrInvalidInput
		}
		round++
		stage = 0
	}

	envo = map[string]interface{}{"envo": max(1, p.EvolutionLv), "round": round, "stage": stage}
	p.Property["envoInfo"] = envo
	applyFeatherEvolutionAptitudes(p, round, stage)
	s.enrichPetPreservingVitals(ctx, p)
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}

	num := 1
	if nextRound {
		num = 100
	}
	return &PetFeatherResult{
		Pet:      p,
		Num:      num,
		PID:      p.ID,
		Success:  true,
		Round:    round,
		Stage:    stage,
		Protect:  useProtect,
		NewNpPnt: newNpPnt,
		SpentNP:  spentNP,
	}, nil
}

func (s *Service) findHandbookEvolutionTarget(creatureTID int) int {
	if s == nil || s.gameDataManager == nil || creatureTID <= 0 {
		return 0
	}
	for _, hb := range s.gameDataManager.GetAllCreatureHandbooks() {
		if hb != nil && int(hb.RelateID) == creatureTID && int(hb.EvolutionID) > 0 {
			return int(hb.EvolutionID)
		}
	}
	return 0
}

func applyFeatherEvolutionAptitudes(p *domainpet.Pet, round, stage int) {
	if p == nil {
		return
	}
	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}
	if round < 0 {
		round = 0
	} else if round > petFeatherMaxRound {
		round = petFeatherMaxRound
	}
	if stage < 0 {
		stage = 0
	} else if stage > petFeatherMaxStage {
		stage = petFeatherMaxStage
	}
	if profile, ok := featherProfileByEvoID[p.TemplateID]; ok {
		p.Property["aptStrengthEvolution"] = profile[0][round][stage]
		p.Property["aptStaminaEvolution"] = profile[1][round][stage]
		p.Property["aptAgilityEvolution"] = profile[2][round][stage]
		p.Property["aptIntelligenceEvolution"] = profile[3][round][stage]
		p.Property["aptEnergyEvolution"] = profile[4][round][stage]
		return
	}
	bonus := (round*10 + stage) * 60
	p.Property["aptStrengthEvolution"] = bonus
	p.Property["aptStaminaEvolution"] = bonus
	p.Property["aptAgilityEvolution"] = bonus
	p.Property["aptIntelligenceEvolution"] = bonus
	p.Property["aptEnergyEvolution"] = bonus
}

func readEnvoMap(raw interface{}) map[string]interface{} {
	if m, ok := raw.(map[string]interface{}); ok && m != nil {
		return m
	}
	return map[string]interface{}{}
}
