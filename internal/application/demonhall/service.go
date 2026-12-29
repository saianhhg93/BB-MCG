// The one shared hall of Chu Ma Điện: which monsters and chests stand right now, who fights which copy, and what a win changes.
// Entries, chest claims and the fall of the king are stored, so a restart keeps them; the respawn of the monsters is in memory.
package demonhall

import (
	"context"
	"errors"
	"sync"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/demonhall"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	StageKey    = "demon_hall"
	spawnIDBase = 910000000
	chestIDBase = spawnIDBase + 100
	staleAfter  = 30 * time.Second

	NoteGone   = "Mục tiêu này không còn ở đây."
	noteBusy   = "Nhóm khác đang giao chiến với mục tiêu này."
)

var ErrLate = errors.New("the monster no longer counts")

type Entrant struct {
	CharacterID int64
	Team        int
	Left        bool
	ChestOpened bool
}

type Store interface {
	Enter(ctx context.Context, day string, charIDs []int64, maxTeams int) (int, error)
	Cancel(ctx context.Context, day string, charID int64) error
	Leave(ctx context.Context, day string, charID int64) error
	Entrants(ctx context.Context, day string) ([]Entrant, error)
	SaveKingDown(ctx context.Context, day string, at time.Time) error
	KingDownAt(ctx context.Context, day string) (time.Time, error)
	ClaimChest(ctx context.Context, day string, charID int64) (bool, error)
	UnclaimChest(ctx context.Context, day string, charID int64) error
}

type Characters interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type Medals interface {
	AddMedalToBag(ctx context.Context, charID int64, tid, count int) (int, int, error)
}

type Achievements interface {
	AdvanceOne(ctx context.Context, charID, achievementID int64, by int) error
}

type Mailer interface {
	SendSystemMail(ctx context.Context, recipientID int64, title, content string, money int64, gold int, attachments []domainmail.Attachment) (*domainmail.Mail, error)
}

type Deps struct {
	Store        Store
	Chars        Characters
	Items        *appitem.Service
	Medals       Medals
	Achievements Achievements
	Mail         Mailer
	Creatures    dungeonrun.CreatureSource
	Now          func() time.Time
	Roll         func(n int) int
	Logger       *zap.Logger
}

type Spawn struct {
	ID    int
	NPCID int
	X, Y  int
}

type copyState struct {
	busy      bool
	since     time.Time
	fighters  []int64
	downUntil time.Time
}

type Service struct {
	Deps
	mu       sync.Mutex
	key      string
	kingDown time.Time
	unsaved  bool
	copies   []copyState
	opened   map[int]bool
}

func (s *Service) Sync(ctx context.Context) error {
	day := domain.DayAt(s.Now())
	s.mu.Lock()
	key, down, unsaved := s.key, s.kingDown, s.unsaved
	s.mu.Unlock()
	if key == day.Key() {
		if unsaved {
			return s.saveKing(ctx, key, down)
		}
		return nil
	}
	if unsaved {
		if err := s.saveKing(ctx, key, down); err != nil {
			s.Logger.Error("demon hall king of the past day not saved", zap.String("day", key), zap.Error(err))
		}
	}
	at, err := s.Store.KingDownAt(ctx, day.Key())
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.key != day.Key() {
		s.key, s.kingDown, s.unsaved = day.Key(), at, false
		s.copies, s.opened = make([]copyState, len(posts)), map[int]bool{}
	}
	return nil
}

func (s *Service) saveKing(ctx context.Context, key string, at time.Time) error {
	if err := s.Store.SaveKingDown(ctx, key, at); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.key == key {
		s.unsaved = false
	}
	return nil
}

func (s *Service) today() (domain.Day, time.Time, bool) {
	now := s.Now()
	day := domain.DayAt(now)
	return day, now, s.key == day.Key()
}

func (s *Service) Open() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	day, now, ready := s.today()
	return ready && day.Open(now, s.kingDown)
}

func (s *Service) Ambushing() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	day, now, ready := s.today()
	return ready && s.kingDown.IsZero() && day.Ambushing(now)
}

func (s *Service) standing(slot int, day domain.Day, now time.Time) bool {
	if slot < 0 || slot >= len(posts) || slot >= len(s.copies) || !s.kingDown.IsZero() {
		return false
	}
	p := posts[slot]
	return !now.Before(day.Start.Add(p.from)) && now.Before(day.Start.Add(p.to)) && !now.Before(s.copies[slot].downUntil)
}

