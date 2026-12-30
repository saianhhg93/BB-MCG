// FIX_103 R1 tests guarding in-battle accept rejection and active type-12 suppression before AfterBattle menu push.
package angel

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	appangel "mcgame-server/internal/application/angel"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func setupAngelHandlerR1(t *testing.T) (*Handler, *appangel.Service, *memAngelQuestRepo, *memAngelDaily, *rtmp.Connection, *spyTransport, *spyAcceptedPusher, time.Time) {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	b, _ := json.Marshal(models.QuestTemplate{
		ID: 9012, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-1",
		MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 272,
		AwardExpRe: -1, MoneyType: 2, Gender: 2, ReqClass: "all",
		StartText: "Ta là Thiên Sứ Eva!",
	})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{b})

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)
	char := domainchar.NewCharacter(uuid.New(), "Hero", 1, 0)
	char.ID = 77
	char.Level = 30
	charRepo := &memAngelCharRepo{char: char}
	qRepo := newMemAngelQuestRepo()
	daily := &memAngelDaily{used: map[string]int{}}

	angelSvc := appangel.NewService(appangel.Deps{
		Data: gd, Quests: qRepo, Daily: daily, NowFn: func() time.Time { return now }, Roll: func(int) int { return 0 }, Logger: zap.NewNop(),
	})
	angelSvc.SetEncounterRate(100)

	questSvc := appquest.NewService(qRepo, zap.NewNop())
	questSvc.SetGameDataManager(gd)
	questSvc.SetCharacterRepository(charRepo)
	questSvc.SetAngelQuestGate(angelSvc)

	srv := rtmp.NewServer(config.RTMPConfig{}, zap.NewNop(), rtmp.NewRPCDispatcher(zap.NewNop()))
	conn := rtmp.NewConnection(77, nil, nil, zap.NewNop())
	tr := &spyTransport{}
	conn.SetTransport(tr)
	conn.SetCharacter("77")
	conn.SetSceneInfo(40, 77)
	srv.RegisterConnection(conn)

	pusher := &spyAcceptedPusher{}
	h := NewHandler(Deps{
		Angel: angelSvc, Quests: questSvc, Callbacks: pusher, Data: gd, Server: srv, Logger: zap.NewNop(),
	})
	return h, angelSvc, qRepo, daily, conn, tr, pusher, now
}

func TestFIX103R1_Item5_AcceptScriptInBattleRejectedAndOfferKept(t *testing.T) {
	h, angelSvc, qRepo, daily, conn, tr, pusher, now := setupAngelHandlerR1(t)
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "77", Connection: conn}

	angelSvc.OnWildBattleVictory(ctx.Context, []int64{77}, []int{30})
	conn.SetBattleID("b-active")

	if !h.Script(ctx, 77, "angel_accept_9012") {
		t.Fatal("angel_accept_9012 must be handled")
	}
	if pusher.calls != 0 {
		t.Fatal("accepting during active battle must NOT succeed")
	}
	if len(qRepo.active) != 0 {
		t.Fatal("quest must NOT be saved when rejected in battle")
	}
	if daily.used[daily.key(77, appangel.DailyCounterKey, gametime.StartOfDay(now))] != 0 {
		t.Fatal("rejected in-battle accept must NOT consume daily turn")
	}
	cbs := tr.snapshot()
	if len(cbs) == 0 || cbs[0].method != "onSystemMidMsg" || !strings.Contains(cbs[0].args[0].(string), "trận đấu") {
		t.Fatalf("expected onSystemMidMsg warning about battle, got %+v", cbs)
	}
	if kept, ok := angelSvc.PeekOffer(77); !ok || kept.QuestID != 9012 {
		t.Fatalf("rejected in-battle accept must keep offer 9012, got %+v (%v)", kept, ok)
	}

	conn.ClearBattle()
	if !h.Script(ctx, 77, "angel_accept_9012") {
		t.Fatal("retry angel_accept_9012 must be handled")
	}
	if pusher.calls != 1 || pusher.questID != 9012 {
		t.Fatalf("expected retry accept after battle to succeed, got calls=%d qid=%d", pusher.calls, pusher.questID)
	}
}

func TestFIX103R1_Item6_ActiveType12AddedBeforeAfterBattleSuppressesMenu(t *testing.T) {
	h, angelSvc, qRepo, _, conn, tr, _, _ := setupAngelHandlerR1(t)

	conn.SetBattleID("b1")
	angelSvc.OnWildBattleVictory(context.Background(), []int64{77}, []int{30})

	active := domainquest.NewQuestProgress(77, 9012, nil)
	if err := qRepo.Save(context.Background(), active); err != nil {
		t.Fatal(err)
	}

	conn.ClearBattle()
	h.AfterBattle(context.Background(), 77)
	if cbs := tr.snapshot(); len(cbs) != 0 {
		t.Fatalf("menu must NOT be sent when player already has an active type-12 quest, got %+v", cbs)
	}
}
