// FIX_80A Part C test (Q9): Desert Treasure quests cannot be finished outside an active run or from another map.
package quest

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appquest "mcgame-server/internal/application/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap/zaptest"
)

type q9DungeonRepo struct {
	runs map[int64]*dungeonrun.Run
}

func (r *q9DungeonRepo) CreateRun(_ context.Context, d string, l int64, ch, diff int, st, en time.Time, mids []int64) (int64, error) {
	id := int64(len(r.runs) + 1)
	run := &dungeonrun.Run{ID: id, Dungeon: d, LeaderID: l, ChannelID: ch, Difficulty: diff, StartedAt: st, EndAt: en, Status: dungeonrun.RunStatusActive, Members: map[int64]*dungeonrun.Member{}}
	for i, mid := range mids {
		run.Members[mid] = &dungeonrun.Member{RunID: id, CharacterID: mid, JoinOrder: i + 1, Status: dungeonrun.MemberStatusIn, RewardState: dungeonrun.RewardStateNone}
	}
	r.runs[id] = run
	return id, nil
}
func (r *q9DungeonRepo) ListActiveRuns(context.Context) ([]*dungeonrun.Run, error) { return nil, nil }
func (r *q9DungeonRepo) UpdateProgress(context.Context, int64, dungeonrun.Progress) (bool, error) {
	return true, nil
}
func (r *q9DungeonRepo) MarkMemberLeft(context.Context, int64, int64) (bool, int64, bool, error) {
	return true, 0, true, nil
}
func (r *q9DungeonRepo) SetLeader(context.Context, int64, int64) (bool, error) { return true, nil }
func (r *q9DungeonRepo) EndRun(context.Context, int64) (bool, error)           { return true, nil }
func (r *q9DungeonRepo) SetMemberPendingReward(context.Context, int64, int64, dungeonrun.PendingReward) (bool, error) {
	return true, nil
}
func (r *q9DungeonRepo) ClaimMemberReward(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (r *q9DungeonRepo) SetMemberDailyReward(ctx context.Context, runID, charID int64, rw dungeonrun.PendingReward, _ string) (bool, error) {
	return r.SetMemberPendingReward(ctx, runID, charID, rw)
}
func (r *q9DungeonRepo) ListDailyRewarded(context.Context, string, string, []int64) ([]int64, error) {
	return nil, nil
}
func (r *q9DungeonRepo) RevertMemberRewardPending(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (r *q9DungeonRepo) ListPendingRewards(context.Context, int64) ([]dungeonrun.PendingRewardRecord, error) {
	return nil, nil
}

func TestValidateDungeonQuestFinish_RequiresRunAndSameMap(t *testing.T) {
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)
	rawQ, _ := json.Marshal(models.QuestTemplate{ID: 1457, Name: "Kho Báu Đại Mạc (1)", Type: 6, StartNPC: 190, FinishNPC: 190})
	rawNPC, _ := json.Marshal(models.NpcTemplate{ID: 190, Name: "Thủ Hoang Nhân Tầng 1", PosMapID: 500})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{rawQ})
	_ = gd.GetCache().LoadTable(models.TableNpc, []json.RawMessage{rawNPC})

	dSvc := dungeonrun.NewService(&q9DungeonRepo{runs: map[int64]*dungeonrun.Run{}})
	questSvc := appquest.NewService(nil, logger)
	questSvc.SetGameDataManager(gd)
	h := NewHandler(questSvc, logger)
	h.SetGameDataManager(gd)
	h.SetDungeonRuns(dSvc)

	connTown := infrartmp.NewConnection(1, nil, nil, logger)
	connTown.SetSceneInfo(9, 1)
	ctxTown := &infrartmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: connTown}
	if _, ok := h.validateDungeonQuestFinish(ctxTown, 1, 1457); ok {
		t.Fatal("must reject FinishQuest(1457) outside active run / from town")
	}

	spec, _ := dungeonrun.SpecByKey(dungeonrun.DesertTreasureKey)
	_, _ = dSvc.CreateRun(context.Background(), spec, 1, 1, 1, []int64{1})
	if _, ok := h.validateDungeonQuestFinish(ctxTown, 1, 1457); ok {
		t.Fatal("must reject FinishQuest(1457) when player is in map 9 instead of 500")
	}

	conn500 := infrartmp.NewConnection(2, nil, nil, logger)
	conn500.SetSceneInfo(500, 1)
	ctx500 := &infrartmp.RPCContext{Context: context.Background(), ConnID: 2, CharacterID: "1", Connection: conn500}
	if msg, ok := h.validateDungeonQuestFinish(ctx500, 1, 1457); !ok {
		t.Fatalf("expected FinishQuest(1457) allowed on map 500 in active run, got msg=%s", msg)
	}
}
