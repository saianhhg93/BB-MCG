// Application service for World Boss (Activity 15): inspire buffs, revive, battle damage ticks, rank, and awards.
package worldboss

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	"mcgame-server/internal/application/rewards"
	"mcgame-server/internal/domain/activitytime"
	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	WorldBossMaxHP          = int64(800000000)
	WorldBossReliveGold     = 10
	WorldBossInspireGold    = 2
	WorldBossInspireSilver  = 250000
	WorldBossMaxStrongLv    = 5
	WorldBossSafeMapID      = 9
	WorldBossSafeX          = 1200
	WorldBossSafeY          = 900
	WorldBossMapID          = 2015
	WorldBossMapX           = 1460
	WorldBossMapY           = 220
	WorldBossMinLevel       = 50
	WorldBossDefaultLeftSec = 1800
)

var (
	worldBossStrongBuffIDs = [5]int{2435, 2436, 2437, 2438, 2439}
	worldBossSilverRates   = [5]int{100, 85, 65, 45, 25}
	ErrNotFound            = errors.New("worldboss: not found")
	ErrInvalidInput        = errors.New("worldboss: invalid input")
	ErrInsufficientGold    = errors.New("worldboss: insufficient gold")
	ErrInsufficientMoney   = errors.New("worldboss: insufficient money")
	ErrLevelTooLow         = errors.New("worldboss: level below 50")
)

type Repository interface {
	UpsertWorldBossProgress(ctx context.Context, eventDate time.Time, entry domaincombat.WorldBossProgress) (*domaincombat.WorldBossProgress, error)
	ListWorldBossRanks(ctx context.Context, eventDate time.Time, limit int) ([]domaincombat.WorldBossProgress, error)
	ReleaseWorldBossAward(ctx context.Context, eventDate time.Time, charID int64) error
}

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type BuffApplier interface {
	CoverLongBuff(ctx context.Context, characterID int64, bid int, req appbuff.AddRequest) ([]int64, *domainbuff.Buff, error)
	BuildLongBuffPayload(b *domainbuff.Buff) map[string]interface{}
}

type RateProvider interface {
	WorldBossSilverRates() [5]int
}

type Broadcaster interface {
	BroadcastToAll(method string, data interface{})
}

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type WorldBossAwardItem struct {
	ItemID int
	Qty    int
}

type Service struct {
	repo           Repository
	charRepo       CharacterStore
	buffSvc        BuffApplier
	rateProvider   RateProvider
	itemGranter    ItemGranter
	strictWindowFn func() bool
	broadcaster    Broadcaster
	logger         *zap.Logger
	mu             sync.RWMutex
	charLocks      sync.Map
	bossHP         int64
	progressDate   string
	active         bool
	lastHitName    string
	lastStartDate  string
	lastEndDate    string
	progress       map[int64]*domaincombat.WorldBossProgress
	nowFn          func() time.Time
	rngFn          func(n int) int
}

func NewService(repo Repository, charRepo CharacterStore, buffSvc BuffApplier, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		repo:     repo,
		charRepo: charRepo,
		buffSvc:  buffSvc,
		logger:   logger,
		bossHP:   WorldBossMaxHP,
		progress: make(map[int64]*domaincombat.WorldBossProgress),
		nowFn:    gametime.Now,
		rngFn:    rand.Intn,
	}
}

func (s *Service) SetRateProvider(p RateProvider) {
	s.rateProvider = p
}

func (s *Service) SetItemGranter(g ItemGranter) {
	s.itemGranter = g
}

func (s *Service) SetStrictWindowProvider(fn func() bool) {
	s.strictWindowFn = fn
}

func (s *Service) isWindowOpen(now time.Time) bool {
	if s.IsActive() {
		return true
	}
	if s.strictWindowFn == nil || !s.strictWindowFn() {
		return activitytime.Enabled(activitytime.WorldBoss)
	}
	return activitytime.Open(activitytime.WorldBoss, now)
}

func (s *Service) SetBroadcaster(b Broadcaster) {
	s.mu.Lock()
	s.broadcaster = b
	s.mu.Unlock()
}

