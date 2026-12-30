// Application service for Bloody Battle (Activity 60, map 110): scoreboard, personal score, and safe relocation.
package bloodybattle

import (
	"context"
	"strconv"
	"sync"
	"time"

	"mcgame-server/internal/domain/activitytime"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	BloodyBattleMapID      = 110
	BloodyBattleSafeX      = 2724
	BloodyBattleSafeY      = 2222
	BloodyBattleReturnMap  = 9
	BloodyBattleReturnX    = 1200
	BloodyBattleReturnY    = 900
	BloodyBattleTotalCreep = 56
)

type Repository interface {
	UpsertBloodyBattleScore(ctx context.Context, sessionDate time.Time, entry domaincombat.BloodyBattleEntry) (int64, error)
	ListBloodyBattleRanks(ctx context.Context, sessionDate time.Time, limit int) ([]domaincombat.BloodyBattleEntry, error)
	GetBloodyBattleScore(ctx context.Context, sessionDate time.Time, charID int64) (int64, error)
}

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error
}

type Broadcaster interface {
	BroadcastToAll(method string, data interface{})
}

type MailSender interface {
	SendSystemMail(ctx context.Context, recipientID int64, title, content string, money int64, gold int, attachments []domainmail.Attachment) (*domainmail.Mail, error)
}

type Service struct {
	repo           Repository
	charRepo       CharacterStore
	broadcaster    Broadcaster
	mailSender     MailSender
	strictWindowFn func() bool
	logger         *zap.Logger
	mu             sync.RWMutex
	scores         map[int64]*domaincombat.BloodyBattleEntry
	active         bool
	progressDate   string
	lastStartDate  string
	lastEndDate    string
	nowFn          func() time.Time
}

func NewService(repo Repository, charRepo CharacterStore, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		repo:     repo,
		charRepo: charRepo,
		logger:   logger,
		scores:   make(map[int64]*domaincombat.BloodyBattleEntry),
		nowFn:    gametime.Now,
	}
}

func (s *Service) SetBroadcaster(b Broadcaster) {
	s.mu.Lock()
	s.broadcaster = b
	s.mu.Unlock()
}

func (s *Service) SetMailSender(m MailSender) {
	s.mu.Lock()
	s.mailSender = m
	s.mu.Unlock()
}

func (s *Service) SetStrictWindowProvider(fn func() bool) {
	s.mu.Lock()
	s.strictWindowFn = fn
	s.mu.Unlock()
}

func (s *Service) IsActive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.active
}

func (s *Service) StartEvent(_ context.Context) {
	s.logger.Info("bloody battle opened")
	today := gametime.DayKey(s.nowFn())
	s.mu.Lock()
	s.scores = make(map[int64]*domaincombat.BloodyBattleEntry)
	s.progressDate = today
	s.active = true
	s.lastStartDate = today
	b := s.broadcaster
	s.mu.Unlock()
	if b != nil {
		b.BroadcastToAll("onSystemMidMsg", "Bloody Battle has started! Enter map 110 via Activity 60.")
	}
}

func (s *Service) EndEvent(ctx context.Context) {
	s.logger.Info("bloody battle closed")
	today := gametime.DayKey(s.nowFn())
	s.mu.Lock()
	wasActive := s.active
	s.active = false
	s.lastEndDate = today
	b := s.broadcaster
	ms := s.mailSender
	s.mu.Unlock()
	if wasActive && ms != nil {
		ranks := s.listRanks(ctx, 20)
		for i, r := range ranks {
			if r.CharacterID <= 0 {
				continue
			}
			rankPos := i + 1
			silver := int64(30000)
			itemID := 4724
			qty := 2
			if rankPos == 1 {
				silver = 100000
				itemID = 4753
				qty = 3
			} else if rankPos <= 3 {
				silver = 60000
				itemID = 4753
				qty = 2
			}
			_, err := ms.SendSystemMail(
				ctx,
				r.CharacterID,
				"Phần thưởng Huyết Chiến",
				"Chúc mừng bạn đã đạt hạng trong hoạt động Huyết Chiến hôm nay!",
				silver,
				0,
				[]domainmail.Attachment{{TemplateID: itemID, StackCount: qty, IsBound: true}},
			)
			if err != nil {
				s.logger.Error("bloody battle reward not mailed", zap.Int64("char_id", r.CharacterID), zap.Int("rank", rankPos), zap.Int64("silver", silver), zap.Int("item_id", itemID), zap.Int("qty", qty), zap.Error(err))
			}
		}
	}
	if wasActive && b != nil {
		b.BroadcastToAll("onSystemMidMsg", "Bloody Battle has ended.")
	}
}

func (s *Service) Tick(ctx context.Context, now time.Time) {
	today := gametime.DayKey(now)
	inWindow := activitytime.Open(activitytime.BloodyBattle, now)

	s.mu.RLock()
	active := s.active
	lastStart := s.lastStartDate
	lastEnd := s.lastEndDate
	s.mu.RUnlock()

	if inWindow && !active && lastStart != today && lastEnd != today {
		s.StartEvent(ctx)
		return
	}
	if active && !inWindow {
		s.EndEvent(ctx)
	}
}

func (s *Service) currentPhaseState(now time.Time) int {
	if !activitytime.Enabled(activitytime.BloodyBattle) {
		return 1
	}
	start, end := activitytime.Today(activitytime.BloodyBattle, now)
	switch {
	case now.Before(start.Add(-gatherLead)) || !now.Before(end.Add(resultSpan)):
		return 1
	case now.Before(start):
		return 2
	case now.Before(end.Add(-finalSpan)):
		return 3
	case now.Before(end):
		return 4
	}
	return 5
}

