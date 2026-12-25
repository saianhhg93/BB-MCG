// Data describing character class skills fixed by FIX_62 (C1, C2, C3) so support, revive, cleanse, guard,
// shield, MP-drain, conditional damage, lifesteal, and healing execute from exact ID-keyed profiles.
package combat

type ClassSkillMode int

const (
	ClassSkillCleanse ClassSkillMode = iota
	ClassSkillRevive
	ClassSkillHealCleanse
	ClassSkillBuff
	ClassSkillDrainMP
	ClassSkillDamageWithHPCost
	ClassSkillGuard
	ClassSkillBerserkSoul
	ClassSkillRandomStrike
	ClassSkillDamage
	ClassSkillHeal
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
	DamageMult              float64
	KillHealLostPct         float64
	HealOnMiss              bool
	RequireDefendOrDebuff   bool
	DebuffBonusPct          float64
	DebuffBonusCap          float64
	TargetHPPctDamage       float64
	MaxAttackCapMult        float64
	IgnoreDefense           bool
	CasterPreCostCurHPPct   float64
	DoublePenetration       bool
	BleedBonusPct           float64
	AgilityDamageMult       float64
	TempSpeedBonusPct       float64
	HitDelta                int
	PenetrationDelta        float64
	LifestealPct            float64
	SelfDebuffAfter         *BuffSpec
	SelfDebuffRounds        int
	LowHPMaxBonusPct        float64
	RampBaseMult            float64
	RampStepMult            float64
	HealMult                float64
	MissingHPMaxBonusPct    float64
	BerserkPerAllyPen       float64
	BerserkPerAllyResiDefy  float64
	BerserkPerAllyResiCrit  float64
	BerserkPerAllyDmgPct    float64
	RandomStrikeChance      float64
	Element                 int
	NextElements            []int
	ExtraShotChance         float64
	ExtraShotDamagePct      float64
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
