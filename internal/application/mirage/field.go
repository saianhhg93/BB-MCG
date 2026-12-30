// What stands on the floors: two envoys, monsters that come back a minute after they fall, and a new batch of chests every ten minutes. All
// of them stand on the battle points of the map template; the kind of each chest follows from the event, floor and batch.
package mirage

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/pkg/gametime"
)

const (
	StageKey = "mirage"

	monsterIDBase = 940000000
	chestIDBase   = 940100000
	envoyIDBase   = 940200000
	idsEnd        = 940300000
	perFloor      = 1000
	perWave       = 10
	downSlot      = 1
	luredSlot     = -1
	staleAfter    = 30 * time.Second
)

var ErrLate = errors.New("the maze has closed")

type Spawn struct {
	ID    int
	NPCID int
	X, Y  int
}

type monster struct {
	busy     bool
	since    time.Time
	back     time.Time
	fighters []int64
}

func number(event domain.Event) int {
	n, _ := strconv.Atoi(gametime.CompactDayKey(event.Sunday))
	return n
}

func (s *Service) turn(event domain.Event) {
	if s.key != event.Key() {
		s.key, s.monsters, s.taken, s.passes = event.Key(), map[int]*monster{}, map[int]bool{}, map[int64]int{}
	}
}

func split(id, base int) (floor, slot int) { return (id - base) / perFloor, (id - base) % perFloor }

func IsMonster(id int) bool { return id >= monsterIDBase && id < chestIDBase }

func IsChest(id int) bool { return id >= chestIDBase && id < envoyIDBase }

func IsEnvoy(id int) bool { return id >= envoyIDBase && id < idsEnd }

func FloorOf(id int) int { return (id - monsterIDBase) % (chestIDBase - monsterIDBase) / perFloor }

func GoesDown(id int) bool { return id%perFloor == downSlot }

func (s *Service) places(floor int) (points [][2]int) {
	tpl := s.Data.GetMap(domain.MapOf(floor))
	if tpl == nil {
		return nil
	}
	for _, part := range strings.Split(tpl.PlBattle, "|") {
		var p [2]int
		if n, _ := fmt.Sscanf(strings.TrimSpace(part), "%d,%d", &p[0], &p[1]); n == 2 {
			points = append(points, p)
		}
	}
	if len(points) < 2 {
		return points
	}
	gap := func(p [2]int) float64 {
		dx, dy := float64(p[0])-tpl.SafeX, float64(p[1])-tpl.SafeY
		return dx*dx + dy*dy
	}
	last := len(points) - 1
	for i := range points {
		if gap(points[i]) > gap(points[last]) {
			points[i], points[last] = points[last], points[i]
		}
	}
	for i := 1; i < last; i++ {
		if gap(points[i]) < gap(points[0]) {
			points[i], points[0] = points[0], points[i]
		}
	}
	return points
}

func shares(points [][2]int) (envoys, chests, monsters [][2]int) {
	if len(points) < 3 {
		return points, nil, nil
	}
	last := len(points) - 1
	envoys, free := [][2]int{points[last], points[0]}, points[1:last]
	count := min(maxChests, (len(free)+1)/3)
	return envoys, free[:count], free[count:min(len(free), count+maxMonsters)]
}

func (s *Service) kindOf(event domain.Event, floor, wave, slot int) int {
	weights, total := tierOf(floor).chests, 0
	for _, w := range weights {
		total += w
	}
	at := rand.New(rand.NewSource(int64(number(event))*1_000_000 + int64(floor*10_000+wave*100+slot))).Intn(total)
	for kind, w := range weights {
		if at -= w; at < 0 {
			return kind
		}
	}
	return domain.Bronze
}

func (s *Service) Spawns(floor int) []Spawn {
	event, now := s.Event(), s.Now()
	if !event.Climbing(now) {
		return nil
	}
	envoys, chests, monsters := shares(s.places(floor))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turn(event)
	var out []Spawn
	if floor < domain.Floors {
		for i, at := range envoys {
			out = append(out, Spawn{ID: envoyIDBase + floor*perFloor + i, NPCID: domain.UpEnvoy + i, X: at[0], Y: at[1]})
		}
	}
	for i, at := range monsters {
		id := monsterIDBase + floor*perFloor + i
		if m := s.monsters[id]; m == nil || !now.Before(m.back) {
			out = append(out, Spawn{ID: id, NPCID: tierOf(floor).npcID, X: at[0], Y: at[1]})
		}
	}
	if wave, ready := event.Wave(now); ready {
		for i, at := range chests {
			if id := chestIDBase + floor*perFloor + wave*perWave + i; !s.taken[id] {
				out = append(out, Spawn{ID: id, NPCID: domain.ChestNPC + s.kindOf(event, floor, wave, i), X: at[0], Y: at[1]})
			}
		}
	}
	return out
}

func (s *Service) Challenge(id int, fighters []int64) (*combatdomain.BossContext, error) {
	event, now := s.Event(), s.Now()
	floor, slot := split(id, monsterIDBase)
	_, _, monsters := shares(s.places(floor))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turn(event)
	m := s.monsters[id]
	if m == nil {
		m = &monster{}
	}
	if slot >= len(monsters) || now.Before(m.back) {
		return nil, appitem.Refusal("Quái vật này không còn ở đây.")
	}
	if m.busy {
		return nil, appitem.Refusal("Nhóm khác đang giao chiến với quái vật này.")
	}
	m.busy, m.since, m.fighters = true, now, append([]int64(nil), fighters...)
	s.monsters[id] = m
	return bossOf(floor, slot), nil
}

func bossOf(floor, slot int) *combatdomain.BossContext {
	return &combatdomain.BossContext{BossNID: tierOf(floor).npcID, Source: "stage", StageKey: StageKey, StageFloor: floor, SpawnSlot: slot}
}

func (s *Service) Lure(floor int) *combatdomain.BossContext {
	return bossOf(floor, luredSlot)
}

func (s *Service) Release(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if m := s.monsters[id]; m != nil {
		m.busy, m.fighters = false, nil
	}
}

func (s *Service) ReleaseStale(inBattle func(charID int64) bool) {
	now := s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.monsters {
		active := now.Sub(m.since) < staleAfter
		for _, id := range m.fighters {
			active = active || inBattle(id)
		}
		if !active {
			m.busy, m.fighters = false, nil
		}
	}
}

func (s *Service) Enemies(floor, level int) ([]appcombat.NPCTemplateData, error) {
	t := tierOf(floor)
	var fighters []dungeonrun.Fighter
	for i, id := range t.creatures {
		fighters = append(fighters, dungeonrun.Fighter{CreatureID: id, Lead: i == 0, HPPct: 100, AtkPct: 100, DefPct: 100})
	}
	return dungeonrun.BuildFormation(s.Data, max(level, domain.MinLevel), t.scale, fighters)
}

func (s *Service) BattleEnded(ctx context.Context, ev appcombat.StageBattleResult) (lured bool, err error) {
	event, floor := s.Event(), ev.StageFloor
	lured = ev.SpawnSlot == luredSlot
	id := monsterIDBase + floor*perFloor + ev.SpawnSlot
	if !lured {
		s.Release(id)
	}
	if !ev.Won {
		return lured, nil
	}
	if !event.Climbing(ev.EndedAt) {
		return lured, ErrLate
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turn(event)
	if m := s.monsters[id]; m != nil {
		m.back = ev.EndedAt.Add(respawnAfter)
	}
	for _, charID := range ev.PlayerIDs {
		s.passes[charID] = domain.MapOf(floor)
	}
	return lured, nil
}
