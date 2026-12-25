// Data describing character class skills fixed by FIX_62(C1) so support, revive, cleanse, MP-drain, and HP-cost
// skills execute from an exact ID-keyed profile instead of keyword heuristics. Applies strictly to characters.
package combat

type ClassSkillMode int

const (
	ClassSkillCleanse ClassSkillMode = iota
	ClassSkillRevive
	ClassSkillHealCleanse
	ClassSkillBuff
	ClassSkillDrainMP
	ClassSkillDamageWithHPCost
)

type ClassSkillProfile struct {
	Mode                    ClassSkillMode
	Target                  TargetType
	Area                    AreaType
	MPCost                  float64
	HPCost                  float64
	CleanseChance           float64
	CleanseLimit            int
	CleanseCountWeights     [3]float64
	ReviveHPPct             float64
	HealMaxHPPct            float64
	TargetSacrificeMaxHPPct float64
	DrainTargetMPPct        float64
	DrainCasterMPPct        float64
	DrainKeepTargetMPPct    float64
	Buff                    *BuffSpec
	BuffRate                float64
	BuffRounds              int
}

func (p *ClassSkillProfile) canPay(actor *Participant) bool {
	if actor == nil {
		return false
	}
	if actor.CurrentMP < resourceCost(p.MPCost, actor.MaxMP) {
		return false
	}
	if p.HPCost > 0 && actor.CurrentHP <= resourceCost(p.HPCost, actor.MaxHP) {
		return false
	}
	return true
}

func (p *ClassSkillProfile) pay(actor *Participant) map[string]interface{} {
	state := map[string]interface{}{}
	if mpCost := resourceCost(p.MPCost, actor.MaxMP); mpCost > 0 {
		actor.CurrentMP -= mpCost
		state["uMp"] = actor.CurrentMP
	}
	if hpCost := resourceCost(p.HPCost, actor.MaxHP); hpCost > 0 {
		actor.CurrentHP -= hpCost
		state["uHp"] = actor.CurrentHP
	}
	return state
}
