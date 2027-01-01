// Pet duel simulation on the real turn engine: skills, passives, buffs and equipment count exactly as in battle.
// Each pet cycles through its configured command list; without one it picks random castable skills or attacks.
// Command target codes follow the client: 1 random, 2 highest attack, 3 lowest HP, 4 fastest, 5n fixed seat n.
// A duel that is still open after DuelMaxRounds is lost by the challenger.
package combat

import (
	"context"
	"math/rand"

	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/petarena"
	"mcgame-server/internal/domain/skill"
)

const (
	petDuelMapID          = 9
	petDuelTargetAttack   = 2
	petDuelTargetLowestHP = 3
	petDuelTargetFastest  = 4
	petDuelTargetSeat     = 50
)

type petDuelActor struct {
	unit        petarena.DuelUnit
	participant *domaincombat.Participant
	skills      []int
}

func (s *Service) SimulatePetDuel(challenger, defender []petarena.DuelUnit, duelID string) *petarena.DuelResult {
	battle := domaincombat.NewBattle(domaincombat.BattleTypePVP, petDuelMapID)
	getter := NewGamedataSkillAdapter(s.getGameDataManager())
	actors := s.addPetDuelTeam(battle, getter, challenger, domaincombat.SidePlayer)
	actors = append(actors, s.addPetDuelTeam(battle, getter, defender, domaincombat.SideEnemy)...)
	result := &petarena.DuelResult{Replay: petarena.DuelReplay{Start: petDuelStart(battle, duelID)}}

	battle.Start()
	processor := domaincombat.NewTurnProcessor(battle, getter)
	ended, winner := battle.CheckVictory()
	for round := 0; round < petarena.DuelMaxRounds && !ended; round++ {
		for _, actor := range actors {
			if actor.participant.IsAlive {
				processor.SetCommand(petDuelCommand(battle, getter, actor, round))
			}
		}
		outcome := processor.ProcessRound()
		for _, frame := range domaincombat.BuildPlaybackRounds(outcome.Actions) {
			result.Replay.Rounds = append(result.Replay.Rounds, frame)
		}
		ended, winner = outcome.BattleEnded, outcome.Winner
	}
	result.ChallengerWon = ended && winner == domaincombat.SidePlayer
	result.Unfinished = !ended

	outcome := 0
	if result.ChallengerWon {
		outcome = 1
	}
	result.Replay.Rounds = append(result.Replay.Rounds, []map[string]interface{}{{"end": true, "type": 0, "result": outcome}})
	return result
}

func (s *Service) addPetDuelTeam(battle *domaincombat.Battle, getter domaincombat.SkillGetter, team []petarena.DuelUnit, side domaincombat.Side) []petDuelActor {
	actors := make([]petDuelActor, 0, len(team))
	for _, unit := range team {
		if unit.Pet == nil || unit.Seat < petarena.FieldFirstSeat || unit.Seat > petarena.DuelLastSeat {
			continue
		}
		fighter := unit.Pet.Clone()
		fighter.CurrentHP, fighter.CurrentMP = fighter.MaxHP, fighter.MaxMP
		seat := unit.Seat
		if side == domaincombat.SidePlayer {
			seat += petarena.DuelChallengerGap
		}
		participant := s.buildPetParticipantFromPet(context.Background(), fighter, unit.OwnerID, seat)
		if participant == nil {
			continue
		}
		participant.Side = side
		if battle.AddParticipant(participant) {
			actors = append(actors, petDuelActor{unit: unit, participant: participant, skills: petDuelSkills(getter, fighter)})
		}
	}
	return actors
}

func petDuelStart(battle *domaincombat.Battle, duelID string) map[string]interface{} {
	return map[string]interface{}{
		"battleFieldId": duelID,
		"cList":         battle.ToDTO()["cList"],
		"guest":         false,
		"sneakFlag":     0,
		"bossFlag":      false,
		"airBattle":     false,
	}
}

func petDuelSkills(getter domaincombat.SkillGetter, p *domainpet.Pet) []int {
	skills := make([]int, 0, domainpet.TotalPetSkillSlots)
	for slot := 1; slot <= domainpet.TotalPetSkillSlots; slot++ {
		if id := p.EffectiveSkillID(p.SkillSlotValue(slot)); id > 0 && petDuelCastable(getter, id) != nil {
			skills = append(skills, id)
		}
	}
	return skills
}