func (s *Service) EnterMap(ctx context.Context, charID int64) (int, *domaincombat.WorldBossProgress, int64, []domaincombat.WorldBossProgress, int, error) {
	if !s.isWindowOpen(s.nowFn()) {
		return 0, nil, 0, nil, 0, ErrInvalidInput
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return 0, nil, 0, nil, 0, err
	}
	if char.Level < WorldBossMinLevel {
		return 0, nil, 0, nil, 0, ErrLevelTooLow
	}

	cur := s.getEntry(ctx, charID)
	if cur.CharName == "" {
		cur.CharName = char.Name
	}
	if cur.ClassID <= 0 {
		cur.ClassID = char.ClassID
	}

	s.mu.Lock()
	s.ensureCurrentDateLocked()
	if _, exists := s.progress[charID]; !exists {
		cp := cur
		s.progress[charID] = &cp
	}
	hpNow := s.bossHP
	active := s.active
	s.mu.Unlock()

	leftSec := WorldBossDefaultLeftSec
	if active {
		now := s.nowFn()
		_, endAt := activitytime.Today(activitytime.WorldBoss, now)
		rem := int(endAt.Sub(now).Seconds())
		if rem < 60 {
			rem = 60
		}
		leftSec = rem
	}

	ranks := s.ListRanks(ctx, 20)
	return leftSec, &cur, hpNow, ranks, char.ClassID, nil
}

func (s *Service) SetAutoBattle(ctx context.Context, charID int64, enabled bool) (*domaincombat.WorldBossProgress, error) {
	return s.upsertDelta(ctx, charID, 0, 0, enabled, false)
}

func (s *Service) BattleCheck(ctx context.Context, charID int64) (int64, *domaincombat.WorldBossProgress, []domaincombat.WorldBossProgress, error) {
	if !s.isWindowOpen(s.nowFn()) {
		return 0, nil, nil, ErrInvalidInput
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return 0, nil, nil, err
	}
	baseDmg := int64(5000 + char.Level*250)
	cur := s.getEntry(ctx, charID)
	mult := 100 + cur.StrongLevel*20
	dmg := baseDmg * int64(mult) / 100

	killed := false
	s.mu.Lock()
	if s.bossHP <= 0 {
		s.bossHP = WorldBossMaxHP
	}
	if s.bossHP <= dmg {
		s.bossHP = 0
		s.lastHitName = char.Name
		killed = true
	} else {
		s.bossHP -= dmg
	}
	hpNow := s.bossHP
	s.mu.Unlock()

	updated, err := s.upsertDelta(ctx, charID, dmg, cur.StrongLevel, cur.AutoBattle, false)
	if err != nil {
		return hpNow, nil, nil, err
	}
	ranks := s.ListRanks(ctx, 20)
	if killed {
		s.EndEvent(ctx)
	}
	return hpNow, updated, ranks, nil
}

func (s *Service) ReliveNow(ctx context.Context, charID int64) (*domainchar.Character, int64, *domaincombat.WorldBossProgress, []domaincombat.WorldBossProgress, error) {
	if s.charRepo == nil {
		return nil, 0, nil, nil, ErrInsufficientGold
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, 0, nil, nil, err
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, int64(WorldBossReliveGold)); err != nil {
		return nil, 0, nil, nil, ErrInsufficientGold
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, 0, nil, nil, err
	}
	hpNow, updated, ranks, err := s.BattleCheck(ctx, charID)
	return char, hpNow, updated, ranks, err
}

func (s *Service) lockChar(charID int64) func() {
	muAny, _ := s.charLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := muAny.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) StrongBattle(ctx context.Context, charID int64, inspireType int) (*domainchar.Character, int, bool, []int64, *domainbuff.Buff, error) {
	if s.charRepo == nil || (inspireType != 1 && inspireType != 2) {
		return nil, 0, false, nil, nil, ErrInvalidInput
	}
	unlock := s.lockChar(charID)
	defer unlock()
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, 0, false, nil, nil, err
	}
	cur := s.getEntry(ctx, charID)
	if cur.StrongLevel >= WorldBossMaxStrongLv {
		return char, cur.StrongLevel, false, nil, nil, nil
	}

	success := false
	if inspireType == 1 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, int64(WorldBossInspireGold)); err != nil {
			return nil, cur.StrongLevel, false, nil, nil, ErrInsufficientGold
		}
		success = true
	} else {
		if !deductSilverAuto(char, int64(WorldBossInspireSilver)) {
			return nil, cur.StrongLevel, false, nil, nil, ErrInsufficientMoney
		}
		silverRates := worldBossSilverRates
		if s.rateProvider != nil {
			silverRates = s.rateProvider.WorldBossSilverRates()
		}
		rate := silverRates[cur.StrongLevel]
		success = s.rngFn(100) < rate
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, cur.StrongLevel, false, nil, nil, err
	}

	newLv := cur.StrongLevel
	var removedIDs []int64
	var appliedBuff *domainbuff.Buff
	if success && newLv < WorldBossMaxStrongLv {
		newLv++
		_, _ = s.upsertDelta(ctx, charID, 0, newLv, cur.AutoBattle, false)
		if s.buffSvc != nil && newLv >= 1 && newLv <= len(worldBossStrongBuffIDs) {
			bid := worldBossStrongBuffIDs[newLv-1]
			removedIDs, appliedBuff, _ = s.buffSvc.CoverLongBuff(ctx, charID, bid, appbuff.AddRequest{
				BuffID:   bid,
				BuffType: domainbuff.TypePermanent,
				Source:   "worldboss_inspire",
				Duration: 2 * time.Hour,
			})
		}
	}
	return char, newLv, success, removedIDs, appliedBuff, nil
}

