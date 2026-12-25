// Applies Phat Hy Thuat (+pct% Attack, MagicAttack, Speed and EffStats) at most once per battle (FIX_63 R1).
package combat

import "mcgame-server/internal/domain/stats"

func (p *Participant) ApplyPetPairPassive() bool {
	if p == nil || p.BattlePetPairApplied || p.BattlePetPairPct <= 0 {
		return false
	}
	pct := p.BattlePetPairPct
	p.Attack += p.Attack * pct / 100
	p.MagicAttack += p.MagicAttack * pct / 100
	p.Speed += p.Speed * pct / 100
	p.EffStats.Set(stats.PropPhysAtk, int64(p.Attack))
	p.EffStats.Set(stats.PropMagAtk, int64(p.MagicAttack))
	p.EffStats.Set(stats.PropSpeed, int64(p.Speed))
	p.BattlePetPairApplied = true
	return true
}