func petDuelCastable(getter domaincombat.SkillGetter, skillID int) *domaincombat.SkillInfo {
	info := getter.GetSkillInfo(skillID)
	if info == nil || info.Template == nil || info.Kind == 2 {
		return nil
	}
	return info
}

func petDuelCommand(battle *domaincombat.Battle, getter domaincombat.SkillGetter, actor petDuelActor, round int) *domaincombat.BattleCommand {
	order := petarena.DuelCommand{Action: domaincombat.ClientActionAttack}
	if n := len(actor.unit.Commands); n > 0 {
		order = actor.unit.Commands[round%n]
	} else if pick := rand.Intn(len(actor.skills) + 1); pick < len(actor.skills) {
		order = petarena.DuelCommand{Action: domaincombat.ClientActionSkill, SkillID: actor.skills[pick]}
	}

	cmd := &domaincombat.BattleCommand{ActorID: actor.participant.ID, ActionType: domaincombat.ClientActionAttack}
	targetSide := domaincombat.SideEnemy
	if actor.participant.Side == domaincombat.SideEnemy {
		targetSide = domaincombat.SidePlayer
	}
	if effective := actor.participant.PetSkills[order.SkillID]; effective > 0 {
		order.SkillID = effective
	}
	switch order.Action {
	case domaincombat.ClientActionDefend:
		cmd.ActionType = domaincombat.ClientActionDefend
		return cmd
	case domaincombat.ClientActionSkill:
		info := petDuelCastable(getter, order.SkillID)
		if info == nil || !containsPetDuelSkill(actor.skills, order.SkillID) {
			break
		}
		cmd.ActionType, cmd.SkillID = domaincombat.ClientActionSkill, order.SkillID
		if petDuelHelpsOwnTeam(info) {
			targetSide = actor.participant.Side
		}
		if info.CombatTarget == domaincombat.TargetSelf || info.CombatTarget == domaincombat.TargetSelfPet {
			cmd.TargetID = actor.participant.ID
			return cmd
		}
	}
	if target := petDuelTarget(battle, targetSide, order.Target); target != nil {
		cmd.TargetID = target.ID
	}
	return cmd
}

func containsPetDuelSkill(skills []int, id int) bool {
	for _, skillID := range skills {
		if skillID == id {
			return true
		}
	}
	return false
}

func petDuelHelpsOwnTeam(info *domaincombat.SkillInfo) bool {
	if info.Pet != nil {
		return info.Pet.Target != domaincombat.TargetEnemy && info.Pet.Class != domaincombat.PetSkillDamage
	}
	switch info.CombatTarget {
	case domaincombat.TargetSelf, domaincombat.TargetTeam, domaincombat.TargetAllTeam, domaincombat.TargetDeadTeam,
		domaincombat.TargetRandomTeam, domaincombat.TargetSelfPet, domaincombat.TargetTeamPet:
		return true
	}
	return info.Template.SkillType == skill.SkillTypeHeal || info.Template.SkillType == skill.SkillTypeBuff
}

func petDuelTarget(battle *domaincombat.Battle, side domaincombat.Side, code int) *domaincombat.Participant {
	alive := battle.GetAliveParticipants(side)
	if len(alive) == 0 {
		return nil
	}
	if code >= petDuelTargetSeat {
		seat := petarena.DuelFirstSeat + code - petDuelTargetSeat
		if side == domaincombat.SidePlayer {
			seat += petarena.DuelChallengerGap
		}
		for _, p := range alive {
			if p.Position == seat {
				return p
			}
		}
	}
	best := alive[rand.Intn(len(alive))]
	for _, p := range alive {
		if petDuelPrefers(code, p, best) {
			best = p
		}
	}
	return best
}

func petDuelPrefers(code int, candidate, current *domaincombat.Participant) bool {
	switch code {
	case petDuelTargetAttack:
		return max(candidate.Attack, candidate.MagicAttack) > max(current.Attack, current.MagicAttack)
	case petDuelTargetLowestHP:
		return candidate.CurrentHP < current.CurrentHP
	case petDuelTargetFastest:
		return candidate.Speed > current.Speed
	}
	return false
}
