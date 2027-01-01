// Wing & Feather application service core, shared helpers, and pending confirmation state.
package wing

import (
	"encoding/json"
	"math/rand"
	"strconv"
	"strings"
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
	return domainitem.WingQualityMultiplierRange(colorCode)
}

func AdvanceMultiplier(level int) float64 {
	if level <= 0 {
		return 1.0
	}
	if level > wingMaxAdvanceLvl {
		level = wingMaxAdvanceLvl
	}
	return 1.0 + float64(wingProTotalAdd[level-1])/100.0
}

func wingAdvanceMultiplier(level int) float64 {
	return AdvanceMultiplier(level)
}

func wingMaxBindPercentForColor(tpl *models.EquiptTemplateTemplate, colorCode int) int {
	base := 0
	if tpl != nil {
		base = int(tpl.BindPropNum)
	}
	return domainitem.WingBindMax(base, colorCode)
}

type pendingWingPrefix struct {
	WingID int64
	Color  int
	Level  int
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

type pendingWingDye struct {
	WingID int64
	Picks  []WingDyePick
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
	charLocks     sync.Map
	rollPercent   func() int
	pendingPrefix map[int64]*pendingWingPrefix
	pendingBind   map[int64]*pendingWingBind
	pendingDye    map[int64]pendingWingDye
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
		rollPercent:   func() int { return rand.Intn(100) },
		pendingPrefix: make(map[int64]*pendingWingPrefix),
		pendingBind:   make(map[int64]*pendingWingBind),
		pendingDye:    make(map[int64]pendingWingDye),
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
	return int(wingPropInt64(props, key))
}

func wingPropInt64(props map[string]interface{}, key string) int64 {
	switch v := props[key].(type) {
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	case string:
		number, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil {
			return 0
		}
		return number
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

func MaxWingHoleNum(color int) int {
	if color >= 4 {
		return 55
	}
	if color == 3 {
		return 33
	}
	return 22
}

func maxWingHoleNum(color int) int {
	return MaxWingHoleNum(color)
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
