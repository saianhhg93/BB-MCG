// Open-sourced by BaoLT

// Status effect system for battle participants.
// Defines effect types, their behaviors, and tick processing.
// Matches client-side status effect constants from Battle.as.
package combat

import (
	"math/rand"
)

type StatusEffectType int

const (
	StatusNormal    StatusEffectType = 0
	StatusDefence   StatusEffectType = 1
	StatusDizzy     StatusEffectType = 10
	StatusConfusion StatusEffectType = 20
	StatusSleep     StatusEffectType = 30
	StatusPoison    StatusEffectType = 40
	StatusFire      StatusEffectType = 50
	StatusIce       StatusEffectType = 60
	StatusLight     StatusEffectType = 70
	StatusSilence   StatusEffectType = 80
	StatusRebellion StatusEffectType = 90
	StatusStone     StatusEffectType = 100
	StatusBind      StatusEffectType = 120
)

type StatusEffect struct {
	Type          StatusEffectType
	Duration      int
	Power         int
	SourceID      string
	StackCount    int
	MaxStacks     int
	Buff          *BuffSpec
	IconID        int
	TickEffID     int
	TickHP        int
	TickCap       int
	ShieldHits    int
	ShieldPower   int
	GuardTargetID string
}

func NewStatusEffect(effectType StatusEffectType, duration int, power int, sourceID string) *StatusEffect {
	return &StatusEffect{
		Type:       effectType,
		Duration:   duration,
		Power:      power,
		SourceID:   sourceID,
		StackCount: 1,
	}
}

func (e *StatusEffect) Tick() bool {
	e.Duration--
	return e.Duration <= 0
}

func (e *StatusEffect) IsExpired() bool {
	return e.Duration <= 0
}

func (e *StatusEffect) CanAct() bool {
	switch e.Type {
	case StatusDizzy, StatusSleep, StatusStone, StatusBind:
		return false
	default:
		return true
	}
}

func (e *StatusEffect) CanUseSkill() bool {
	switch e.Type {
	case StatusDizzy, StatusSleep, StatusStone, StatusSilence, StatusBind:
		return false
	default:
		return true
	}
}

func (e *StatusEffect) GetDamageOverTime(maxHP int) int {
	if e.Buff != nil {
		return 0
	}
	switch e.Type {
	case StatusPoison:
		return maxHP * 5 / 100
	case StatusFire:
		return e.Power
	default:
		return 0
	}
}

func (e *StatusEffect) GetSpeedModifier() float64 {
	switch e.Type {
	case StatusIce:
		return 0.5
	default:
		return 1.0
	}
}

func (e *StatusEffect) GetAccuracyModifier() float64 {
	switch e.Type {
	case StatusLight:
		return 0.7
	default:
		return 1.0
	}
}

func (e *StatusEffect) ToDTO() map[string]interface{} {
	return map[string]interface{}{
		"type":     int(e.Type),
		"duration": e.Duration,
		"power":    e.Power,
		"stacks":   e.StackCount,
	}
}

type StatusEffectManager struct {
	effects map[string][]*StatusEffect
}

func NewStatusEffectManager() *StatusEffectManager {
	return &StatusEffectManager{
		effects: make(map[string][]*StatusEffect),
	}
}

func (m *StatusEffectManager) AddEffect(participantID string, effect *StatusEffect) int {
	existing := m.effects[participantID]

	for _, e := range existing {
		if e.sameKind(effect) {
			shown := e.icon()
			e.refresh(effect)
			if effect.Buff != nil && effect.Buff.StackingDamageDealtPct > 0 {
				e.StackCount = 0
				e.Duration = effect.Duration
				e.MaxStacks = effect.MaxStacks
			} else {
				if effect.Duration > e.Duration {
					e.Duration = effect.Duration
				}
				if effect.Power > e.Power {
					e.Power = effect.Power
				}
				e.StackCount++
			}
			if shown != e.icon() {
				return shown
			}
			return 0
		}
	}

	m.effects[participantID] = append(existing, effect)
	return 0
}

func (m *StatusEffectManager) RemoveEffect(participantID string, effectType StatusEffectType) {
	existing := m.effects[participantID]
	filtered := make([]*StatusEffect, 0)

	for _, e := range existing {
		if e.Type != effectType {
			filtered = append(filtered, e)
		}
	}

	m.effects[participantID] = filtered
}

func (m *StatusEffectManager) ClearEffects(participantID string) {
	delete(m.effects, participantID)
}

func (m *StatusEffectManager) GetEffects(participantID string) []*StatusEffect {
	return m.effects[participantID]
}

func (m *StatusEffectManager) HasEffect(participantID string, effectType StatusEffectType) bool {
	for _, e := range m.effects[participantID] {
		if e.Type == effectType {
			return true
		}
	}
	return false
}

