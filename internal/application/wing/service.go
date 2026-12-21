// Wing & Feather application service core, shared helpers, and pending confirmation state.
package wing

import (
	"context"
	"encoding/json"
	"math"
	"sync"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	wingKind           = 13
	wingPosition       = 22
	featherKind        = 14
	featherFormulaType = 1400
	wingMaxStar        = 10
	wingMaxAdvanceLvl  = 10
)

var wingEvolutionExpReq = [wingMaxAdvanceLvl]int{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000}

var wingProTotalAdd = [wingMaxAdvanceLvl]int{3, 8, 15, 24, 34, 45, 57, 70, 84, 99}

func wingQualityMultiplierRange(colorCode int) (float64, float64) {
	switch {
	case colorCode >= 4:
		return 2.3, 3.5
	case colorCode == 3:
		return 1.6, 2.1
	case colorCode == 2:
		return 1.3, 1.5
	case colorCode == 1:
		return 1.05, 1.25
	default:
		return 1.0, 1.0
	}
}

func wingAdvanceMultiplier(level int) float64 {
	if level <= 0 {
		return 1.0
	}
	if level > wingMaxAdvanceLvl {
		level = wingMaxAdvanceLvl
	}
	return 1.0 + float64(wingProTotalAdd[level-1])/100.0
}

func wingMaxBindPercentForColor(tpl *models.EquiptTemplateTemplate, colorCode int) int {
	base := 6
	if tpl != nil && tpl.BindPropNum > 0 {
		base = int(tpl.BindPropNum)
	}
	_, maxMult := wingQualityMultiplierRange(colorCode)
	maxPct := int(math.Round(float64(base) * maxMult))
	if maxPct > wingMaxBindPercent {
		maxPct = wingMaxBindPercent
	}
	if maxPct < 1 {
		maxPct = 1
	}
	return maxPct
}

type pendingWingPrefix struct {
	WingID int64
	Props  map[string]interface{}
}

type pendingWingBind struct {
	WingID int64
	B1     int
	B2     int
}

type WingDyePick struct {
	Color string `json:"color"`
	Res   int64  `json:"res"`
}

type RateProvider interface {
	WingStarRates() [11]int
	WingJoinRates() [4]int
	WingEvoCritX5Rate() int
	WingFeatherUpdateRates() [4]int
	WingFeatherUpdateLuckBonus() int
	WingFeatherMixRates() (normal, rare, luckBonus int)
}

type Service struct {
	itemRepo      domainitem.Repository
	charRepo      domainchar.Repository
	itemService   *appitem.Service
	gameData      *gamedata.Manager
	rateProvider  RateProvider
	log           *zap.Logger
	mu            sync.Mutex
	pendingPrefix map[int64]*pendingWingPrefix
	pendingBind   map[int64]*pendingWingBind
	pendingDye    map[int64][]WingDyePick
}

func NewService(
	itemRepo domainitem.Repository,
	charRepo domainchar.Repository,
	itemService *appitem.Service,
	gameData *gamedata.Manager,
	log *zap.Logger,
) *Service {
	if log == nil {
		log = zap.NewNop()
	}
	return &Service{
		itemRepo:      itemRepo,
		charRepo:      charRepo,
		itemService:   itemService,
		gameData:      gameData,
		log:           log,
		pendingPrefix: make(map[int64]*pendingWingPrefix),
		pendingBind:   make(map[int64]*pendingWingBind),
		pendingDye:    make(map[int64][]WingDyePick),
	}
}

func (s *Service) SetRateProvider(p RateProvider) {
	s.rateProvider = p
}

func isWingTpl(tpl *models.EquiptTemplateTemplate) bool {
	return tpl != nil && int(tpl.Kind) == wingKind
}

func isFeatherTpl(tpl *models.ItemTemplateTemplate) bool {
	return tpl != nil && int(tpl.Kind) == featherKind
}

func wingPropInt(props map[string]interface{}, key string) int {
	if props == nil {
		return 0
	}
	switch v := props[key].(type) {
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

func wingPropInt64(props map[string]interface{}, key string) int64 {
	if props == nil {
		return 0
	}
	switch v := props[key].(type) {
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	default:
		return 0
	}
}

func parseWingFlag(raw interface{}) map[string]interface{} {
	out := make(map[string]interface{})
	str, ok := raw.(string)
	if !ok || str == "" {
		return out
	}
	_ = json.Unmarshal([]byte(str), &out)
	return out
}

func marshalWingFlag(flagMap map[string]interface{}) string {
	b, _ := json.Marshal(flagMap)
	return string(b)
}

func decodeWingHoles(holeNum int) (int, int) {
	if holeNum <= 0 {
		return 0, 0
	}
	return holeNum / 10, holeNum % 10
}

func maxWingHoleNum(color int) int {
	if color >= 4 {
		return 55
	}
	if color == 3 {
		return 33
	}
	return 22
}

func deductSilverAuto(char *domainchar.Character, cost int64) error {
	if cost <= 0 {
		return nil
	}
	if char == nil {
		return pkgerrors.ErrNotFound
	}
	totalSilver := char.MoneyBind + char.Money
	if totalSilver < cost {
		return pkgerrors.ErrInsufficientFunds
	}
	bindUse := cost
	if bindUse > char.MoneyBind {
		bindUse = char.MoneyBind
	}
	if bindUse > 0 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, bindUse); err != nil {
			return err
		}
	}
	rem := cost - bindUse
	if rem > 0 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyMoney, rem); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) resolveWingItem(ctx context.Context, charID, wingID int64) (*domainitem.Item, *models.EquiptTemplateTemplate, error) {
	if s.itemRepo == nil || s.gameData == nil {
		return nil, nil, pkgerrors.ErrSystemError
	}
	it, err := s.itemRepo.FindByID(ctx, wingID)
	if err != nil || it == nil || it.CharacterID != charID {
		return nil, nil, pkgerrors.ErrItemNotFound
	}
	tpl := s.gameData.GetEquipment(it.TemplateID)
	if !isWingTpl(tpl) {
		return nil, nil, pkgerrors.ErrInvalidInput
	}
	return it, tpl, nil
}

