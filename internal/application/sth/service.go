// Application service for Secret Treasure Hunt (Activity 59, 103 grids, dice, auto-play, debuff, help, rankings).
package sth

import (
	"context"
	"math/rand"
	"strconv"
	"time"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	STHLastGrid        = 103
	STHDailyDiceCap    = 50
	STHPTDiceGold      = 20
	STHXYDiceGold      = 50
	STHJiechuGold      = 10
	STHLiJiGoldPerStep = 5
	STHDefaultPTDice   = 10
	STHDefaultXYDice   = 3
)

type RankRepository interface {
	UpsertSTHRanking(ctx context.Context, weekKey string, charID int64, charName string, scoreDelta, bestTimeSec int) error
	ListSTHScoreRanks(ctx context.Context, weekKey string, limit int) ([]postgres.STHRankRow, error)
	ListSTHSpeedRanks(ctx context.Context, weekKey string, limit int) ([]postgres.STHRankRow, error)
}

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type GameDataProvider interface {
	GetMeventMap(id int) *models.MeventMapTemplate
	GetMeventType(id int) *models.MeventTypeTemplate
}

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type Service struct {
	repo        RankRepository
	featureRepo domainfeature.Repository
	charRepo    CharacterStore
	gameData    GameDataProvider
	items       ItemGranter
	logger      *zap.Logger
	nowFn       func() time.Time
	rngFn       func(int) int
}

func NewService(repo RankRepository, featureRepo domainfeature.Repository, charRepo CharacterStore, gameData GameDataProvider, items ItemGranter, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		repo:        repo,
		featureRepo: featureRepo,
		charRepo:    charRepo,
		gameData:    gameData,
		items:       items,
		logger:      logger,
		nowFn:       gametime.Now,
		rngFn:       rand.Intn,
	}
}

func (s *Service) WeekKey() string {
	return gametime.ISOWeekKey(s.nowFn())
}

func (s *Service) GetCharName(ctx context.Context, charID int64) string {
	if s.charRepo == nil || charID <= 0 {
		return "Hảo hữu"
	}
	if c, err := s.charRepo.FindByID(ctx, charID); err == nil && c != nil && c.Name != "" {
		return c.Name
	}
	return "Hảo hữu"
}

func (s *Service) GetData(ctx context.Context, charID int64) (map[string]interface{}, map[string]interface{}, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	dataObj := map[string]interface{}{
		"atGridNum":       intFromMap(st, "atGridNum", 1),
		"ptSZnum":         intFromMap(st, "ptSZnum", STHDefaultPTDice),
		"xySZnum":         intFromMap(st, "xySZnum", STHDefaultXYDice),
		"allSZBuyNum":     intFromMap(st, "allSZBuyNum", 0),
		"check":           map[string]interface{}{"pt": boolFromMap(st, "checkPT"), "xy": boolFromMap(st, "checkXY")},
		"nullGridMapData": map[string]interface{}{},
		"haveGo":          intSliceFromState(st, "haveGo"),
	}
	canPlayObj := map[string]interface{}{
		"flag": boolFromMapDefault(st, "canPlay", true),
		"type": intFromMap(st, "trapType", 0),
	}
	autoObj := map[string]interface{}{
		"play": boolFromMap(st, "autoPlay"),
		"num":  intFromMap(st, "autoNum", 0),
	}
	return dataObj, canPlayObj, autoObj
}

func (s *Service) RollNormal(ctx context.Context, charID int64) (int, int) {
	st := s.loadDayState(ctx, charID)
	if !boolFromMapDefault(st, "canPlay", true) {
		return 0, 11
	}
	if boolFromMap(st, "autoPlay") {
		return 0, 16
	}
	pt := intFromMap(st, "ptSZnum", STHDefaultPTDice)
	if pt <= 0 {
		return 0, 15
	}
	step := s.rngFn(6) + 1
	s.advanceGrid(st, step)
	st["ptSZnum"] = pt - 1
	s.saveState(ctx, charID, st)
	return step, 0
}

func (s *Service) RollLucky(ctx context.Context, charID int64, step int) (int, int) {
	if step < 1 || step > 6 {
		return 0, 0
	}
	st := s.loadDayState(ctx, charID)
	if !boolFromMapDefault(st, "canPlay", true) {
		return 0, 11
	}
	xy := intFromMap(st, "xySZnum", STHDefaultXYDice)
	if xy <= 0 {
		return 0, 15
	}
	s.advanceGrid(st, step)
	st["xySZnum"] = xy - 1
	s.saveState(ctx, charID, st)
	return step, 0
}

func (s *Service) BuyDice(ctx context.Context, charID int64, diceType, count int) (*domainchar.Character, map[string]interface{}, int) {
	if (diceType != 1 && diceType != 2) || count <= 0 || s.charRepo == nil || charID <= 0 {
		return nil, nil, 29
	}
	st := s.loadDayState(ctx, charID)
	bought := intFromMap(st, "allSZBuyNum", 0)
	if bought+count > STHDailyDiceCap {
		return nil, nil, 31
	}
	unitGold := STHPTDiceGold
	if diceType == 2 {
		unitGold = STHXYDiceGold
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, 29
	}
	if diceType == 1 {
		st["ptSZnum"] = intFromMap(st, "ptSZnum", STHDefaultPTDice) + count
	} else {
		st["xySZnum"] = intFromMap(st, "xySZnum", STHDefaultXYDice) + count
	}
	st["allSZBuyNum"] = bought + count
	if err := s.spend(ctx, charID, int64(unitGold*count), char, st); err != nil {
		return char, nil, 29
	}
	return char, s.buildSZNumPayload(st), 0
}