func (m *StatusEffectManager) CanAct(participantID string) bool {
	for _, e := range m.effects[participantID] {
		if !e.CanAct() {
			return false
		}
	}
	return true
}

func (m *StatusEffectManager) CanUseSkill(participantID string) bool {
	for _, e := range m.effects[participantID] {
		if !e.CanUseSkill() {
			return false
		}
	}
	return true
}

func (m *StatusEffectManager) GetSpeedModifier(participantID string) float64 {
	modifier := 1.0
	for _, e := range m.effects[participantID] {
		modifier *= e.GetSpeedModifier()
	}
	return modifier
}

func (m *StatusEffectManager) GetAccuracyModifier(participantID string) float64 {
	modifier := 1.0
	for _, e := range m.effects[participantID] {
		modifier *= e.GetAccuracyModifier()
	}
	return modifier
}

func (m *StatusEffectManager) ProcessTurnStart(participantID string, p *Participant) *TurnStartResult {
	result := &TurnStartResult{
		CanAct:       true,
		CanUseSkills: true,
		DamageTaken:  0,
		WokeUp:       false,
	}

	effects := m.effects[participantID]
	remaining := make([]*StatusEffect, 0)
	maxLoss, maxTickEff := 0, 0

	for _, e := range effects {
		if !e.CanAct() {
			result.CanAct = false
			result.BlockingEffect = e.Type
		}
		if !e.CanUseSkill() {
			result.CanUseSkills = false
		}

		dot := e.GetDamageOverTime(p.MaxHP)
		if dot > 0 {
			result.DamageTaken += dot
			if dot > maxLoss {
				maxLoss = dot
				maxTickEff = resolveTickEffectID(e)
			}
		}

		result.SpeedModifier *= e.GetSpeedModifier()
		result.AccuracyModifier *= e.GetAccuracyModifier()

		hpDelta := e.hpTick(p)
		result.HPChange += hpDelta
		if hpDelta < 0 && -hpDelta > maxLoss {
			maxLoss = -hpDelta
			maxTickEff = resolveTickEffectID(e)
		}
		result.MPChange += e.mpTick(p)
		result.Cleanse = result.Cleanse || (e.Buff != nil && rand.Float64()*100 < e.Buff.CleansePerTurn)
		if e.Buff != nil && e.Buff.StackingDamageDealtPct > 0 && e.Duration > 0 {
			if e.MaxStacks <= 0 || e.StackCount < e.MaxStacks {
				e.StackCount++
			}
		}

		if e.endsAfterTick() {
			result.Ended = append(result.Ended, e)
		} else {
			remaining = append(remaining, e)
		}
	}

	result.TickEffID = maxTickEff
	m.effects[participantID] = remaining
	return result
}

func (m *StatusEffectManager) OnDamageTaken(participantID string, damage int) bool {
	effects := m.effects[participantID]
	wokeUp := false

	for _, e := range effects {
		if e.Type == StatusSleep && damage > 0 {
			e.Duration = 0
			wokeUp = true
		}
	}

	if wokeUp {
		m.RemoveEffect(participantID, StatusSleep)
	}

	return wokeUp
}

func (m *StatusEffectManager) GetAllEffectsDTO() map[string][]map[string]interface{} {
	result := make(map[string][]map[string]interface{})

	for pid, effects := range m.effects {
		dtos := make([]map[string]interface{}, len(effects))
		for i, e := range effects {
			dtos[i] = e.ToDTO()
		}
		result[pid] = dtos
	}

	return result
}

type TurnStartResult struct {
	CanAct           bool
	CanUseSkills     bool
	DamageTaken      int
	TickEffID        int
	WokeUp           bool
	BlockingEffect   StatusEffectType
	SpeedModifier    float64
	AccuracyModifier float64
	HPChange         int
	MPChange         int
	Cleanse          bool
	Ended            []*StatusEffect
}

func NewTurnStartResult() *TurnStartResult {
	return &TurnStartResult{
		CanAct:           true,
		CanUseSkills:     true,
		SpeedModifier:    1.0,
		AccuracyModifier: 1.0,
	}
}

func GetStatusEffectName(effectType StatusEffectType) string {
	switch effectType {
	case StatusNormal:
		return "Normal"
	case StatusDefence:
		return "Defending"
	case StatusDizzy:
		return "Stunned"
	case StatusConfusion:
		return "Confused"
	case StatusSleep:
		return "Asleep"
	case StatusPoison:
		return "Poisoned"
	case StatusFire:
		return "Burning"
	case StatusIce:
		return "Frozen"
	case StatusLight:
		return "Blinded"
	case StatusSilence:
		return "Silenced"
	case StatusRebellion:
		return "Berserk"
	case StatusStone:
		return "Petrified"
	case StatusBind:
		return "Bind"
	default:
		return "Unknown"
	}
}
