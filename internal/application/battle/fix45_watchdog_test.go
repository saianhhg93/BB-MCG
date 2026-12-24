// FIX_45 regression tests: a battle can never stay frozen. Covers the lost playback acknowledgement,
// missing deadlines, panicking rounds, stale battles, a dead owner with a living pet, real rounds
// with control effects, and commands racing the timeout ticker.
package battle

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

func fix45Battle(playerHP, petHP int) *combat.Battle {
	b := combat.NewBattle(combat.BattleTypePVE, 1)
	b.Start()
	add := func(id string, side combat.Side, kind combat.ParticipantType, entity int64, position, hp int, npc bool) *combat.Participant {
		p := combat.NewParticipant(id, id, side, npc)
		p.EntityType, p.EntityID, p.Position = kind, entity, position
		p.MaxHP, p.CurrentHP, p.IsAlive = 100000, hp, hp > 0
		p.Attack, p.Defense, p.Hit, p.Speed, p.Level = 10, 500, 1000, 100-position, 50
		b.AddParticipant(p)
		return p
	}
	add("1", combat.SidePlayer, combat.ParticipantTypeCharacter, 1, 10, playerHP, false)
	add("pet_9", combat.SidePlayer, combat.ParticipantTypePet, 9, 15, petHP, false).OwnerID = 1
	add("npc_1", combat.SideEnemy, combat.ParticipantTypeCreature, 100, 0, 100000, true)
	add("npc_2", combat.SideEnemy, combat.ParticipantTypeCreature, 101, 1, 100000, true)
	return b
}

func fix45Service(handler TurnTimeoutHandler) (*Service, *mockBattleRepo) {
	repo := newMockBattleRepo()
	return NewService(repo, handler, DefaultConfig(), zap.NewNop()), repo
}

func lastPlaybackIsEnd(t *testing.T, sender *spySender) bool {
	t.Helper()
	call, ok := sender.lastCall("onBattlePlayList")
	if !ok {
		return false
	}
	rounds := call.args[0].([]interface{})
	last := rounds[len(rounds)-1].([]map[string]interface{})
	return last[0]["end"] == true
}

func TestFix45LostPlaybackAckStillAdvancesManyRounds(t *testing.T) {
	svc, repo := fix45Service(NewTimeoutHandler(zap.NewNop()))
	b := fix45Battle(100000, 100000)
	sender := &spySender{}
	b.AddWatcher(sender)
	repo.Store(b)
	svc.ArmRound(b, 0, nil)

	for i := 0; i < 20; i++ {
		if svc.GetRemainingTime(b.ID, "1") <= 0 {
			t.Fatalf("round %d has no armed deadline", b.CurrentRound)
		}
		svc.SetTurnDeadlineWithDuration(b.ID, "1", -time.Second)
		svc.checkTurnTimeouts(context.Background())
	}
	if b.CurrentRound != 21 {
		t.Fatalf("round = %d, want 21", b.CurrentRound)
	}
	if got := sender.countMethod("onBattlePlayList"); got != 20 {
		t.Fatalf("playbacks = %d, want 20", got)
	}
}

func TestFix45DeadOwnerWithLivingPetKeepsDeadline(t *testing.T) {
	svc, repo := fix45Service(NewTimeoutHandler(zap.NewNop()))
	b := fix45Battle(0, 100000)
	repo.Store(b)
	svc.ArmRound(b, 0, nil)
	if svc.GetRemainingTime(b.ID, "1") <= 0 {
		t.Fatal("dead owner with a living pet must keep a deadline")
	}
	svc.SetTurnDeadlineWithDuration(b.ID, "1", -time.Second)
	svc.checkTurnTimeouts(context.Background())
	if b.CurrentRound != 2 || svc.GetRemainingTime(b.ID, "1") <= 0 {
		t.Fatalf("round=%d remaining=%v", b.CurrentRound, svc.GetRemainingTime(b.ID, "1"))
	}
}

func TestFix45ControlledActorsNeverStopTheBattle(t *testing.T) {
	svc, repo := fix45Service(NewTimeoutHandler(zap.NewNop()))
	b := fix45Battle(100000, 100000)
	for _, id := range []string{"1", "pet_9", "npc_1"} {
		b.StatusManager.AddEffect(id, combat.NewStatusEffect(combat.StatusDizzy, 3, 0, "npc_2"))
	}
	repo.Store(b)
	svc.ArmRound(b, 0, nil)
	for i := 0; i < 5; i++ {
		svc.SetTurnDeadlineWithDuration(b.ID, "1", -time.Second)
		svc.checkTurnTimeouts(context.Background())
	}
	if b.CurrentRound != 6 || svc.GetRemainingTime(b.ID, "1") <= 0 {
		t.Fatalf("round=%d remaining=%v", b.CurrentRound, svc.GetRemainingTime(b.ID, "1"))
	}
}

