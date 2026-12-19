// Application service for Flop Pass (mch5 card-flip boss challenge: 6 RPCs).
package floppass

import (
	"context"
	"math/rand"
	"strconv"
	"sync"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type RankStore interface {
	UpsertFlopPassRanking(ctx context.Context, seasonKey string, charID int64, charName string, clearCount int) error
	ClaimFlopPassRankAward(ctx context.Context, seasonKey string, charID int64) (bool, int, error)
}

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type FlopPassRankEntry struct {
	Rank        int
	CharacterID int64
	CharName    string
	ClearCount  int
}

type RankLister interface {
	ListFlopPassRanks(ctx context.Context, seasonKey string, limit int) ([]FlopPassRankEntry, error)
}

type Service struct {
	featureRepo domainfeature.Repository
	charRepo    CharacterStore
	rankRepo    RankStore
	rankLister  RankLister
	items       ItemGranter
	logger      *zap.Logger
	nowFn       func() time.Time
	rngMu       sync.Mutex
	rng         *rand.Rand
	memMu       sync.Mutex
	memStates   map[int64]map[string]interface{}
}

func NewService(featureRepo domainfeature.Repository, charRepo CharacterStore, rankRepo RankStore, items ItemGranter, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		featureRepo: featureRepo,
		charRepo:    charRepo,
		rankRepo:    rankRepo,
		items:       items,
		logger:      logger,
		nowFn:       gametime.Now,
		rng:         rand.New(rand.NewSource(time.Now().UnixNano())),
		memStates:   make(map[int64]map[string]interface{}),
	}
}

func (s *Service) SetRankLister(l RankLister) {
	s.rankLister = l
}

func (s *Service) GetRankings(ctx context.Context, charID int64) ([]map[string]interface{}, int) {
	out := make([]map[string]interface{}, 0)
	myRank := -1
	if s.rankLister == nil {
		return out, myRank
	}
	rows, err := s.rankLister.ListFlopPassRanks(ctx, s.seasonKey(), 50)
	if err != nil {
		return out, myRank
	}
	for i, r := range rows {
		rankPos := r.Rank
		if rankPos <= 0 {
			rankPos = i + 1
		}
		if r.CharacterID == charID {
			myRank = rankPos
		}
		out = append(out, map[string]interface{}{
			"rank":       rankPos,
			"cid":        r.CharacterID,
			"name":       r.CharName,
			"clearCount": r.ClearCount,
		})
	}
	return out, myRank
}

func (s *Service) seasonKey() string {
	ict := gametime.InICT(s.nowFn())
	y, w := ict.ISOWeek()
	return strconv.Itoa(y*100 + w)
}

func (s *Service) randInt(n int) int {
	if n <= 1 {
		return 0
	}
	s.rngMu.Lock()
	defer s.rngMu.Unlock()
	return s.rng.Intn(n)
}

func (s *Service) defaultConf() map[string]interface{} {
	now := gametime.InICT(s.nowFn())
	start := now.Add(-24 * time.Hour).UnixMilli()
	end := now.Add(7 * 24 * time.Hour).UnixMilli()
	pi := map[string]interface{}{}
	for stg := 1; stg <= 9; stg++ {
		itemMap := map[string]interface{}{}
		for idx := 0; idx < 3; idx++ {
			itemMap[strconv.Itoa(idx)] = map[string]interface{}{
				"iid": 4724 + idx + stg,
				"n":   stg,
			}
		}
		pi[strconv.Itoa(stg)] = itemMap
	}
	ri := map[string]interface{}{
		"11": map[string]interface{}{"0": map[string]interface{}{"iid": 4753, "n": 10}},
		"12": map[string]interface{}{"0": map[string]interface{}{"iid": 4753, "n": 6}},
		"13": map[string]interface{}{"0": map[string]interface{}{"iid": 4753, "n": 4}},
	}
	return map[string]interface{}{
		"v":     s.seasonKey(),
		"pr":    10,
		"r":     15,
		"rb":    20,
		"start": start,
		"end":   end,
		"db": map[string]interface{}{
			"1": map[string]interface{}{"s": 2, "p": 20},
			"2": map[string]interface{}{"s": 5, "p": 40},
			"3": map[string]interface{}{"s": 7, "p": 60},
		},
		"pi": pi,
		"ri": ri,
	}
}

func (s *Service) loadState(ctx context.Context, charID int64) map[string]interface{} {
	var state map[string]interface{}
	if s.featureRepo != nil && charID > 0 {
		states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
		if err == nil {
			for _, fs := range states {
				if fs != nil && fs.FeatureKey == domainfeature.FeatureFlopPass && fs.State != nil {
					state = fs.State
					break
				}
			}
		}
	}
	if state == nil {
		s.memMu.Lock()
		state = s.memStates[charID]
		s.memMu.Unlock()
	}
	if state == nil || state["v"] != s.seasonKey() {
		ii := map[string]interface{}{}
		for i := 1; i <= 9; i++ {
			ii[strconv.Itoa(i)] = 0
		}
		state = map[string]interface{}{
			"v":     s.seasonKey(),
			"p":     0,
			"award": false,
			"ci": map[string]interface{}{
				"i":   1,
				"db":  0,
				"dbd": map[string]interface{}{},
				"s":   true,
			},
			"ii": ii,
		}
	}
	return state
}

func (s *Service) saveState(ctx context.Context, charID int64, st map[string]interface{}) {
	if st == nil || charID <= 0 {
		return
	}
	if s.featureRepo != nil {
		_ = s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
			CharacterID: charID,
			FeatureKey:  domainfeature.FeatureFlopPass,
			State:       st,
		})
		return
	}
	s.memMu.Lock()
	s.memStates[charID] = st
	s.memMu.Unlock()
}

