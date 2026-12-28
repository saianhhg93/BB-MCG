// Sunken City runs: opening a run for a whole team, playing floors, battle results, time, and moving to the next stage.
//
// Every change goes through the saved progress of the run, so a restart continues exactly where the team stood.
package sunken

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"sync"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"

	"go.uber.org/zap"
)

const (
	ErrKeyLevel  = "SUNKEN_ERR_LEVEL"
	ErrKeyUsed   = "SUNKEN_ERR_USED"
	ErrKeyAway   = "SUNKEN_ERR_AWAY"
	ErrKeyClosed = "SUNKEN_ERR_CLOSED"
)

var (
	ErrGone   = errors.New("sunken object is gone")
	ErrNoCity = errors.New("sunken run has no state")
)

type WeekRecord struct {
	CharacterID int64
	RunID       int64
	Stages      int
	Cleared     bool
	GiftTaken   bool
}

type WeekStore interface {
	ClaimWeek(ctx context.Context, week string, runID int64, charIDs []int64) (bool, error)
	WeekStatus(ctx context.Context, week string, charIDs []int64) (map[int64]WeekRecord, error)
	MarkStage(ctx context.Context, week string, charIDs []int64, stages int, cleared bool) error
	SetGift(ctx context.Context, week string, charID int64, taken bool) (bool, error)
}

type RankStore interface {
	UpsertSunkenRun(ctx context.Context, run domainpk.SunkenRunRecord) (int64, error)
	ListSunkenRanks(ctx context.Context, weekKey string, limit int) ([]domainpk.SunkenRunRecord, error)
}

type CharacterSource interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
}

type Service struct {
	runs      *dungeonrun.Service
	weeks     WeekStore
	ranks     RankStore
	chars     CharacterSource
	data      GameData
	logger    *zap.Logger
	mu        sync.Mutex
	spots     map[int][]dungeonrun.Point
	questions map[int64]question
	testRoute []int
	roll      func(n int) int
}

type Result struct {
	Step
	Run         *dungeonrun.Run
	City        *City
	JustCleared bool
	Why         int
	Right       bool
	Changed     bool
}

func NewService(runs *dungeonrun.Service, weeks WeekStore, ranks RankStore, chars CharacterSource, data GameData, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	s := &Service{
		runs: runs, weeks: weeks, ranks: ranks, chars: chars, data: data, logger: logger,
		spots:     make(map[int][]dungeonrun.Point),
		questions: make(map[int64]question),
		roll:      rand.Intn,
	}
	runs.SetSpawnSource(DungeonKey, s.Spawns)
	runs.SetHomeSource(DungeonKey, func(run *dungeonrun.Run) int {
		if c := CityOf(&run.Progress); c != nil {
			return c.MapID()
		}
		return PortMapID
	})
	return s
}

func (s *Service) SetRoll(fn func(n int) int) {
	s.roll = fn
}

func (s *Service) SetTestRoute(raw string) error {
	if strings.TrimSpace(raw) == "" {
		s.testRoute = nil
		return nil
	}
	var route []int
	for _, part := range strings.Split(raw, ",") {
		floor, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || floor < 1 || floor > FloorCount || floorRules[floor] == nil || slices.Contains(route, floor) {
			return fmt.Errorf("bad floor %q", part)
		}
		route = append(route, floor)
	}
	if len(route) != StageCount-1 {
		return fmt.Errorf("need %d floors, got %d", StageCount-1, len(route))
	}
	s.testRoute = route
	return nil
}

func (s *Service) drawRoute() []int {
	if len(s.testRoute) > 0 {
		return append(slices.Clone(s.testRoute), BossFloor)
	}
	var pool []int
	for floor := 1; floor <= FloorCount; floor++ {
		if floorRules[floor] != nil {
			pool = append(pool, floor)
		}
	}
	for i := range StageCount - 1 {
		j := i + s.roll(len(pool)-i)
		pool[i], pool[j] = pool[j], pool[i]
	}
	return append(pool[:StageCount-1:StageCount-1], BossFloor)
}

func (s *Service) Start(ctx context.Context, leaderID int64, channelID int, ids []int64, level int) (*dungeonrun.Run, string, error) {
	now := s.runs.Now()
	c := &City{Week: WeekKey(now), Route: s.drawRoute(), Stage: 1, Level: level, Lives: LivesPerRun, Curse: CurseOf(now)}
	if c.Curse == CurseAir {
		c.Lives = CurseLives
	}
	c.LivesMax = c.Lives
	boss := *c
	boss.Stage = StageCount
	enemies, err := s.Enemies(&boss, &Fight{NPC: npcBoss, HPPct: 100, AtkPct: 100, DefPct: 100}, len(ids))
	if err != nil {
		return nil, ErrKeyClosed, err
	}
	c.BossMax = enemies[0].Life
	run, err := s.runs.CreateRun(ctx, Spec(), leaderID, channelID, 1, ids)
	if err != nil {
		return nil, ErrKeyAway, err
	}
	ready, err := s.runs.MutateProgress(ctx, run.ID, func(p *dungeonrun.Progress) bool {
		c.openStage(&move{now: now, roll: s.roll, members: len(ids)})
		return c.save(p) == nil
	})
	claimed := false
	if err == nil {
		claimed, err = s.weeks.ClaimWeek(ctx, c.Week, run.ID, ids)
	}
	if err != nil || !claimed {
		if _, endErr := s.runs.EndRun(ctx, run.ID); endErr != nil {
			s.logger.Error("sunken run not closed after failed entry", zap.Int64("run_id", run.ID), zap.Error(endErr))
		}
		if err != nil {
			return nil, ErrKeyClosed, err
		}
		return nil, ErrKeyUsed, nil
	}
	return ready, "", nil
}

