// FIX_75 Part C helper resolving the visual effect ID for a damage-over-time tick source.
package combat

const (
	defaultTickPoisonEffectID = 2080130000409
	defaultTickFireEffectID   = 2080130000420
	defaultTickFallbackID     = 2080130000008
)

func resolveTickEffectID(e *StatusEffect) int {
	if e == nil {
		return 0
	}
	if e.Buff != nil && e.Buff.TickEffID > 0 {
		return e.Buff.TickEffID
	}
	if e.TickEffID > 0 {
		return e.TickEffID
	}
	switch e.Type {
	case StatusPoison:
		return defaultTickPoisonEffectID
	case StatusFire:
		return defaultTickFireEffectID
	default:
		return defaultTickFallbackID
	}
}