func (s *Service) Spawns() []Spawn {
	s.mu.Lock()
	defer s.mu.Unlock()
	day, now, ready := s.today()
	if !ready {
		return nil
	}
	var out []Spawn
	for slot, p := range posts {
		if s.standing(slot, day, now) {
			out = append(out, Spawn{ID: spawnIDBase + slot, NPCID: p.npcID, X: p.x, Y: p.y})
		}
	}
	if day.ChestsOn(now, s.kingDown) {
		for i, spot := range chestSpots {
			if !s.opened[i] {
				out = append(out, Spawn{ID: chestIDBase + i, NPCID: domain.ChestNPC, X: spot[0], Y: spot[1]})
			}
		}
	}
	return out
}

func IsMonster(id int) bool { return id >= spawnIDBase && id < chestIDBase }

func IsChest(id int) bool { return id >= chestIDBase && id < chestIDBase+chestCount }

func (s *Service) FreeMonsters() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	day, now, ready := s.today()
	var out []int
	for slot := range posts {
		if ready && s.standing(slot, day, now) && !s.copies[slot].busy {
			out = append(out, spawnIDBase+slot)
		}
	}
	return out
}

func (s *Service) Challenge(id int, fighters []int64) (*combatdomain.BossContext, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	day, now, ready := s.today()
	slot := id - spawnIDBase
	if !ready || !s.standing(slot, day, now) {
		return nil, appitem.Refusal(NoteGone)
	}
	c := &s.copies[slot]
	if c.busy {
		return nil, appitem.Refusal(noteBusy)
	}
	c.busy, c.since, c.fighters = true, now, append([]int64(nil), fighters...)
	return &combatdomain.BossContext{BossNID: posts[slot].npcID, Source: "stage", StageKey: StageKey, StageFloor: day.Number(), SpawnSlot: slot}, nil
}

func (s *Service) Release(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if slot := id - spawnIDBase; slot >= 0 && slot < len(s.copies) {
		s.copies[slot].busy, s.copies[slot].fighters = false, nil
	}
}

func (s *Service) ReleaseStale(inBattle func(charID int64) bool) {
	now := s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.copies {
		c := &s.copies[i]
		if !c.busy || now.Sub(c.since) < staleAfter {
			continue
		}
		active := false
		for _, id := range c.fighters {
			active = active || inBattle(id)
		}
		if !active {
			c.busy, c.fighters = false, nil
		}
	}
}

func (s *Service) Enemies(npcID, level int) ([]appcombat.NPCTemplateData, error) {
	f, ok := foes[npcID]
	if !ok {
		return nil, errors.New("no formation for this npc")
	}
	fighters := []dungeonrun.Fighter{{CreatureID: f.lead, Lead: true, HPPct: 100, AtkPct: 100, DefPct: 100}}
	for _, id := range f.followers {
		fighters = append(fighters, dungeonrun.Fighter{CreatureID: id, HPPct: 100, AtkPct: 100, DefPct: 100})
	}
	return dungeonrun.BuildFormation(s.Creatures, level, f.scale, fighters)
}

func (s *Service) BattleEnded(ctx context.Context, ev appcombat.StageBattleResult) error {
	s.mu.Lock()
	day, _, ready := s.today()
	if !ready || ev.StageFloor != day.Number() || ev.SpawnSlot < 0 || ev.SpawnSlot >= len(s.copies) {
		s.mu.Unlock()
		return ErrLate
	}
	c := &s.copies[ev.SpawnSlot]
	c.busy, c.fighters = false, nil
	if !ev.Won {
		s.mu.Unlock()
		return nil
	}
	if !s.standing(ev.SpawnSlot, day, ev.EndedAt) {
		s.mu.Unlock()
		return ErrLate
	}
	c.downUntil = ev.EndedAt.Add(domain.Respawn)
	if posts[ev.SpawnSlot].npcID != domain.KingNPC {
		s.mu.Unlock()
		return nil
	}
	s.kingDown, s.unsaved = ev.EndedAt, true
	key := s.key
	s.mu.Unlock()
	if err := s.saveKing(ctx, key, ev.EndedAt); err != nil {
		s.Logger.Error("demon hall king not saved, will retry", zap.String("day", key), zap.Error(err))
	}
	return nil
}

func New(deps Deps) *Service {
	if deps.Now == nil {
		deps.Now = gametime.Now
	}
	if deps.Roll == nil {
		deps.Roll = defaultRoll
	}
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Service{Deps: deps}
}
