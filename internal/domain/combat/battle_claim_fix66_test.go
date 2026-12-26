package combat

import (
	"sync"
	"testing"
)

func TestFIX66A_ClaimBattleEndGuardsReplayAndOutsider(t *testing.T) {
	b := NewBattle(BattleTypePVE, 1)
	b.AddParticipant(&Participant{
		ID:         "p1",
		Name:       "Hero",
		Side:       SidePlayer,
		EntityType: ParticipantTypeCharacter,
		EntityID:   42,
		IsAlive:    true,
	})

	if allowed, first := b.ClaimBattleEnd(42); allowed || first {
		t.Fatalf("active battle must reject ClaimBattleEnd: allowed=%v first=%v", allowed, first)
	}

	b.End(&BattleResult{WinnerSide: SidePlayer})

	if allowed, first := b.ClaimBattleEnd(999); allowed || first {
		t.Fatalf("outsider must be rejected: allowed=%v first=%v", allowed, first)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	firstCount := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			allowed, first := b.ClaimBattleEnd(42)
			if !allowed {
				t.Errorf("participant must be allowed")
			}
			if first {
				mu.Lock()
				firstCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if firstCount != 1 {
		t.Fatalf("concurrent ClaimBattleEnd returned firstClaim=true %d times, want 1", firstCount)
	}
}