func (s *Service) OnMap110BattleEnd(ctx context.Context, winnerCharIDs []int64, isPVP bool) {
	s.mu.RLock()
	active := s.active
	s.mu.RUnlock()
	if !active || len(winnerCharIDs) == 0 {
		return
	}
	scoreDelta := int64(10)
	expDelta := int64(200)
	kills := 0
	if isPVP {
		scoreDelta = 30
		expDelta = 500
		kills = 1
	}
	for _, cid := range winnerCharIDs {
		if cid <= 0 {
			continue
		}
		name := ""
		if s.charRepo != nil {
			if ch, err := s.charRepo.FindByID(ctx, cid); err == nil && ch != nil {
				name = ch.Name
			}
		}
		s.AddScore(ctx, cid, name, scoreDelta, kills, 0, expDelta)
	}
}

func (s *Service) AddScore(ctx context.Context, charID int64, charName string, scoreDelta int64, kills, assists int, expDelta int64) int64 {
	today := s.todayDate()
	if s.repo != nil {
		if total, err := s.repo.UpsertBloodyBattleScore(ctx, today, domaincombat.BloodyBattleEntry{
			SessionDate: today,
			CharacterID: charID,
			CharName:    charName,
			Score:       scoreDelta,
			Kills:       kills,
			Assists:     assists,
			ExpEarned:   expDelta,
		}); err == nil {
			return total
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.scores[charID]
	if cur == nil {
		cur = &domaincombat.BloodyBattleEntry{SessionDate: today, CharacterID: charID, CharName: charName}
		s.scores[charID] = cur
	}
	cur.Score += scoreDelta
	cur.Kills += kills
	cur.Assists += assists
	cur.ExpEarned += expDelta
	return cur.Score
}

const (
	gatherLead = 10 * time.Minute
	finalSpan  = 5 * time.Minute
	resultSpan = 10 * time.Minute
)

func secondsUntilNextBBPhase(now time.Time) int {
	start, end := activitytime.Today(activitytime.BloodyBattle, now)
	gather := start.Add(-gatherLead)
	for _, next := range []time.Time{gather, start, end.Add(-finalSpan), end} {
		if now.Before(next) {
			return int(next.Sub(now).Seconds())
		}
	}
	return int(gather.AddDate(0, 0, 1).Sub(now).Seconds())
}

func (s *Service) GetInfo(ctx context.Context) map[string]interface{} {
	ranks := s.listRanks(ctx, 20)
	wireRanks := make([]map[string]interface{}, 0, len(ranks))
	for i, r := range ranks {
		wireRanks = append(wireRanks, map[string]interface{}{
			"cid":   strconv.FormatInt(r.CharacterID, 10),
			"name":  r.CharName,
			"score": r.Score,
			"rank":  i + 1,
			"exp":   r.ExpEarned,
		})
	}
	now := s.nowFn()
	return map[string]interface{}{
		"state":      s.currentPhaseState(now),
		"rank":       wireRanks,
		"lastTime":   secondsUntilNextBBPhase(now),
		"curHp":      1000000,
		"lastCreNum": BloodyBattleTotalCreep,
	}
}

func (s *Service) GetPersonalScore(ctx context.Context, charID int64) int64 {
	if charID <= 0 {
		return 0
	}
	if s.repo != nil {
		if sc, err := s.repo.GetBloodyBattleScore(ctx, s.todayDate(), charID); err == nil {
			return sc
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if cur := s.scores[charID]; cur != nil {
		return cur.Score
	}
	return 0
}

func (s *Service) EnterArena(ctx context.Context, charID int64) bool {
	s.mu.RLock()
	strict := s.strictWindowFn != nil && s.strictWindowFn()
	active := s.active
	s.mu.RUnlock()
	if !active && (strict || !activitytime.Enabled(activitytime.BloodyBattle)) {
		return false
	}
	if s.charRepo == nil || charID <= 0 {
		return true
	}
	_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{
		MapID:     BloodyBattleMapID,
		X:         BloodyBattleSafeX,
		Y:         BloodyBattleSafeY,
		Direction: 0,
	})
	return true
}

func (s *Service) MoveToSafeSpot(ctx context.Context, charID int64) {
	if s.charRepo == nil || charID <= 0 {
		return
	}
	_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{
		MapID:     BloodyBattleMapID,
		X:         BloodyBattleSafeX,
		Y:         BloodyBattleSafeY,
		Direction: 0,
	})
}

func (s *Service) LeaveToCity(ctx context.Context, charID int64) {
	if s.charRepo == nil || charID <= 0 {
		return
	}
	_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{
		MapID:     BloodyBattleReturnMap,
		X:         BloodyBattleReturnX,
		Y:         BloodyBattleReturnY,
		Direction: 0,
	})
}

func (s *Service) listRanks(ctx context.Context, limit int) []domaincombat.BloodyBattleEntry {
	if s.repo != nil {
		if rows, err := s.repo.ListBloodyBattleRanks(ctx, s.todayDate(), limit); err == nil {
			return rows
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domaincombat.BloodyBattleEntry, 0, len(s.scores))
	for _, e := range s.scores {
		out = append(out, *e)
	}
	return out
}

func (s *Service) todayDate() time.Time {
	return gametime.StartOfDay(s.nowFn())
}
