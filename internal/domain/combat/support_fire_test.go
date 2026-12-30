// A tower's support fire hits the other side only, spares pets, can kill, and respects immunity to damage.
package combat

import "testing"

func TestSupportFire(t *testing.T) {
	b, p := newTickTestActor(1000)
	turn := func() ([]*BattleAction, bool) { return NewTurnProcessor(b, nil).beginActorTurn(p) }
	turn()
	if p.CurrentHP != 1000 {
		t.Fatalf("no tower, health %d", p.CurrentHP)
	}
	b.SetSupport(SupportFire{For: p.Side, Pct: 10})
	turn()
	if p.CurrentHP != 1000 {
		t.Fatalf("own tower, health %d", p.CurrentHP)
	}
	b.SetSupport(SupportFire{For: 1 - p.Side, Pct: 10})
	if acts, can := turn(); p.CurrentHP != 900 || !can || acts[0].Damage != 100 {
		t.Fatalf("enemy tower: health %d, can act %v", p.CurrentHP, can)
	}
	p.EntityType = ParticipantTypePet
	turn()
	if p.CurrentHP != 900 {
		t.Fatalf("pet hit, health %d", p.CurrentHP)
	}
	p.EntityType = ParticipantTypeCharacter
	b.StatusManager.AddEffect(p.ID, &StatusEffect{Type: StatusNormal, Duration: 5, SourceID: "e", Buff: &BuffSpec{ID: 1, DamageImmune: true}})
	turn()
	if p.CurrentHP != 900 {
		t.Fatalf("immune but hit, health %d", p.CurrentHP)
	}
	b.StatusManager.ClearEffects(p.ID)
	p.CurrentHP = 100
	if _, can := turn(); p.IsAlive || can {
		t.Fatalf("must fall, health %d", p.CurrentHP)
	}
}
