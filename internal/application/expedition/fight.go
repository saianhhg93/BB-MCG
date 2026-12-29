// One attack: who may fight what, the guards, and what the end of the battle changes. A fort falls to the whole team that beat its guards.
// Teams may attack the same target at once: every win over fort guards pays, but the fort, and a boss with its prize, go to the first.
package expedition

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/expedition"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const slotsPerArea = 1000

var ErrLate = errors.New("the event was over when the battle ended")

type Assault struct {
	Enemies []appcombat.NPCTemplateData
	Boss    *combatdomain.BossContext
	Refund  func()
}

type Outcome struct {
	Area  int
	Fort  int
	Taken bool
	Team  []Hold
}

func eventNumber(e domain.Event) int {
	n, _ := strconv.Atoi(gametime.CompactDayKey(e.Start))
	return n
}

func (s *Service) Attack(ctx context.Context, area, fort int, team []*domainchar.Character) (*Assault, error) {
	war, err := s.War(ctx)
	if err != nil {
		return nil, err
	}
	if err := war.refusal(s.Now(), area, fort); err != nil {
		return nil, err
	}
	if len(team) == 0 || len(team) > domain.MaxTeam {
		return nil, appitem.Refusal("Nhóm tham chiến phải có từ 1 đến 5 người.")
	}
	level := 0
	for _, c := range team {
		if c.Level < domain.MinLevel {
			return nil, appitem.Refusal(fmt.Sprintf("%s chưa đạt cấp %d.", c.Name, domain.MinLevel))
		}
		level = max(level, c.Level)
	}
	enemies, err := s.guards(area, fort, level)
	if err != nil {
		return nil, s.fail("guards not built", team[0].ID, err)
	}
	refund, err := s.spend(ctx, team)
	if err != nil {
		return nil, err
	}
	return &Assault{Enemies: enemies, Refund: refund, Boss: &combatdomain.BossContext{BossNID: domain.GuardNPC(area, fort), Source: "stage",
		StageKey: StageKey, StageFloor: eventNumber(war.Event), SpawnSlot: area*slotsPerArea + fort}}, nil
}

func (s *Service) guards(area, fort, level int) ([]appcombat.NPCTemplateData, error) {
	kind := domain.Kind(area)
	scale, pct := bossForces[kind].scale, 100
	if fort == domain.BossFort {
		level = max(level, bossLevels[kind])
	} else {
		scale, pct = fortForces[kind].scale, 100+(domain.Colour(area, fort)-1)*colourStepPct
		level = max(level, domain.FortLevel(area, fort))
	}
	var fighters []dungeonrun.Fighter
	for i, id := range creaturesOf(area, fort) {
		fighters = append(fighters, dungeonrun.Fighter{CreatureID: id, Lead: i == 0, HPPct: pct, AtkPct: pct, DefPct: 100})
	}
	return dungeonrun.BuildFormation(s.Data, level, scale, fighters)
}

func (s *Service) Settle(ctx context.Context, ev appcombat.StageBattleResult) (Outcome, error) {
	out := Outcome{Area: ev.SpawnSlot / slotsPerArea, Fort: ev.SpawnSlot % slotsPerArea}
	event := domain.EventAt(ev.EndedAt)
	if !event.Open(ev.EndedAt) || eventNumber(event) != ev.StageFloor {
		return out, ErrLate
	}
	if err := s.Store.AddScore(ctx, event.Key(), out.Area, ev.PlayerIDs, ev.Won); err != nil {
		_ = s.fail("battle points not added", 0, err)
	}
	if !ev.Won {
		return out, nil
	}
	for i, id := range ev.PlayerIDs {
		char, err := s.Chars.GetByID(ctx, id)
		if err != nil || char == nil {
			s.Logger.Error("expedition: conqueror not loaded", zap.Int64("char_id", id), zap.Error(err))
			continue
		}
		out.Team = append(out.Team, Hold{Area: out.Area, Fort: out.Fort, CharID: id, Name: char.Name, Level: char.Level,
			IconCode: s.Portrait(char.ClassID, char.Gender), Leader: i == 0, TakenAt: ev.EndedAt})
	}
	if len(out.Team) == 0 {
		return out, nil
	}
	taken, err := s.Store.Capture(ctx, event.Key(), out.Area, out.Fort, out.Team, ev.EndedAt)
	if err != nil {
		return out, s.fail("fort not captured", out.Team[0].CharID, err)
	}
	out.Taken = taken
	return out, nil
}