func BuildAwardItems(globalRank, classRank int) []WorldBossAwardItem {
	items := make([]WorldBossAwardItem, 0, 3)
	switch globalRank {
	case 0:
		items = append(items, WorldBossAwardItem{ItemID: 4753, Qty: 3})
	case 1:
		items = append(items, WorldBossAwardItem{ItemID: 4753, Qty: 2})
	case 2:
		items = append(items, WorldBossAwardItem{ItemID: 4726, Qty: 2})
	default:
		items = append(items, WorldBossAwardItem{ItemID: 4724, Qty: 1})
	}
	if classRank == 0 {
		items = append(items, WorldBossAwardItem{ItemID: 4725, Qty: 1})
	}
	return items
}

func worldBossAwardDTOs(items []WorldBossAwardItem) []interface{} {
	out := make([]interface{}, 0, len(items))
	for _, it := range items {
		out = append(out, map[string]interface{}{
			"itemId":   it.ItemID,
			"itemType": 29,
			"stackNum": it.Qty,
			"quality":  4,
		})
	}
	return out
}

func (s *Service) TakeAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}, error) {
	unlock := s.lockChar(charID)
	defer unlock()
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	cur := s.getEntry(ctx, charID)
	ranks := s.ListRanks(ctx, 50)
	globalRank, classRank := -1, -1
	classIdx := 0
	for i, r := range ranks {
		if r.ClassID == char.ClassID {
			if r.CharacterID == charID && classRank < 0 {
				classRank = classIdx
			}
			classIdx++
		}
		if r.CharacterID == charID && globalRank < 0 {
			globalRank = i
		}
	}

	awardItems := BuildAwardItems(globalRank, classRank)
	awardDTO := worldBossAwardDTOs(awardItems)
	if cur.AwardClaimed {
		res := map[string]interface{}{
			"rank1":    globalRank + 1,
			"rank2":    classRank + 1,
			"hurt":     cur.Damage,
			"money":    0,
			"exp":      0,
			"luckyNum": 0,
			"name":     char.Name,
			"award":    []interface{}{},
		}
		return char, res, nil
	}

	silver := int(10000 + cur.Damage/10)
	if silver > 500000 {
		silver = 500000
	}
	expGain := int64(5000 + cur.Damage/20)
	if expGain > 250000 {
		expGain = 250000
	}
	gifts := make([]rewards.Gift, 0, len(awardItems))
	for _, it := range awardItems {
		gifts = append(gifts, rewards.Gift{TemplateID: it.ItemID, Qty: it.Qty})
	}
	err = rewards.Claim(func() error {
		_, markErr := s.upsertDelta(ctx, charID, 0, cur.StrongLevel, cur.AutoBattle, true)
		return markErr
	}, func() error {
		return rewards.Settle(ctx, s.charRepo, char, func(c *domainchar.Character) error {
			c.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, int64(silver))
			c.GainExperience(expGain)
			return nil
		}, func() error { return rewards.Give(ctx, s.itemGranter, charID, gifts...) })
	}, func() error { return s.releaseAward(ctx, charID) })
	if err != nil {
		s.logger.Error("world boss award not paid", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil, err
	}

	res := map[string]interface{}{
		"rank1":    globalRank + 1,
		"rank2":    classRank + 1,
		"hurt":     cur.Damage,
		"money":    silver,
		"exp":      expGain,
		"luckyNum": int((charID % 90) + 10),
		"name":     char.Name,
		"award":    awardDTO,
	}
	return char, res, nil
}

func (s *Service) BuildRankPayloads(ranks []domaincombat.WorldBossProgress, self *domaincombat.WorldBossProgress, selfClass int) (map[string]interface{}, map[string]interface{}, int64) {
	globalList := make([]map[string]interface{}, 0, len(ranks))
	classList := make([]map[string]interface{}, 0, len(ranks))
	myRank := -1
	for _, r := range ranks {
		globalList = append(globalList, map[string]interface{}{"name": r.CharName, "score": r.Damage})
		if r.ClassID == selfClass {
			if self != nil && r.CharacterID == self.CharacterID && myRank < 0 {
				myRank = len(classList)
			}
			classList = append(classList, map[string]interface{}{"name": r.CharName, "score": r.Damage})
		}
	}
	var myScore int64
	if self != nil {
		myScore = self.Damage
	}
	return map[string]interface{}{"globalRank": globalList},
		map[string]interface{}{"classRank": classList, "myRank": myRank},
		myScore
}

