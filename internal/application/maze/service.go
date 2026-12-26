// Application service for Maze progression (14 RPCs): pre-data, refresh, enter, cells, shop, lottery, quiz, buff.
package maze

import (
	"context"
	"math/rand"
	"strconv"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	MazeMinLevel      = 120
	MazeMaxLevel      = 5
	MazeTotalCells    = 53
	MazeDefaultAct    = 25
	MazeFreeRefresh   = 2
	MazeDailyEnters   = 1
	MazeRefreshGold   = 5
	MazeBuyRecoverGld = 5
	MazeBuySkipGld    = 5
	MazeMapTemplateID = 2007
	MazeReturnMapID   = 9
	MazeReturnX       = 1200
	MazeReturnY       = 900
)

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
	UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error
}

type GameDataProvider interface {
	ListMazes() []*models.MazeTemplate
}

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type Service struct {
	featureRepo domainfeature.Repository
	charRepo    CharacterStore
	gameData    GameDataProvider
	items       ItemGranter
	logger      *zap.Logger
	nowFn       func() time.Time
	rngFn       func(int) int
}

func NewService(featureRepo domainfeature.Repository, charRepo CharacterStore, gameData GameDataProvider, items ItemGranter, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		featureRepo: featureRepo,
		charRepo:    charRepo,
		gameData:    gameData,
		items:       items,
		logger:      logger,
		nowFn:       gametime.Now,
		rngFn:       rand.Intn,
	}
}

func (s *Service) GetPreData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	return map[string]interface{}{
		"preData": map[string]interface{}{
			"level":          intFromMap(st, "level", 1),
			"cost":           MazeRefreshGold,
			"refreshNumFree": intFromMap(st, "refreshNumFree", MazeFreeRefresh),
			"enterNumRemain": intFromMap(st, "enterNumRemain", MazeDailyEnters),
		},
	}
}

func (s *Service) Refresh(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	level := intFromMap(st, "level", 1)
	free := intFromMap(st, "refreshNumFree", MazeFreeRefresh)
	var char *domainchar.Character

	if free > 0 {
		free--
		st["refreshNumFree"] = free
		if level < MazeMaxLevel {
			level++
		}
	} else if s.charRepo != nil && charID > 0 {
		if c, err := s.charRepo.FindByID(ctx, charID); err == nil && c != nil {
			if _, dErr := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, MazeRefreshGold); dErr == nil {
				_ = s.charRepo.Update(ctx, c)
				char = c
				if level < MazeMaxLevel && s.rngFn(100) < 70 {
					level++
				}
			}
		}
	}
	st["level"] = level
	s.saveState(ctx, charID, st)
	return char, s.GetPreData(ctx, charID)
}

func (s *Service) Enter(ctx context.Context, charID int64) bool {
	if s.charRepo == nil || charID <= 0 {
		return false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil || char.Level < MazeMinLevel {
		return false
	}
	st := s.loadDayState(ctx, charID)
	rem := intFromMap(st, "enterNumRemain", MazeDailyEnters)
	if rem <= 0 {
		return false
	}
	st["enterNumRemain"] = rem - 1
	st["inMaze"] = true
	st["actNum"] = MazeDefaultAct
	st["skipNum"] = 3
	st["recoverNum"] = 3
	st["currentIndex"] = 0
	st["dropNum"] = 0
	st["dropped"] = map[string]interface{}{}
	st["mazeBuff"] = map[string]interface{}{}
	s.saveState(ctx, charID, st)
	_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{MapID: MazeMapTemplateID, X: 600, Y: 600})
	return true
}

func (s *Service) Leave(ctx context.Context, charID int64) {
	if charID <= 0 {
		return
	}
	st := s.loadDayState(ctx, charID)
	st["inMaze"] = false
	s.saveState(ctx, charID, st)
	if s.charRepo != nil {
		_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{MapID: MazeReturnMapID, X: MazeReturnX, Y: MazeReturnY})
	}
}

func (s *Service) GetMazeData(ctx context.Context, charID int64) (map[string]interface{}, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	return s.buildMazeWire(st), mapFromState(st, "mazeBuff")
}

func (s *Service) BuyRecover(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}, bool) {
	return s.buyCounter(ctx, charID, "recoverNum", MazeBuyRecoverGld)
}

func (s *Service) BuySkip(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}, bool) {
	return s.buyCounter(ctx, charID, "skipNum", MazeBuySkipGld)
}

func (s *Service) buyCounter(ctx context.Context, charID int64, key string, cost int64) (*domainchar.Character, map[string]interface{}, bool) {
	st := s.loadDayState(ctx, charID)
	if s.charRepo == nil || charID <= 0 {
		return nil, s.buildMazeWire(st), false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.buildMazeWire(st), false
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
		return char, s.buildMazeWire(st), false
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return char, s.buildMazeWire(st), false
	}
	st[key] = intFromMap(st, key, 0) + 1
	s.saveState(ctx, charID, st)
	return char, s.buildMazeWire(st), true
}