func (s *Service) play(ctx context.Context, runID int64, m *move, fn func(rule *floorRule) error) (Result, error) {
	var res Result
	var fail error
	m.roll = s.roll
	m.now = s.runs.Now()
	if run, ok := s.runs.GetRun(runID); ok {
		m.members = len(run.ActiveMemberIDs())
	}
	run, err := s.runs.MutateProgress(ctx, runID, func(p *dungeonrun.Progress) bool {
		c := CityOf(p)
		if c == nil {
			fail = ErrNoCity
			return false
		}
		m.city, m.f = c, &c.Floor
		m.near = s.near(c.MapID())
		if fail = fn(floorRules[c.FloorNo()]); fail != nil {
			return false
		}
		if m.drown {
			c.Lives--
		}
		if m.done && !c.Cleared {
			c.Cleared, c.ClearMs = true, m.now.UnixMilli()
			c.Floor.Clock = 0
			res.JustCleared = true
		}
		if c.Lives <= 0 {
			res.Why = WhyLives
		}
		before := p.Ext
		if fail = c.save(p); fail != nil {
			return false
		}
		res.Changed = !bytes.Equal(before, p.Ext)
		return res.Changed
	})
	if fail != nil {
		return Result{}, fail
	}
	if err != nil {
		return Result{}, err
	}
	res.Step, res.Run, res.City = m.Step, run, CityOf(&run.Progress)
	return res, nil
}

func (s *Service) Touch(ctx context.Context, runID int64, spawn dungeonrun.Spawn, who int64, present []int64) (Result, error) {
	m := &move{who: who, at: spawn.Slot, present: present}
	return s.play(ctx, runID, m, func(rule *floorRule) error {
		if m.city.Cleared || m.city.MapID() != spawn.MapID || !rule.visible(m.f, m.at) || rule.layout[m.at].NPC != spawn.NPCID {
			return ErrGone
		}
		rule.touch(m)
		return nil
	})
}

func (s *Service) BattleEnded(ctx context.Context, ev appcombat.StageBattleResult) (Result, error) {
	m := &move{at: ev.SpawnSlot, leadHP: ev.LeadHP, present: ev.PlayerIDs}
	return s.play(ctx, ev.InstanceRunID, m, func(rule *floorRule) error {
		if m.city.Cleared || m.city.FloorNo() != ev.StageFloor || (m.at >= 0 && !rule.visible(m.f, m.at)) {
			return ErrGone
		}
		if !ev.Won {
			m.drown = true
			m.say(fmt.Sprintf("Thua trận, đội mất 1 dưỡng khí. Còn %d.", m.city.Lives-1))
			if m.at >= 0 && rule.lost != nil {
				rule.lost(m)
			}
			return nil
		}
		if m.at >= 0 {
			rule.won(m)
		}
		return nil
	})
}

func (s *Service) Tick(ctx context.Context, runID int64, present []int64) (Result, error) {
	m := &move{present: present}
	return s.play(ctx, runID, m, func(rule *floorRule) error {
		if !m.city.Cleared && rule.tick != nil {
			rule.tick(m)
		}
		return nil
	})
}

func (s *Service) NextStage(ctx context.Context, runID int64, from int) (Result, error) {
	m := &move{}
	return s.play(ctx, runID, m, func(*floorRule) error {
		if !m.city.Cleared || m.city.Stage != from || from >= StageCount {
			return ErrGone
		}
		m.city.Stage++
		m.city.openStage(m)
		return nil
	})
}

func (s *Service) SetPaid(ctx context.Context, runID int64, stage int, charID int64, paid bool) (int, error) {
	beans := 0
	m := &move{}
	_, err := s.play(ctx, runID, m, func(*floorRule) error {
		passed := stage < m.city.Stage || (stage == m.city.Stage && m.city.Cleared)
		if !passed || !m.city.setPaid(stage, charID, paid) {
			return ErrGone
		}
		beans = m.city.Beans(stage)
		return nil
	})
	return beans, err
}

func (s *Service) RunOf(charID int64) (*dungeonrun.Run, *City, bool) {
	run, ok := s.runs.ActiveRunForChar(charID)
	if !ok || run.Dungeon != DungeonKey {
		return nil, nil, false
	}
	c := CityOf(&run.Progress)
	return run, c, c != nil
}

func (s *Service) HUD(run *dungeonrun.Run) map[string]interface{} {
	c := CityOf(&run.Progress)
	if c == nil {
		return nil
	}
	return c.HUD(s.runs.Now(), run.EndAt)
}
