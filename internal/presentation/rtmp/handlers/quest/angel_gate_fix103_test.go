// FIX_103 Part B RED tests verifying TakeQuest and TakeBuildQuest reject type-12 quests without a valid offer.
package quest

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	appangel "mcgame-server/internal/application/angel"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type angelRPCMemDaily struct {
	mu   sync.Mutex
	used map[string]int
}

func (d *angelRPCMemDaily) key(charID int64, itemID int, day time.Time) string {
	return fmt.Sprintf("%d:%d:%s", charID, itemID, day.Format("2006-01-02"))
}

func (d *angelRPCMemDaily) ConsumeDailyUse(_ context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, itemID, day)
	if d.used[k] >= limit {
		return false, nil
	}
	d.used[k]++
	return true, nil
}

func (d *angelRPCMemDaily) RefundDailyUse(_ context.Context, charID int64, itemID int, day time.Time, amount int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, itemID, day)
	d.used[k] -= amount
	return nil
}

func (d *angelRPCMemDaily) GetDailyUse(_ context.Context, charID int64, itemID int, day time.Time) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.used[d.key(charID, itemID, day)], nil
}

func TestFIX103B_TakeQuestAndTakeBuildQuestBlockType12WithoutOffer(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	b1, _ := json.Marshal(models.QuestTemplate{
		ID: 9000, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-3",
		MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 304,
		AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all",
	})
	b2, _ := json.Marshal(models.QuestTemplate{
		ID: 9012, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-1",
		MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 272,
		AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all",
	})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{b1, b2})

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)
	char := domainchar.NewCharacter(uuid.New(), "GuardHero", 1, 0)
	char.ID = 1
	char.Level = 30
	charRepo := &lifecycleTestCharacterRepo{char: char}
	qRepo := newLifecycleTestQuestRepo()
	daily := &angelRPCMemDaily{used: map[string]int{}}

	angelSvc := appangel.NewService(appangel.Deps{
		Data: gd, Quests: qRepo, Daily: daily, NowFn: func() time.Time { return now }, Roll: func(int) int { return 0 }, Logger: zap.NewNop(),
	})
	angelSvc.SetEncounterRate(100)

	questSvc := appquest.NewService(qRepo, zap.NewNop())
	questSvc.SetGameDataManager(gd)
	questSvc.SetCharacterRepository(charRepo)
	questSvc.SetAngelQuestGate(angelSvc)

	h := NewHandler(questSvc, zap.NewNop())
	h.SetGameDataManager(gd)
	conn := infrartmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("1")
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn}

	res, err := h.TakeQuest(ctx, []interface{}{float64(9000), float64(0)})
	if err != nil {
		t.Fatalf("TakeQuest err: %v", err)
	}
	if m, ok := res.(map[string]interface{}); !ok || m["flag"] != false {
		t.Fatalf("TakeQuest(9000) without offer must return flag=false, got %#v", res)
	}

	res2, err := h.TakeBuildQuest(ctx, []interface{}{map[string]interface{}{"id": float64(9000), "nid": float64(0)}})
	if err != nil {
		t.Fatalf("TakeBuildQuest err: %v", err)
	}
	if m, ok := res2.(map[string]interface{}); !ok || m["flag"] != false {
		t.Fatalf("TakeBuildQuest(9000) without offer must return flag=false, got %#v", res2)
	}

	angelSvc.OnWildBattleVictory(ctx.Context, []int64{1}, []int{30})
	res3, _ := h.TakeQuest(ctx, []interface{}{float64(9000), float64(0)})
	if m, ok := res3.(map[string]interface{}); !ok || m["flag"] != false {
		t.Fatalf("TakeQuest(9000) with offer 9012 must return flag=false, got %#v", res3)
	}

	now = now.Add(appangel.OfferTTL + time.Second)
	res4, _ := h.TakeBuildQuest(ctx, []interface{}{map[string]interface{}{"id": float64(9012), "nid": float64(0)}})
	if m, ok := res4.(map[string]interface{}); !ok || m["flag"] != false {
		t.Fatalf("TakeBuildQuest(9012) with expired offer must return flag=false, got %#v", res4)
	}

	if used, _ := daily.GetDailyUse(ctx.Context, 1, appangel.DailyCounterKey, gametime.StartOfDay(now)); used != 0 {
		t.Fatalf("rejected direct RPC calls must consume 0 daily turns, got %d", used)
	}
}
