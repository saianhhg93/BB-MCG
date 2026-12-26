// FIX_75 Part C tests: DoT tick visual effects for poison, fire, bleed, custom buff, default,
// largest-loss selection, tie-breaking, immunity/death-save/MP-only suppression, and lethal DoT.
package combat

import "testing"

func newTickTestActor(hp int) (*Battle, *Participant) {
	b := NewBattle(BattleTypePVE, 1)
	b.Start()
	p := NewParticipant("1", "Hero", SidePlayer, false)
	p.EntityType, p.EntityID, p.Position = ParticipantTypeCharacter, 1, 10
	p.MaxHP, p.CurrentHP, p.MaxMP, p.CurrentMP, p.IsAlive = 1000, hp, 500, 500, true
	b.AddParticipant(p)
	return b, p
}

func TestFIX75C_TickEffectsSourcesAndPriority(t *testing.T) {
	cases := []struct {
		name string
		eff  *StatusEffect
		want int
	}{
		{"poison", NewStatusEffect(StatusPoison, 2, 0, "e"), 2080130000409},
		{"fire", NewStatusEffect(StatusFire, 2, 40, "e"), 2080130000420},
		{"bleed_buff", &StatusEffect{Type: StatusNormal, Duration: 2, SourceID: "e", TickHP: -80, Buff: &BuffSpec{ID: 317, TickEffID: 2080130000441, TickHP: -80}}, 2080130000441},
		{"custom_buff", &StatusEffect{Type: StatusNormal, Duration: 2, SourceID: "e", TickHP: -60, Buff: &BuffSpec{ID: 2465, TickEffID: 2080130000422, TickHP: -60}}, 2080130000422},
		{"default_buff", &StatusEffect{Type: StatusNormal, Duration: 2, SourceID: "e", TickHP: -50, Buff: &BuffSpec{ID: 99999, TickHP: -50}}, 2080130000008},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, p := newTickTestActor(1000)
			b.StatusManager.AddEffect(p.ID, tc.eff)
			tp := NewTurnProcessor(b, nil)
			acts, _ := tp.beginActorTurn(p)
			assertPlayable(t, acts)
			found := 0
			for _, a := range acts {
				if a.SourceState != nil && a.SourceState["hHp"] != nil {
					if a.SourceState["skillEff"] != tc.want {
						t.Fatalf("got skillEff=%v, want %d (state=%v)", a.SourceState["skillEff"], tc.want, a.SourceState)
					}
					found++
				}
			}
			if found != 1 {
				t.Fatalf("expected 1 dotAction with skillEff, got %d", found)
			}
		})
	}

	b2, p2 := newTickTestActor(1000)
	b2.StatusManager.AddEffect(p2.ID, NewStatusEffect(StatusPoison, 2, 0, "e"))
	b2.StatusManager.AddEffect(p2.ID, &StatusEffect{Type: StatusNormal, Duration: 2, SourceID: "e", TickHP: -120, Buff: &BuffSpec{ID: 317, TickEffID: 2080130000441, TickHP: -120}})
	acts2, _ := NewTurnProcessor(b2, nil).beginActorTurn(p2)
	if acts2[0].SourceState["skillEff"] != 2080130000441 {
		t.Fatalf("larger bleed (120) must beat poison (50), got %v", acts2[0].SourceState)
	}

	bTie, pTie := newTickTestActor(1000)
	bTie.StatusManager.AddEffect(pTie.ID, NewStatusEffect(StatusPoison, 2, 0, "e"))
	bTie.StatusManager.AddEffect(pTie.ID, NewStatusEffect(StatusFire, 2, 50, "e"))
	actsTie, _ := NewTurnProcessor(bTie, nil).beginActorTurn(pTie)
	if actsTie[0].SourceState["skillEff"] != 2080130000409 {
		t.Fatalf("equal loss tie must keep earlier source (poison), got %v", actsTie[0].SourceState)
	}
}

func TestFIX75C_TickSuppressedAndLethal(t *testing.T) {
	bImm, pImm := newTickTestActor(1000)
	bImm.StatusManager.AddEffect(pImm.ID, &StatusEffect{Type: StatusBind, Duration: 2, SourceID: "e", Buff: &BuffSpec{ID: 1628, Status: StatusBind, DamageImmune: true}})
	bImm.StatusManager.AddEffect(pImm.ID, NewStatusEffect(StatusPoison, 2, 0, "e"))
	for _, a := range func() []*BattleAction { acts, _ := NewTurnProcessor(bImm, nil).beginActorTurn(pImm); return acts }() {
		if a.SourceState != nil && a.SourceState["skillEff"] != nil {
			t.Fatalf("damage immune must not show tick skillEff: %v", a.SourceState)
		}
	}

	bSave, pSave := newTickTestActor(30)
	pSave.RebornPct = 100
	bSave.StatusManager.AddEffect(pSave.ID, NewStatusEffect(StatusPoison, 2, 0, "e"))
	for _, a := range func() []*BattleAction { acts, _ := NewTurnProcessor(bSave, nil).beginActorTurn(pSave); return acts }() {
		if a.SourceState != nil && a.SourceState["skillEff"] != nil {
			t.Fatalf("death-saved tick must not show skillEff: %v", a.SourceState)
		}
	}

	bMP, pMP := newTickTestActor(1000)
	bMP.StatusManager.AddEffect(pMP.ID, &StatusEffect{Type: StatusNormal, Duration: 2, SourceID: "e", Buff: &BuffSpec{ID: 777, TickEffID: 2080130000441, TickMP: -50}})
	for _, a := range func() []*BattleAction { acts, _ := NewTurnProcessor(bMP, nil).beginActorTurn(pMP); return acts }() {
		if a.SourceState != nil && a.SourceState["skillEff"] != nil {
			t.Fatalf("MP-only tick must not show skillEff: %v", a.SourceState)
		}
	}

	bKill, pKill := newTickTestActor(20)
	bKill.StatusManager.AddEffect(pKill.ID, NewStatusEffect(StatusPoison, 2, 0, "e"))
	killActs, _ := NewTurnProcessor(bKill, nil).beginActorTurn(pKill)
	assertPlayable(t, killActs)
	if len(killActs) < 2 || killActs[0].SourceState["skillEff"] != 2080130000409 || killActs[1].ActionType != ActionTypeDie {
		t.Fatalf("lethal poison must emit tick skillEff before ActionTypeDie, got %#v", killActs)
	}
}
