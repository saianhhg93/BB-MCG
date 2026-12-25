// Skill Gems application service: stored gems, unlocking checks and the skills they lend. See books.go for the catalog
// and socket.go for setting and removing a gem.
package skillgem

import (
	"context"
	"strconv"
	"sync"

	appitem "mcgame-server/internal/application/item"
	appstoneseal "mcgame-server/internal/application/stoneseal"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type Service struct {
	featureRepo      domainfeature.Repository
	charRepo         domainchar.Repository
	itemService      *appitem.Service
	stoneSealService *appstoneseal.Service
	gameData         *gamedata.Manager
	log              *zap.Logger
	locks            sync.Map
}

func NewService(
	featureRepo domainfeature.Repository,
	charRepo domainchar.Repository,
	itemService *appitem.Service,
	stoneSealService *appstoneseal.Service,
	gameData *gamedata.Manager,
	log *zap.Logger,
) *Service {
	if log == nil {
		log = zap.NewNop()
	}
	return &Service{
		featureRepo:      featureRepo,
		charRepo:         charRepo,
		itemService:      itemService,
		stoneSealService: stoneSealService,
		gameData:         gameData,
		log:              log,
	}
}

func (s *Service) loadGemsState(ctx context.Context, charID int64) (map[string]interface{}, error) {
	if s.featureRepo == nil {
		return map[string]interface{}{}, nil
	}
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]interface{})
	for _, st := range states {
		if st != nil && st.FeatureKey == domainfeature.FeatureSkillGems && st.State != nil {
			for _, k := range []string{"3", "7"} {
				if v, ok := st.State[k].(map[string]interface{}); ok && v != nil && toIntVal(v["sid"]) > 0 {
					out[k] = v
				}
			}
			break
		}
	}
	return out, nil
}

func (s *Service) saveGemsState(ctx context.Context, charID int64, gems map[string]interface{}) error {
	if s.featureRepo == nil {
		return pkgerrors.ErrSystemError
	}
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureSkillGems,
		State:       gems,
	})
}

func toIntVal(raw interface{}) int {
	switch v := raw.(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		return 0
	}
}

func isStoneSealUnlocked(stoneSealData map[string]interface{}, equipSid int) bool {
	if stoneSealData == nil {
		return false
	}
	entry, ok := stoneSealData[strconv.Itoa(equipSid)].(map[string]interface{})
	if !ok || entry == nil {
		return false
	}
	if toIntVal(entry["lvl"]) < 5 {
		return false
	}
	holes, ok := entry["data"].(map[string]interface{})
	if !ok || holes == nil {
		return false
	}
	filled := 0
	for i := 1; i <= 10; i++ {
		if toIntVal(holes["s"+strconv.Itoa(i)]) > 0 {
			filled++
		}
	}
	return filled >= 10
}

func (s *Service) hasValidEquippedTarget(ctx context.Context, charID int64, equipSid int) bool {
	if s.itemService == nil {
		return false
	}
	allItems, err := s.itemService.GetAllItems(ctx, charID)
	if err != nil {
		return false
	}
	for _, it := range allItems {
		if it == nil || it.SlotType != domainitem.SlotTypeEquipped {
			continue
		}
		tpl := s.itemService.GetEquipmentTemplate(it.TemplateID)
		if it.CalculateSID() == equipSid || (tpl != nil && int(tpl.Position) == equipSid) {
			return it.Durability == nil || *it.Durability > 0
		}
	}
	return false
}

func (s *Service) Init(ctx context.Context, charID int64) (map[string]interface{}, error) {
	books, _ := s.buildBooks()
	gems, err := s.loadGemsState(ctx, charID)
	if err != nil {
		return nil, err
	}
	var stoneSealData map[string]interface{}
	if s.stoneSealService != nil {
		stoneSealData, _ = s.stoneSealService.GetData(ctx, charID)
	}
	s.annotateGemEntries(ctx, charID, gems, stoneSealData)
	return map[string]interface{}{
		"books": books,
		"gems":  gems,
	}, nil
}

func (s *Service) annotateGemEntries(ctx context.Context, charID int64, gems map[string]interface{}, stoneSealData map[string]interface{}) {
	for _, k := range []string{"3", "7"} {
		entry, ok := gems[k].(map[string]interface{})
		if !ok || entry == nil {
			continue
		}
		equipSid, _ := strconv.Atoi(k)
		entry["on"] = isStoneSealUnlocked(stoneSealData, equipSid) && s.hasValidEquippedTarget(ctx, charID, equipSid)
	}
}

func (s *Service) ActiveGemSkillIDs(ctx context.Context, charID int64) ([]int, error) {
	gems, err := s.loadGemsState(ctx, charID)
	if err != nil || len(gems) == 0 {
		return nil, err
	}
	var stoneSealData map[string]interface{}
	if s.stoneSealService != nil {
		stoneSealData, _ = s.stoneSealService.GetData(ctx, charID)
	}
	s.annotateGemEntries(ctx, charID, gems, stoneSealData)
	var out []int
	for _, k := range []string{"3", "7"} {
		entry, ok := gems[k].(map[string]interface{})
		if !ok || entry == nil {
			continue
		}
		active, _ := entry["on"].(bool)
		sid := toIntVal(entry["sid"])
		if active && sid > 0 {
			out = append(out, sid)
		}
	}
	return out, nil
}

func (s *Service) HasActiveGemSkill(ctx context.Context, charID int64, skillID int) (bool, error) {
	if skillID <= 0 {
		return false, nil
	}
	ids, err := s.ActiveGemSkillIDs(ctx, charID)
	if err != nil {
		return false, err
	}
	for _, id := range ids {
		if id == skillID {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) Gems(ctx context.Context, charID int64) (map[string]interface{}, error) {
	gems, err := s.loadGemsState(ctx, charID)
	if err != nil {
		return nil, err
	}
	stoneSealData, err := s.stoneSealService.GetData(ctx, charID)
	if err != nil {
		return nil, err
	}
	s.annotateGemEntries(ctx, charID, gems, stoneSealData)
	return gems, nil
}
