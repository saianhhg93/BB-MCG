// Data describing what a pet's active skill does in battle. The application layer builds it from the skill and buff
// tables; the turn processor only runs it. Percent values are whole numbers (55 means 55%).
//
//   - PetSkillProfile.MPCost and HPCost below 1 are a share of the caster's maximum, as the clients read them.
//   - BuffSpec.Status is the client battle state; StatusNormal means the buff only changes numbers.
//   - TurnProc is a passive skill that may put its buff on the pet itself each time the pet is about to act.
//   - BuffSpec.PoolMPPct is a shield that takes that share of the bearer's maximum MP in damage, of one kind (PoolMagic).
//   - BuffSpec.AttackPerLostHP is the attack percentage gained for every LostHPStep percent of HP lost.
//   - BuffSpec.HasIcon is false for buffs the Flash client has no row for: sending those stops its playback.
package combat

type PetSkillClass int

const (
	PetSkillDamage PetSkillClass = iota
	PetSkillHeal
	PetSkillSupport
	PetSkillCleanse
	PetSkillRevive
)

type SelfStunRule int

const (
	SelfStunNever SelfStunRule = iota
	SelfStunAlways
	SelfStunUnlessKill
)

type BuffProp struct {
	ID    int
	Value float64
}

type BuffSpec struct {
	ID                          int
	Name                        string
	Status                      StatusEffectType
	Percent                     bool
	Props                       []BuffProp
	Harmful                     bool
	HasIcon                     bool
	TickEffID                   int
	TickMaxHPPct                float64
	TickCurHPPct                float64
	TickHP                      float64
	TickAttackMult              float64
	TickMagicMult               float64
	TickSpiritMult              float64
	TickMaxMPPct                float64
	TickCurMPPct                float64
	TickMP                      float64
	ReflectPhysical             float64
	ReflectMagic                float64
	AbsorbPhysical              bool
	AbsorbMagic                 bool
	MagicHealMPPct              float64
	ShieldHits                  int
	ShieldMPPct                 float64
	CutPct                      float64
	SharePct                    float64
	NoHeal                      bool
	Taunt                       bool
	Mark                        bool
	CleansePerTurn              float64
	PoolMPPct                   float64
	PoolMagic                   bool
	HealReducePct               float64
	SPCostReducePct             float64
	DamageImmune                bool
	DamageDealtPct              float64
	DamageTakenPct              float64
	ShareOwnerPetOnly           bool
	CounterStunChance           float64
	GuardAlly                   bool
	ReflectPhysicalCap          int
	ReflectPhysicalCasterMPMult float64
	PhysicalHitHealCasterMPPct  float64
	AbsorbPhysicalCasterMPPct   float64
	TauntNPCOnly                bool
	DeathBombMaxHPPct           float64
	TickPoisonCapAttackMult     float64
	StackingDamageDealtPct      float64
	ResiDefyBonus               float64
	ResiCritBonus               float64
	TickMissingHPBonusPct       float64
	LostHPStep                  float64
	AttackPerLostHP             float64
	OnHit                       *OnHitEffect
}

type TurnProc struct {
	Chance float64
	Buff   *BuffSpec
}

func (s *BuffSpec) HasTick() bool {
	return s.TickMaxHPPct != 0 || s.TickCurHPPct != 0 || s.TickHP != 0 || s.TickAttackMult != 0 || s.TickMagicMult != 0 ||
		s.TickSpiritMult != 0 || s.TickMaxMPPct != 0 || s.TickCurMPPct != 0 || s.TickMP != 0
}

func (s *BuffSpec) HasGuard() bool {
	return s.ReflectPhysical+s.ReflectMagic+s.MagicHealMPPct+s.CutPct+s.SharePct+s.SPCostReducePct+s.DamageDealtPct > 0 ||
		s.ShieldHits > 0 || s.AbsorbPhysical || s.AbsorbMagic || s.NoHeal || s.CleansePerTurn > 0 || s.PoolMPPct > 0 ||
		s.DamageImmune
}

func (s *BuffSpec) Helpful() bool {
	return !s.Harmful && (len(s.Props) > 0 || s.HasTick() || s.HasGuard())
}

type HPMultiplier struct {
	BelowPct   float64
	Multiplier float64
}

type PetSkillProfile struct {
	Class            PetSkillClass
	Target           TargetType
	Area             AreaType
	MPCost           float64
	HPCost           float64
	Multiplier       float64
	MultiplierChance float64
	LowHP            []HPMultiplier
	Fixed            bool
	TargetMaxHPPct   float64
	TargetCurHPPct   float64
	TargetMinDamage  int
	TargetDefensePct float64
	SelfMaxHPPct     float64
	BonusAttackMult  float64
	BonusChance      float64
	KillHealLostPct  float64
	HealFlat         float64
	RestoreMPFlat    float64
	DispelAll        bool
	ExecuteChance    float64
	ExecuteWounded   bool
	LifestealPct     float64
	SelfHealMaxPct   float64
	HealTargetMaxPct float64
	HealCasterMPPct  float64
	RestoreMPPct     float64
	DrainMPPct       float64
	CleanseChance    float64
	DispelChance     float64
	SelfStun         SelfStunRule
	NoBoss           bool
	MaxMarks         int
	RepeatChance     float64
	Buffs            []*BuffSpec
	PickOneBuff      bool
	BuffOnCaster     bool
	BuffRate         float64
	BuffRounds       int
}

func resourceCost(cost float64, maximum int) int {
	if cost <= 0 {
		return 0
	}
	if cost < 1 {
		return int(cost * float64(maximum))
	}
	return int(cost)
}

func (p *PetSkillProfile) canPay(actor *Participant) bool {
	return actor.CurrentMP >= resourceCost(p.MPCost, actor.MaxMP) && (p.HPCost <= 0 || actor.CurrentHP > resourceCost(p.HPCost, actor.MaxHP))
}

func (p *PetSkillProfile) pay(actor *Participant) map[string]interface{} {
	state := map[string]interface{}{}
	if cost := resourceCost(p.MPCost, actor.MaxMP); cost > 0 {
		actor.CurrentMP -= cost
		state["uMp"] = actor.CurrentMP
	}
	if cost := resourceCost(p.HPCost, actor.MaxHP); cost > 0 {
		actor.CurrentHP -= cost
		state["uHp"] = actor.CurrentHP
	}
	return state
}

func (p *PetSkillProfile) multiplierFor(actor *Participant, roll float64) float64 {
	multiplier := p.Multiplier
	if p.MultiplierChance > 0 && roll*100 >= p.MultiplierChance {
		multiplier = 1
	}
	share := 100.0
	if actor.MaxHP > 0 {
		share = float64(actor.CurrentHP) * 100 / float64(actor.MaxHP)
	}
	best := 101.0
	for _, step := range p.LowHP {
		if share <= step.BelowPct && step.BelowPct < best {
			best, multiplier = step.BelowPct, step.Multiplier
		}
	}
	return multiplier
}
