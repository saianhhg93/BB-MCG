// Open-sourced by BaoLT

// Explorer medal service manages level-up mutations for the FeatureExplorerMedal
// feature state. State is stored as info:"<level>|<score>" in the generic character
// feature store; parsing and persistence go through the statfeature repository so
// the login cData serializer (login_blobs.go) stays consistent.
//
// Upgrade semantics: score is cumulative (never consumed). A level-up succeeds when
// the player's current score >= nextLevel.cost. Score never decreases; only level
// advances. At level 100 (max) the service returns ErrAtMaxLevel.
package explorermedal

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

const (
	MaxMedalLevel        = 100
	emGoldBasicCost      = 50
	emGoldBasicCharge    = 50
	emGoldAdvancedCost   = 500
	emGoldAdvancedCharge = 550
)

var (
	ErrAtMaxLevel        = errors.New("explorermedal: already at max level")
	ErrInsufficientScore = errors.New("explorermedal: insufficient EMP score")
	ErrInsufficientGold  = errors.New("explorermedal: insufficient gold")
	ErrCharMissing       = errors.New("explorermedal: character not found")
)

type StateAccessor interface {
	ListCharacterFeatureStates(ctx context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error)
	UpsertCharacterFeatureState(ctx context.Context, state *domainfeature.CharacterFeatureState) error
}

type LevelUpResult struct {
	Level   int
	Score   int
	Charge  int
	PropMap map[string]interface{}
}

type GoldLevelUpResult struct {
	Level     int
	Score     int
	Charge    int
	PropMap   map[string]interface{}
	LeveledUp bool
	GoldLeft  int64
}

type Service struct {
	repo     StateAccessor
	charRepo domainchar.Repository
	gameData *gamedata.Manager
}

func NewService(repo StateAccessor, gameData *gamedata.Manager) *Service {
	return &Service{repo: repo, gameData: gameData}
}

func (s *Service) SetCharacterRepository(repo domainchar.Repository) {
	s.charRepo = repo
}

func (s *Service) GetStateWithCharge(ctx context.Context, charID int64) (level int, score int, charge int, err error) {
	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("explorermedal: list feature states: %w", err)
	}
	for _, st := range states {
		if st.FeatureKey != domainfeature.FeatureExplorerMedal {
			continue
		}
		level, score, charge = parseInfoWithCharge(st.State)
		return level, score, charge, nil
	}
	return 0, 0, 0, nil
}

func (s *Service) GetState(ctx context.Context, charID int64) (level int, score int, err error) {
	level, score, _, err = s.GetStateWithCharge(ctx, charID)
	return level, score, err
}

func (s *Service) BuildPanelResponse(level, score int) []interface{} {
	return s.BuildPanelResponseWithCharge(level, score, 0)
}

func (s *Service) BuildPanelResponseWithCharge(level, score, charge int) []interface{} {
	propMap := s.buildCumulativePropMap(level)
	return []interface{}{level, propMap, score, charge}
}

func (s *Service) LevelUpByGold(ctx context.Context, charID int64, goldType int) (GoldLevelUpResult, error) {
	if s.charRepo == nil {
		return GoldLevelUpResult{}, ErrCharMissing
	}
	level, score, charge, err := s.GetStateWithCharge(ctx, charID)
	if err != nil {
		return GoldLevelUpResult{}, err
	}
	if level >= MaxMedalLevel || s.gameData.GetExplorerMedal(level+1) == nil {
		return GoldLevelUpResult{}, ErrAtMaxLevel
	}

	goldCost := int64(emGoldBasicCost)
	chargeGain := emGoldBasicCharge
	if goldType == 1 {
		goldCost = emGoldAdvancedCost
		chargeGain = emGoldAdvancedCharge
	}

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return GoldLevelUpResult{}, ErrCharMissing
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, goldCost); err != nil {
		return GoldLevelUpResult{}, ErrInsufficientGold
	}

	charge += chargeGain
	oldLevel := level
	for level < MaxMedalLevel {
		nextTpl := s.gameData.GetExplorerMedal(level + 1)
		if nextTpl == nil {
			break
		}
		req := int(nextTpl.Cost)
		if req <= 0 {
			req = 100
		}
		if charge < req {
			break
		}
		charge -= req
		level++
	}

	if err := s.charRepo.Update(ctx, char); err != nil {
		return GoldLevelUpResult{}, err
	}
	infoStr := fmt.Sprintf("%d|%d|%d", level, score, charge)
	if err := s.repo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureExplorerMedal,
		State:       map[string]interface{}{"info": infoStr},
	}); err != nil {
		return GoldLevelUpResult{}, err
	}

	return GoldLevelUpResult{
		Level:     level,
		Score:     score,
		Charge:    charge,
		PropMap:   s.buildCumulativePropMap(level),
		LeveledUp: level > oldLevel,
		GoldLeft:  char.Gold,
	}, nil
}