func (s *Service) deductGold(ctx context.Context, charID int64, cost int64) (*domainchar.Character, bool) {
	if cost <= 0 || s.charRepo == nil || charID <= 0 {
		return nil, true
	}
	c, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || c == nil {
		return nil, false
	}
	if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
		return c, false
	}
	if err := s.charRepo.Update(ctx, c); err != nil {
		return c, false
	}
	return c, true
}

func (s *Service) GetConf(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"conf": s.defaultConf(),
		"ci":   st,
		"v":    s.seasonKey(),
	}
}

func (s *Service) FlopCard(ctx context.Context, charID int64, cardPos int) (*domainchar.Character, map[string]interface{}, int, int, bool) {
	if cardPos < 1 || cardPos > 9 {
		return nil, nil, cardPos, 0, false
	}
	st := s.loadState(ctx, charID)
	ci := asMap(st, "ci")
	dbd := asMap(ci, "dbd")
	posKey := strconv.Itoa(cardPos)
	if dbd[posKey] != nil {
		return nil, st, cardPos, 0, false
	}
	char, paid := s.deductGold(ctx, charID, 10)
	if !paid {
		return char, st, cardPos, 0, false
	}

	stage := asInt(ci["i"], 1)
	bossCount := stage - 1 - asInt(ci["db"], 0)
	if bossCount < 0 {
		bossCount = 0
	}
	if bossCount > 8 {
		bossCount = 8
	}
	remainingSlots := 9 - len(dbd)
	if remainingSlots < 1 {
		remainingSlots = 1
	}
	isBoss := bossCount > 0 && s.randInt(remainingSlots) < bossCount
	isPassed := !isBoss
	ci["s"] = isPassed
	if isPassed {
		nextStage := stage + 1
		if nextStage > 9 {
			nextStage = 1
			p := asInt(st["p"], 0) + 1
			st["p"] = p
			if s.rankRepo != nil && charID > 0 {
				name := ""
				if char != nil {
					name = char.Name
				}
				_ = s.rankRepo.UpsertFlopPassRanking(ctx, s.seasonKey(), charID, name, p)
			}
		}
		ci["i"] = nextStage
		ci["db"] = 0
		ci["dbd"] = map[string]interface{}{}
		if s.items != nil && charID > 0 {
			_ = s.items.GrantItem(ctx, charID, 4724+stage, stage)
		}
	} else {
		dbd[posKey] = false
	}
	s.saveState(ctx, charID, st)
	return char, st, cardPos, bossCount, true
}

func (s *Service) DelBoss(ctx context.Context, charID int64) (*domainchar.Character, int, map[string]interface{}, bool) {
	st := s.loadState(ctx, charID)
	ci := asMap(st, "ci")
	stage := asInt(ci["i"], 1)
	db := asInt(ci["db"], 0)
	if stage <= 1 || db >= 3 || (stage-1) <= db {
		return nil, db, asMap(ci, "dbd"), false
	}
	price := int64((db + 1) * 20)
	char, paid := s.deductGold(ctx, charID, price)
	if !paid {
		return char, db, asMap(ci, "dbd"), false
	}
	dbd := asMap(ci, "dbd")
	for pos := 1; pos <= 9; pos++ {
		k := strconv.Itoa(pos)
		if dbd[k] == nil {
			dbd[k] = true
			break
		}
	}
	db++
	ci["db"] = db
	s.saveState(ctx, charID, st)
	return char, db, dbd, true
}

func (s *Service) Reborn(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	char, paid := s.deductGold(ctx, charID, 20)
	st := s.loadState(ctx, charID)
	if !paid {
		return char, st
	}
	ci := asMap(st, "ci")
	ci["s"] = true
	ci["db"] = 0
	ci["dbd"] = map[string]interface{}{}
	s.saveState(ctx, charID, st)
	return char, st
}

func (s *Service) FreshMilestoneItems(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	char, paid := s.deductGold(ctx, charID, 15)
	st := s.loadState(ctx, charID)
	if !paid {
		return char, st
	}
	ii := asMap(st, "ii")
	for k := 1; k <= 9; k++ {
		ii[strconv.Itoa(k)] = (asInt(ii[strconv.Itoa(k)], 0) + 1) % 3
	}
	s.saveState(ctx, charID, st)
	return char, st
}

func (s *Service) TakeRankAward(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	if s.rankRepo == nil || charID <= 0 {
		return nil, false
	}
	claimed, rankPos, err := s.rankRepo.ClaimFlopPassRankAward(ctx, s.seasonKey(), charID)
	if err != nil || !claimed {
		return nil, false
	}
	qty := 4
	if rankPos == 1 {
		qty = 10
	} else if rankPos <= 3 {
		qty = 6
	}
	if s.items != nil {
		_ = s.items.GrantItem(ctx, charID, 4753, qty)
	}
	st := s.loadState(ctx, charID)
	st["award"] = true
	s.saveState(ctx, charID, st)
	return nil, true
}

func asMap(m map[string]interface{}, key string) map[string]interface{} {
	if m == nil {
		return map[string]interface{}{}
	}
	if sub, ok := m[key].(map[string]interface{}); ok && sub != nil {
		return sub
	}
	sub := map[string]interface{}{}
	m[key] = sub
	return sub
}

func asInt(v interface{}, def int) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	default:
		return def
	}
}
