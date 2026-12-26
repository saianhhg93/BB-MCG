// FIX_77 Commit 5 tests (#20, #21): verifies normal monster kills yield 0 vitality,
// event monster hook records 30/31, and classifyQuestDiaryTask matches D2 type/sub_type table.
package activity

import (
	"context"
	"encoding/json"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestFIX77D3_NormalMonsterKillGivesZeroAndEventHookWorks(t *testing.T) {
	ctx := context.Background()
	repo := &stubDailyActRepo{}
	svc := NewDailyActService(repo, nil, nil, nil, zap.NewNop())
	if err := svc.OnLogin(ctx, 101); err != nil {
		t.Fatal(err)
	}
	baseVitality := repo.rec.VitalityPoints
	for i := 0; i < 100; i++ {
		if err := svc.OnMonsterKilled(ctx, 101, 999, 1); err != nil {
			t.Fatal(err)
		}
	}
	if repo.rec.VitalityPoints != baseVitality || repo.rec.TaskCounts["30"] != 0 || repo.rec.TaskCounts["31"] != 0 {
		t.Fatalf("100 normal kills must add 0 points: vitality=%d base=%d counts=%+v", repo.rec.VitalityPoints, baseVitality, repo.rec.TaskCounts)
	}
	if err := svc.RecordEventMonsterKill(ctx, 101, "30", 2); err != nil {
		t.Fatal(err)
	}
	if repo.rec.TaskCounts["30"] != 2 {
		t.Fatalf("event hook task 30 = %d, want 2", repo.rec.TaskCounts["30"])
	}
	if err := svc.RecordEventMonsterKill(ctx, 101, "5", 1); err == nil {
		t.Fatal("event hook must reject non-30/31 task")
	}
}

func TestFIX77D2_ClassifyQuestDiaryTaskTable(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	quests := []models.QuestTemplate{
		{ID: 1, Name: "Gia tộc", Type: 3},
		{ID: 2, Name: "Treo thưởng", Type: 9},
		{ID: 3, Name: "Tu hành", Type: 7, SubType: "7-6"},
		{ID: 4, Name: "Thần tu", Type: 7, SubType: "7-7"},
		{ID: 5, Name: "Bang hội", Type: 7, SubType: "7-2"},
		{ID: 6, Name: "Trị an", Type: 7, SubType: "7-4"},
		{ID: 7, Name: "Bắt Gấu Đen", Type: 7, SubType: "7-5", FinishNPC: 280},
		{ID: 8, Name: "Trừ ma", Type: 7, SubType: "7-16"},
		{ID: 9, Name: "200 vòng", Type: 7, SubType: "7-9"},
		{ID: 10, Name: "Khác", Type: 7, SubType: "7-10"},
		{ID: 11, Name: "Hồ Đông Huyền", Type: 6, FinishNPC: 280},
		{ID: 12, Name: "Tiệm thuốc", Type: 6, FinishNPC: 412},
		{ID: 13, Name: "Nông trường", Type: 6, FinishNPC: 1263},
	}
	raws := make([]json.RawMessage, 0, len(quests))
	for _, q := range quests {
		b, _ := json.Marshal(q)
		raws = append(raws, b)
	}
	if err := gd.GetCache().LoadTable(models.TableQuest, raws); err != nil {
		t.Fatal(err)
	}
	svc := NewDailyActService(&stubDailyActRepo{}, nil, nil, gd, zap.NewNop())

	cases := []struct {
		qid   int
		round int
		want  string
	}{
		{1, 0, "1"},
		{2, 0, "2"},
		{3, 1, "3"},
		{4, 1, "4"},
		{5, 1, "5"},
		{6, 1, "19"},
		{7, 1, "20"},
		{8, 1, "17"},
		{9, 49, ""},
		{9, 50, "13"},
		{9, 100, "14"},
		{9, 150, "15"},
		{9, 200, "16"},
		{10, 1, ""},
		{11, 0, "6"},
		{12, 0, "7"},
		{13, 0, "8"},
	}
	for _, tc := range cases {
		if got := svc.classifyQuestDiaryTask(tc.qid, tc.round); got != tc.want {
			t.Fatalf("qid=%d round=%d got %q, want %q", tc.qid, tc.round, got, tc.want)
		}
	}
}
