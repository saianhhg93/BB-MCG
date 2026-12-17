// Regression tests for timeout finalization, end marker encoding, deadline re-arming, and callback deduplication.
package battle

import (
	"context"
	"sync"
	"testing"
	"time"

	"mcgame-server/internal/domain/combat"

	"go.uber.org/zap/zaptest"
)

type spySender struct {
	mu    sync.Mutex
	calls []sentCall
}

type sentCall struct {
	method string
	args   []interface{}
}

func (s *spySender) SendCallback(method string, args ...interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, sentCall{method: method, args: args})
	return nil
}

func (s *spySender) countMethod(method string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, c := range s.calls {
		if c.method == method {
			count++
		}
	}
	return count
}

func (s *spySender) lastCall(method string) (sentCall, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.calls) - 1; i >= 0; i-- {
		if s.calls[i].method == method {
			return s.calls[i], true
		}
	}
	return sentCall{}, false
}

func newTimeoutTestBattle(bType combat.BattleType) *combat.Battle {
	b := combat.NewBattle(bType, 1)
	b.Start()
	p := combat.NewParticipant("1", "Hero", combat.SidePlayer, false)
	p.EntityType = combat.ParticipantTypeCharacter
	p.EntityID = 1
	p.IsAlive = true
	b.AddParticipant(p)
	e := combat.NewParticipant("npc_1", "Slime", combat.SideEnemy, true)
	e.EntityType = combat.ParticipantTypeCreature
	e.EntityID = 100
	e.IsAlive = true
	b.AddParticipant(e)
	return b
}

func TestCheckTurnTimeouts_EndsBattleDeduplicatesAndEncodesEndAction(t *testing.T) {
	cases := []struct {
		name       string
		winner     combat.Side
		playerFled bool
		wantResult int
	}{
		{name: "player_loss", winner: combat.SideEnemy, playerFled: false, wantResult: 0},
		{name: "player_win", winner: combat.SidePlayer, playerFled: false, wantResult: 1},
		{name: "player_fled", winner: combat.SideEnemy, playerFled: true, wantResult: 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newMockBattleRepo()
			finisher := &mockBattleFinisher{}
			handler := TurnTimeoutHandlerFunc(func(_ context.Context, _ *combat.Battle, _ string) (*combat.RoundResult, error) {
				return &combat.RoundResult{
					Round:       1,
					BattleEnded: true,
					Winner:      tc.winner,
					PlayerFled:  tc.playerFled,
				}, nil
			})
			svc := NewService(repo, handler, DefaultConfig(), zaptest.NewLogger(t))
			svc.SetBattleFinisher(finisher)

			b := newTimeoutTestBattle(combat.BattleTypePVE)
			sender := &spySender{}
			b.AddWatcher(sender)
			repo.Store(b)

			svc.SetTurnDeadlineWithDuration(b.ID, "1", -time.Second, sender)
			svc.checkTurnTimeouts(context.Background())

			if finisher.calls() != 1 {
				t.Fatalf("expected EndBattle called once, got %d", finisher.calls())
			}
			if b.IsActive() {
				t.Fatalf("expected battle to be ended")
			}
			if !b.IsRoundComplete() {
				t.Fatalf("expected round marked complete on timeout battle end")
			}
			if svc.GetRemainingTime(b.ID, "1") != 0 {
				t.Fatalf("expected battle deadlines cleared after end")
			}
			if got := sender.countMethod("onBattlePlayList"); got != 1 {
				t.Fatalf("expected onBattlePlayList sent once to watcher/conn, got %d", got)
			}
			if got := sender.countMethod("onSetCharState"); got != 1 {
				t.Fatalf("expected onSetCharState sent once, got %d", got)
			}
			call, ok := sender.lastCall("onBattlePlayList")
			if !ok || len(call.args) < 1 {
				t.Fatalf("missing onBattlePlayList payload")
			}
			rounds := call.args[0].([]interface{})
			lastRound := rounds[len(rounds)-1].([]map[string]interface{})
			if lastRound[0]["type"] != 0 || lastRound[0]["result"] != tc.wantResult {
				t.Fatalf("unexpected end marker: got type=%v result=%v, want type=0 result=%d",
					lastRound[0]["type"], lastRound[0]["result"], tc.wantResult)
			}
		})
	}
}

func TestCheckTurnTimeouts_RearmsDeadlineWhenBattleContinues(t *testing.T) {
	repo := newMockBattleRepo()
	handler := TurnTimeoutHandlerFunc(func(_ context.Context, b *combat.Battle, _ string) (*combat.RoundResult, error) {
		return &combat.RoundResult{Round: b.CurrentRound, BattleEnded: false}, nil
	})
	cfg := DefaultConfig()
	svc := NewService(repo, handler, cfg, zaptest.NewLogger(t))

	b := newTimeoutTestBattle(combat.BattleTypePVE)
	sender := &spySender{}
	repo.Store(b)
	svc.SetTurnDeadlineWithDuration(b.ID, "1", -time.Second, sender)

	svc.checkTurnTimeouts(context.Background())

	if rem := svc.GetRemainingTime(b.ID, "1"); rem <= 0 {
		t.Fatalf("expected deadline re-armed for active player, got %v", rem)
	}
	if svc.GetStats().ProcessedRounds != 1 {
		t.Fatalf("expected ProcessedRounds incremented to 1, got %d", svc.GetStats().ProcessedRounds)
	}
	if got := sender.countMethod("onBattlePlayList"); got != 1 {
		t.Fatalf("expected onBattlePlayList sent via fallback conn when no watchers, got %d", got)
	}
}

func TestProcessPendingRound_FinalizesAndRearms(t *testing.T) {
	repo := newMockBattleRepo()
	finisher := &mockBattleFinisher{}
	ended := false
	handler := TurnTimeoutHandlerFunc(func(_ context.Context, b *combat.Battle, _ string) (*combat.RoundResult, error) {
		return &combat.RoundResult{Round: b.CurrentRound, BattleEnded: ended, Winner: combat.SidePlayer}, nil
	})
	svc := NewService(repo, handler, DefaultConfig(), zaptest.NewLogger(t))
	svc.SetBattleFinisher(finisher)

	b := newTimeoutTestBattle(combat.BattleTypePVP)
	watcher := &spySender{}
	b.AddWatcher(watcher)
	repo.Store(b)

	if err := svc.ProcessPendingRound(context.Background(), b, "1"); err != nil {
		t.Fatalf("ProcessPendingRound error: %v", err)
	}
	if rem := svc.GetRemainingTime(b.ID, "1"); rem <= 0 || rem > DefaultPVPTurnTimeout {
		t.Fatalf("expected PVP deadline re-armed up to %v, got %v", DefaultPVPTurnTimeout, rem)
	}

	ended = true
	if err := svc.ProcessPendingRound(context.Background(), b, "1"); err != nil {
		t.Fatalf("ProcessPendingRound final error: %v", err)
	}
	if finisher.calls() != 1 || b.IsActive() {
		t.Fatalf("expected battle finalized on ended round")
	}
	if svc.GetRemainingTime(b.ID, "1") != 0 {
		t.Fatalf("expected deadlines cleared when battle ended")
	}
}
