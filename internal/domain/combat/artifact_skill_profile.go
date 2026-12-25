// Data describing what a character's active divine artifact skill (use_env = 5) does in battle.
// Built from a hardcoded ID table in application/combat so skills never rely on text keyword guessing.
package combat

import "math"

type ArtifactSkillClass int

const (
	ArtifactSkillDamage ArtifactSkillClass = iota
	ArtifactSkillSupport
)

type ArtifactSkillProfile struct {
	Class              ArtifactSkillClass
	Target             TargetType
	Area               AreaType
	SingleChosenTarget bool
	SPCost             float64
	MPCost             float64
	MinMult            float64
	MaxMult            float64
	ExecuteBelowPct    float64
	DrainMaxMPPct      float64
	DrainSPFlat        int
	DispelHelpful      bool
	BossHalf           bool
	BossHalfRate       bool
	Buff               *BuffSpec
	BuffRate           float64
	BuffRounds         int
}

func (p *ArtifactSkillProfile) effectiveSPCost(actor *Participant, reducePct float64) int {
	base := resourceCost(p.SPCost, actor.MaxSP)
	if base <= 0 || reducePct <= 0 {
		return base
	}
	return int(math.Round(float64(base) * max(100-reducePct, 0) / 100))
}

func (p *ArtifactSkillProfile) canPay(actor *Participant, reducePct float64) bool {
	return actor.CurrentSP >= p.effectiveSPCost(actor, reducePct) && actor.CurrentMP >= resourceCost(p.MPCost, actor.MaxMP)
}

func (p *ArtifactSkillProfile) pay(actor *Participant, reducePct float64) map[string]interface{} {
	state := map[string]interface{}{}
	if spCost := p.effectiveSPCost(actor, reducePct); spCost > 0 {
		actor.CurrentSP -= spCost
		state["uSp"] = actor.CurrentSP
	}
	if mpCost := resourceCost(p.MPCost, actor.MaxMP); mpCost > 0 {
		actor.CurrentMP -= mpCost
		state["uMp"] = actor.CurrentMP
	}
	return state
}

func cloneBuffHalved(spec *BuffSpec) *BuffSpec {
	if spec == nil {
		return nil
	}
	copied := *spec
	if len(spec.Props) > 0 {
		copied.Props = make([]BuffProp, len(spec.Props))
		for i, prop := range spec.Props {
			copied.Props[i] = BuffProp{ID: prop.ID, Value: prop.Value * 0.5}
		}
	}
	copied.HealReducePct = spec.HealReducePct * 0.5
	return &copied
}