func (s *Service) ListRanks(ctx context.Context, limit int) []domaincombat.WorldBossProgress {
	if s.repo != nil {
		if rows, err := s.repo.ListWorldBossRanks(ctx, s.todayDate(), limit); err == nil {
			return rows
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domaincombat.WorldBossProgress, 0, len(s.progress))
	for _, p := range s.progress {
		out = append(out, *p)
	}
	return out
}

func (s *Service) upsertDelta(ctx context.Context, charID, dmgDelta int64, strongLv int, autoBattle, claimed bool) (*domaincombat.WorldBossProgress, error) {
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	today := s.todayDate()
	entry := domaincombat.WorldBossProgress{
		EventDate:    today,
		CharacterID:  charID,
		CharName:     char.Name,
		ClassID:      char.ClassID,
		Damage:       dmgDelta,
		StrongLevel:  strongLv,
		AutoBattle:   autoBattle,
		AwardClaimed: claimed,
	}
	if s.repo != nil {
		saved, err := s.repo.UpsertWorldBossProgress(ctx, today, entry)
		if err == nil && saved != nil {
			s.setLocalEntry(saved)
			return saved, nil
		}
		if err != nil && claimed {
			return nil, err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.progress[charID]
	if cur == nil {
		cur = &domaincombat.WorldBossProgress{EventDate: today, CharacterID: charID, CharName: char.Name, ClassID: char.ClassID}
		s.progress[charID] = cur
	}
	cur.Damage += dmgDelta
	if strongLv > cur.StrongLevel {
		cur.StrongLevel = strongLv
	}
	cur.AutoBattle = autoBattle
	cur.AwardClaimed = cur.AwardClaimed || claimed
	cp := *cur
	return &cp, nil
}

func (s *Service) releaseAward(ctx context.Context, charID int64) error {
	if s.repo != nil {
		if err := s.repo.ReleaseWorldBossAward(ctx, s.todayDate(), charID); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur := s.progress[charID]; cur != nil {
		cur.AwardClaimed = false
	}
	return nil
}

func (s *Service) loadChar(ctx context.Context, charID int64) (*domainchar.Character, error) {
	if s.charRepo == nil {
		return nil, ErrNotFound
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, ErrNotFound
	}
	return char, nil
}

func (s *Service) ensureCurrentDateLocked() string {
	todayStr := gametime.DayKey(s.nowFn())
	if s.progressDate != todayStr {
		s.progress = make(map[int64]*domaincombat.WorldBossProgress)
		s.bossHP = WorldBossMaxHP
		s.progressDate = todayStr
	}
	return todayStr
}

func (s *Service) getEntry(ctx context.Context, charID int64) domaincombat.WorldBossProgress {
	today := s.todayDate()
	todayStr := gametime.DayKey(today)

	s.mu.Lock()
	s.ensureCurrentDateLocked()
	cur, ok := s.progress[charID]
	if ok && cur != nil {
		cp := *cur
		s.mu.Unlock()
		return cp
	}
	s.mu.Unlock()

	if s.repo != nil && charID > 0 {
		if rows, err := s.repo.ListWorldBossRanks(ctx, today, 500); err == nil {
			s.mu.Lock()
			if s.progressDate == todayStr {
				for _, r := range rows {
					if _, exists := s.progress[r.CharacterID]; !exists {
						cp := r
						s.progress[r.CharacterID] = &cp
					}
				}
				if found, exists := s.progress[charID]; exists && found != nil {
					cp := *found
					s.mu.Unlock()
					return cp
				}
			}
			s.mu.Unlock()
		}
	}

	return domaincombat.WorldBossProgress{CharacterID: charID, EventDate: today}
}

func (s *Service) getLocalEntry(charID int64) domaincombat.WorldBossProgress {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureCurrentDateLocked()
	if cur, ok := s.progress[charID]; ok && cur != nil {
		return *cur
	}
	return domaincombat.WorldBossProgress{CharacterID: charID}
}

func (s *Service) setLocalEntry(p *domaincombat.WorldBossProgress) {
	if p == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureCurrentDateLocked()
	cp := *p
	s.progress[p.CharacterID] = &cp
}

func (s *Service) todayDate() time.Time {
	return gametime.StartOfDay(s.nowFn())
}

func deductSilverAuto(c *domainchar.Character, cost int64) bool {
	if c == nil || c.MoneyBind+c.Money < cost {
		return false
	}
	bindUse := cost
	if bindUse > c.MoneyBind {
		bindUse = c.MoneyBind
	}
	if bindUse > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, bindUse); err != nil {
			return false
		}
	}
	rem := cost - bindUse
	if rem > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoney, rem); err != nil {
			return false
		}
	}
	return true
}