func TestFix45WatchdogRecoversBattleWithoutDeadline(t *testing.T) {
	handler := &mockTimeoutHandler{}
	svc, repo := fix45Service(handler)
	b := fix45Battle(100, 100)
	old := time.Now().Add(-time.Minute)
	b.StartedAt = &old
	sender := &spySender{}
	b.AddWatcher(sender)
	repo.Store(b)

	svc.recoverStuckBattles(context.Background())
	if handler.getTimeoutCalls() != 1 || sender.countMethod("onBattlePlayList") != 1 {
		t.Fatalf("calls=%d playbacks=%d", handler.getTimeoutCalls(), sender.countMethod("onBattlePlayList"))
	}
	if svc.GetRemainingTime(b.ID, "1") <= 0 {
		t.Fatal("watchdog must arm the next deadline")
	}
	svc.recoverStuckBattles(context.Background())
	if handler.getTimeoutCalls() != 1 {
		t.Fatal("watchdog must leave an armed battle alone")
	}
}

func TestFix45WatchdogIgnoresFreshBattle(t *testing.T) {
	handler := &mockTimeoutHandler{}
	svc, repo := fix45Service(handler)
	repo.Store(fix45Battle(100, 100))
	svc.recoverStuckBattles(context.Background())
	if handler.getTimeoutCalls() != 0 {
		t.Fatal("a battle inside its first turn must not be resolved")
	}
}

func TestFix45FailingRoundsRearmThenReleaseClients(t *testing.T) {
	cases := map[string]TurnTimeoutHandlerFunc{
		"error": func(context.Context, *combat.Battle, string) (*combat.RoundResult, error) {
			return nil, errors.New("boom")
		},
		"panic": func(context.Context, *combat.Battle, string) (*combat.RoundResult, error) { panic("boom") },
	}
	for name, handler := range cases {
		t.Run(name, func(t *testing.T) {
			svc, repo := fix45Service(handler)
			b := fix45Battle(100, 100)
			sender := &spySender{}
			b.AddWatcher(sender)
			repo.Store(b)
			for attempt := 1; attempt <= maxRoundFailures; attempt++ {
				svc.SetTurnDeadlineWithDuration(b.ID, "1", -time.Second)
				svc.checkTurnTimeouts(context.Background())
				if attempt < maxRoundFailures && svc.GetRemainingTime(b.ID, "1") <= 0 {
					t.Fatalf("attempt %d left no deadline", attempt)
				}
			}
			if b.IsActive() || repo.Count() != 0 || !lastPlaybackIsEnd(t, sender) {
				t.Fatalf("active=%v stored=%d end=%v", b.IsActive(), repo.Count(), lastPlaybackIsEnd(t, sender))
			}
		})
	}
}

func TestFix45StaleCleanupUsesActivityAndNotifies(t *testing.T) {
	svc, repo := fix45Service(nil)
	b := fix45Battle(100, 100)
	old := time.Now().Add(-time.Hour)
	b.StartedAt = &old
	b.MarkRoundProcessed()
	sender := &spySender{}
	b.AddWatcher(sender)
	repo.Store(b)

	svc.cleanupStaleBattles(context.Background())
	if !b.IsActive() {
		t.Fatal("a long battle that is still being played must not be cancelled")
	}

	idle := fix45Battle(100, 100)
	idle.StartedAt = &old
	idle.AddWatcher(sender)
	repo.Store(idle)
	svc.cleanupStaleBattles(context.Background())
	if idle.IsActive() || !lastPlaybackIsEnd(t, sender) || sender.countMethod("onSetCharState") != 1 {
		t.Fatal("an idle battle must be closed and its client released")
	}
}

func TestFix45ReconnectedWatcherReceivesPlayback(t *testing.T) {
	svc, repo := fix45Service(NewTimeoutHandler(zap.NewNop()))
	sender := &spySender{}
	svc.SetConnectionResolver(func(id string) ConnectionSender {
		if id == "1" {
			return sender
		}
		return nil
	})
	b := fix45Battle(100000, 100000)
	repo.Store(b)
	svc.SetTurnDeadlineWithDuration(b.ID, "1", -time.Second)
	svc.checkTurnTimeouts(context.Background())
	if sender.countMethod("onBattlePlayList") != 1 {
		t.Fatal("dropped watcher must be attached again")
	}
}

func TestFix45StaleDeadlineDoesNotResolveTwice(t *testing.T) {
	handler := &mockTimeoutHandler{}
	svc, repo := fix45Service(handler)
	b := fix45Battle(100, 100)
	repo.Store(b)
	svc.SetTurnDeadlineWithDuration(b.ID, "1", -time.Second)
	time.Sleep(20 * time.Millisecond)
	b.MarkRoundProcessed()
	svc.checkTurnTimeouts(context.Background())
	if handler.getTimeoutCalls() != 0 {
		t.Fatal("a deadline armed before the last round must be ignored")
	}
}

func TestFix45ConcurrentTimeoutsAndPendingRounds(t *testing.T) {
	svc, repo := fix45Service(NewTimeoutHandler(zap.NewNop()))
	b := fix45Battle(100000, 100000)
	repo.Store(b)
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for i := 0; i < 5; i++ {
				if worker%2 == 0 {
					_ = svc.ProcessPendingRound(context.Background(), b, "1")
					continue
				}
				svc.SetTurnDeadlineWithDuration(b.ID, "1", -time.Second)
				svc.checkTurnTimeouts(context.Background())
				svc.recoverStuckBattles(context.Background())
			}
		}(worker)
	}
	wg.Wait()
	if b.IsActive() && !svc.hasDeadline(b.ID) {
		t.Fatal("battle left without a deadline")
	}
}