func (s *Service) LevelUp(ctx context.Context, charID int64) (LevelUpResult, error) {
	level, score, charge, err := s.GetStateWithCharge(ctx, charID)
	if err != nil {
		return LevelUpResult{}, err
	}
	if level >= MaxMedalLevel {
		return LevelUpResult{}, ErrAtMaxLevel
	}
	nextLevel := level + 1
	nextTemplate := s.gameData.GetExplorerMedal(nextLevel)
	if nextTemplate == nil {
		return LevelUpResult{}, ErrAtMaxLevel
	}
	requiredScore := int(nextTemplate.Cost)
	if score < requiredScore {
		return LevelUpResult{}, ErrInsufficientScore
	}
	newLevel := nextLevel
	infoStr := fmt.Sprintf("%d|%d", newLevel, score)
	if charge > 0 {
		infoStr = fmt.Sprintf("%d|%d|%d", newLevel, score, charge)
	}
	newState := &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureExplorerMedal,
		State:       map[string]interface{}{"info": infoStr},
	}
	if err := s.repo.UpsertCharacterFeatureState(ctx, newState); err != nil {
		return LevelUpResult{}, fmt.Errorf("explorermedal: persist level up: %w", err)
	}
	propMap := s.buildCumulativePropMap(newLevel)
	return LevelUpResult{
		Level:   newLevel,
		Score:   score,
		Charge:  charge,
		PropMap: propMap,
	}, nil
}

func (s *Service) buildCumulativePropMap(level int) map[string]interface{} {
	totals := map[int]float64{}
	for i := 1; i <= level; i++ {
		t := s.gameData.GetExplorerMedal(i)
		if t == nil {
			continue
		}
		addTemplateToPropMap(totals, t)
	}
	result := make(map[string]interface{}, len(totals))
	for k, v := range totals {
		result[strconv.Itoa(k)] = v
	}
	return result
}

func addTemplateToPropMap(totals map[int]float64, t *models.ExplorerMedalTemplate) {
	types := []float64{
		t.PropType1, t.PropType2, t.PropType3, t.PropType4,
		t.PropType5, t.PropType6, t.PropType7, t.PropType8,
	}
	nums := []float64{
		t.PropNum1, t.PropNum2, t.PropNum3, t.PropNum4,
		t.PropNum5, t.PropNum6, t.PropNum7, t.PropNum8,
	}
	for i, pt := range types {
		propType := int(pt)
		if propType <= 0 {
			continue
		}
		totals[propType] += nums[i]
	}
}

func parseInfoField(state map[string]interface{}) (level int, score int) {
	level, score, _ = parseInfoWithCharge(state)
	return level, score
}

func parseInfoWithCharge(state map[string]interface{}) (level int, score int, charge int) {
	raw, ok := state["info"]
	if !ok {
		return 0, 0, 0
	}
	info, ok := raw.(string)
	if !ok {
		return 0, 0, 0
	}
	parts := strings.Split(info, "|")
	if len(parts) < 1 {
		return 0, 0, 0
	}
	level, _ = strconv.Atoi(strings.TrimSpace(parts[0]))
	if len(parts) >= 2 {
		score, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
	}
	if len(parts) >= 3 {
		charge, _ = strconv.Atoi(strings.TrimSpace(parts[2]))
	}
	return level, score, charge
}