func (s *Service) ConfirmStep(ctx context.Context, charID int64) (map[string]interface{}, int, *domainchar.Character) {
	st := s.loadDayState(ctx, charID)
	if !boolFromMap(st, "inMaze") {
		return s.buildMazeWire(st), 0, nil
	}
	actNum := intFromMap(st, "actNum", MazeDefaultAct)
	curIdx := intFromMap(st, "currentIndex", 0)
	if actNum <= 0 || curIdx >= MazeTotalCells {
		return s.buildMazeWire(st), 0, nil
	}
	actNum--
	curIdx++
	st["actNum"] = actNum
	st["currentIndex"] = curIdx
	st["dropNum"] = 0
	st["dropped"] = map[string]interface{}{}
	st["lotteryPending"] = true
	st["questionPending"] = true
	eventType := 4
	if s.gameData != nil {
		if list := s.gameData.ListMazes(); len(list) > 0 {
			pick := list[curIdx%len(list)]
			if pick != nil && pick.ID >= 1 && pick.ID <= 14 {
				eventType = int(pick.ID)
			}
		}
	}
	var char *domainchar.Character
	if s.charRepo != nil && charID > 0 {
		if c, err := s.charRepo.FindByID(ctx, charID); err == nil && c != nil {
			_, _ = c.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, 5000)
			c.GainExperience(10000)
			_ = s.charRepo.Update(ctx, c)
			char = c
		}
	}
	s.saveState(ctx, charID, st)
	return s.buildMazeWire(st), eventType, char
}

func (s *Service) SkipStep(ctx context.Context, charID int64) (map[string]interface{}, bool) {
	st := s.loadDayState(ctx, charID)
	skipNum := intFromMap(st, "skipNum", 0)
	if skipNum <= 0 {
		return s.buildMazeWire(st), false
	}
	st["skipNum"] = skipNum - 1
	curIdx := intFromMap(st, "currentIndex", 0)
	if curIdx < MazeTotalCells {
		st["currentIndex"] = curIdx + 1
	}
	s.saveState(ctx, charID, st)
	return s.buildMazeWire(st), true
}

func (s *Service) AnswerQuestion(ctx context.Context, charID int64, answerNum, rightNum int) *domainchar.Character {
	if answerNum <= 0 || s.charRepo == nil || charID <= 0 {
		return nil
	}
	st := s.loadDayState(ctx, charID)
	if !boolFromMap(st, "inMaze") || !boolFromMap(st, "questionPending") {
		return nil
	}
	st["questionPending"] = false
	s.saveState(ctx, charID, st)
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil
	}
	expectedRight := intFromMap(st, "questionAnswer", 0)
	if expectedRight <= 0 || rightNum != expectedRight {
		return char
	}
	_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, 3000)
	char.GainExperience(5000)
	_ = s.charRepo.Update(ctx, char)
	return char
}

func (s *Service) buildMazeWire(st map[string]interface{}) map[string]interface{} {
	curIdx := intFromMap(st, "currentIndex", 0)
	out := map[string]interface{}{
		"actNum":       intFromMap(st, "actNum", MazeDefaultAct),
		"skipNum":      intFromMap(st, "skipNum", 3),
		"recoverNum":   intFromMap(st, "recoverNum", 3),
		"currentIndex": curIdx,
		"mazeBuff":     mapFromState(st, "mazeBuff"),
	}
	for i := 0; i < MazeTotalCells; i++ {
		out[strconv.Itoa(i)] = i <= curIdx
	}
	return out
}

func (s *Service) loadDayState(ctx context.Context, charID int64) map[string]interface{} {
	today := gametime.DayKey(s.nowFn())
	out := map[string]interface{}{
		"day":            today,
		"level":          1,
		"refreshNumFree": MazeFreeRefresh,
		"enterNumRemain": MazeDailyEnters,
		"actNum":         MazeDefaultAct,
		"skipNum":        3,
		"recoverNum":     3,
		"currentIndex":   0,
	}
	if s.featureRepo == nil || charID <= 0 {
		return out
	}
	list, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return out
	}
	for _, st := range list {
		if st != nil && st.FeatureKey == domainfeature.FeatureMaze {
			if savedDay, _ := st.State["day"].(string); savedDay == today {
				for k, v := range st.State {
					out[k] = v
				}
			}
			break
		}
	}
	return out
}

func (s *Service) saveState(ctx context.Context, charID int64, st map[string]interface{}) {
	if s.featureRepo == nil || charID <= 0 {
		return
	}
	_ = s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureMaze,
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

func mapFromState(m map[string]interface{}, key string) map[string]interface{} {
	if m != nil {
		if sub, ok := m[key].(map[string]interface{}); ok && sub != nil {
			return sub
		}
	}
	return map[string]interface{}{}
}

func boolFromMap(m map[string]interface{}, key string) bool {
	if m == nil {
		return false
	}
	switch v := m[key].(type) {
	case bool:
		return v
	case int:
		return v != 0
	case float64:
		return v != 0
	case string:
		return v == "true" || v == "1"
	}
	return false
}