func (s *Service) SetCheck(ctx context.Context, charID int64, diceType int, checked bool) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	if diceType == 1 {
		st["checkPT"] = checked
	} else if diceType == 2 {
		st["checkXY"] = checked
	}
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"pt": boolFromMap(st, "checkPT"),
		"xy": boolFromMap(st, "checkXY"),
	}
}

func (s *Service) ReleaseTrapByGold(ctx context.Context, charID int64) (*domainchar.Character, int) {
	if s.charRepo == nil || charID <= 0 {
		return nil, 29
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, 29
	}
	st := s.loadDayState(ctx, charID)
	st["canPlay"] = true
	st["trapType"] = 0
	if err := s.spend(ctx, charID, STHJiechuGold, char, st); err != nil {
		return char, 29
	}
	return char, 0
}

func (s *Service) ReleaseTrapByFriend(ctx context.Context, charID int64) {
	st := s.loadDayState(ctx, charID)
	st["canPlay"] = true
	st["trapType"] = 0
	s.saveState(ctx, charID, st)
}

func (s *Service) ListScoreRank(ctx context.Context) []map[string]interface{} {
	if s.repo == nil {
		return []map[string]interface{}{}
	}
	rows, err := s.repo.ListSTHScoreRanks(ctx, s.WeekKey(), 20)
	if err != nil {
		return []map[string]interface{}{}
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]interface{}{"rank": r.Rank, "name": r.CharName, "score": r.Value})
	}
	return out
}

func (s *Service) ListSpeedRank(ctx context.Context) []map[string]interface{} {
	if s.repo == nil {
		return []map[string]interface{}{}
	}
	rows, err := s.repo.ListSTHSpeedRanks(ctx, s.WeekKey(), 20)
	if err != nil {
		return []map[string]interface{}{}
	}
	out := make([]map[string]interface{}, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]interface{}{"rank": r.Rank, "name": r.CharName, "time": r.Value})
	}
	return out
}

func (s *Service) buildSZNumPayload(st map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"pt":    intFromMap(st, "ptSZnum", STHDefaultPTDice),
		"xy":    intFromMap(st, "xySZnum", STHDefaultXYDice),
		"all":   intFromMap(st, "allSZBuyNum", 0),
		"check": map[string]interface{}{"pt": boolFromMap(st, "checkPT"), "xy": boolFromMap(st, "checkXY")},
	}
}

func (s *Service) advanceGrid(st map[string]interface{}, step int) {
	grid := intFromMap(st, "atGridNum", 1) + step
	if grid > STHLastGrid {
		grid = STHLastGrid
	}
	st["atGridNum"] = grid
	st["pendingStop"] = true
	if grid == 1 || grid > 1 {
		haveGo := intSliceFromState(st, "haveGo")
		seen := false
		for _, g := range haveGo {
			if g == grid {
				seen = true
				break
			}
		}
		if !seen {
			haveGo = append(haveGo, grid)
		}
		st["haveGo"] = haveGo
	}
}

func (s *Service) loadDayState(ctx context.Context, charID int64) map[string]interface{} {
	today := gametime.DayKey(s.nowFn())
	out := map[string]interface{}{
		"day":         today,
		"atGridNum":   1,
		"ptSZnum":     STHDefaultPTDice,
		"xySZnum":     STHDefaultXYDice,
		"allSZBuyNum": 0,
		"canPlay":     true,
		"trapType":    0,
		"autoPlay":    false,
		"autoNum":     0,
		"startSec":    int(s.nowFn().Unix()),
		"haveGo":      []int{},
	}
	if s.featureRepo == nil || charID <= 0 {
		return out
	}
	list, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return rewards.Unread(out)
	}
	for _, st := range list {
		if st != nil && st.FeatureKey == domainfeature.FeatureSTH {
			if savedDay, _ := st.State["day"].(string); savedDay == today {
				for k, v := range rewards.CloneState(st.State) {
					out[k] = v
				}
			}
			break
		}
	}
	return out
}

func (s *Service) saveState(ctx context.Context, charID int64, st map[string]interface{}) {
	if err := s.saveStateErr(ctx, charID, st); err != nil {
		s.logger.Error("treasure board state not saved", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (s *Service) saveStateErr(ctx context.Context, charID int64, st map[string]interface{}) error {
	if s.featureRepo == nil || charID <= 0 {
		return nil
	}
	if err := rewards.Savable(st); err != nil {
		return err
	}
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureSTH,
		State:       st,
	})
}

func intFromMap(m map[string]interface{}, key string, def int) int {
	if m == nil {
		return def
	}
	switch v := m[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func boolFromMap(m map[string]interface{}, key string) bool {
	if m == nil {
		return false
	}
	b, _ := m[key].(bool)
	return b
}

func boolFromMapDefault(m map[string]interface{}, key string, def bool) bool {
	if m == nil {
		return def
	}
	v, exists := m[key]
	if !exists {
		return def
	}
	b, ok := v.(bool)
	if !ok {
		return def
	}
	return b
}

func intSliceFromState(m map[string]interface{}, key string) []int {
	if m == nil {
		return []int{}
	}
	switch raw := m[key].(type) {
	case []int:
		return raw
	case []interface{}:
		out := make([]int, 0, len(raw))
		for _, item := range raw {
			if f, ok := item.(float64); ok {
				out = append(out, int(f))
			} else if n, ok := item.(int); ok {
				out = append(out, n)
			}
		}
		return out
	}
	return []int{}
}
