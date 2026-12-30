// Support fire from outside the battle: in Đấu Trường Tu La a tower shoots the opponents of its own side. Every living character or creature
// of the other side loses a share of its full health at the start of its turn; pets are spared.
package combat

type SupportFire struct {
	For Side
	Pct int
}

func (b *Battle) SetSupport(fire SupportFire) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.support = fire
}

func (b *Battle) Support() SupportFire {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.support
}

func (b *Battle) supportDamage(p *Participant) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.support.Pct <= 0 || p.Side == b.support.For || p.EntityType == ParticipantTypePet {
		return 0
	}
	return max(p.MaxHP*b.support.Pct/100, 1)
}