func (s *Service) findEquippedWing(ctx context.Context, charID int64) (*domainitem.Item, *models.EquiptTemplateTemplate, error) {
	if s.itemRepo == nil || s.gameData == nil {
		return nil, nil, pkgerrors.ErrSystemError
	}
	equipped, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeEquipped)
	if err != nil {
		return nil, nil, err
	}
	for _, it := range equipped {
		if it == nil {
			continue
		}
		tpl := s.gameData.GetEquipment(it.TemplateID)
		if isWingTpl(tpl) || (it.SlotIndex == wingPosition && tpl != nil && int(tpl.Position) == wingPosition) {
			return it, tpl, nil
		}
	}
	return nil, nil, pkgerrors.ErrItemNotFound
}

func (s *Service) resolveItemRef(ctx context.Context, charID, idx int64, fromTempBag bool) (*domainitem.Item, error) {
	if s.itemRepo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	if fromTempBag {
		tempItems, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeTempBag)
		if err != nil {
			return nil, err
		}
		for _, it := range tempItems {
			if it != nil && it.SlotIndex == int(idx) {
				return it, nil
			}
		}
		for _, it := range tempItems {
			if it != nil && it.ID == idx {
				return it, nil
			}
		}
		return nil, pkgerrors.ErrItemNotFound
	}
	if s.itemService != nil {
		return s.itemService.GetItemByID(ctx, charID, idx)
	}
	it, err := s.itemRepo.FindByID(ctx, idx)
	if err != nil || it == nil || it.CharacterID != charID {
		return nil, pkgerrors.ErrItemNotFound
	}
	return it, nil
}

func (s *Service) countBagItemByTID(ctx context.Context, charID int64, tid int) int {
	if s.itemRepo == nil {
		return 0
	}
	items, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeBag)
	if err != nil {
		return 0
	}
	total := 0
	for _, it := range items {
		if it != nil && it.TemplateID == tid && it.StackCount > 0 {
			total += it.StackCount
		}
	}
	return total
}

func (s *Service) consumeBagItemByTID(ctx context.Context, charID int64, tid, count int, preferID int64) (int64, int, error) {
	if count <= 0 {
		return 0, 0, nil
	}
	if s.itemRepo == nil || s.itemService == nil {
		return 0, 0, pkgerrors.ErrSystemError
	}
	items, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeBag)
	if err != nil {
		return 0, 0, err
	}
	var pool []*domainitem.Item
	total := 0
	for _, it := range items {
		if it != nil && it.TemplateID == tid && it.StackCount > 0 {
			if it.ID == preferID {
				pool = append([]*domainitem.Item{it}, pool...)
			} else {
				pool = append(pool, it)
			}
			total += it.StackCount
		}
	}
	if total < count {
		return 0, 0, pkgerrors.ErrInsufficientFunds
	}
	left := count
	var usedID int64
	remStack := 0
	for _, it := range pool {
		if left <= 0 {
			break
		}
		take := left
		if it.StackCount < take {
			take = it.StackCount
		}
		updated, deleted, consErr := s.itemService.ConsumeItemStackByID(ctx, charID, it.ID, take)
		if consErr != nil {
			return 0, 0, consErr
		}
		if usedID == 0 || it.ID == preferID {
			usedID = it.ID
			if !deleted && updated != nil {
				remStack = updated.StackCount
			} else {
				remStack = 0
			}
		}
		left -= take
	}
	return usedID, remStack, nil
}

func (s *Service) buildWingDTO(it *domainitem.Item) map[string]interface{} {
	if s.itemService == nil || it == nil {
		return map[string]interface{}{}
	}
	return s.itemService.BuildClientItemDTO(it)
}

func scaleWingStat(val int, factor float64) int {
	if val <= 0 {
		return 0
	}
	res := int(math.Round(float64(val) * factor))
	if res < val+1 {
		res = val + 1
	}
	return res
}
