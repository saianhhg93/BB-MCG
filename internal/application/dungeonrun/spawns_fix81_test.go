// FIX_81 part A: per-run NPCs, objectives with many copies, timed groups, difficulty, and restart safety.
package dungeonrun

import (
	"context"
	"errors"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/gamedata/models"
)

const (
	tHerb = 991001 + iota
	tGuard
	tGate
	tBoss
	tFake
	tTotemA
	tTotemB
	tTotemC
	tHunt
)

func spawnSpec(t *testing.T) DungeonSpec {
	t.Helper()
	three := []Point{{10, 10}, {20, 20}, {30, 30}}
	spec := DungeonSpec{
		Key: "test_fix81", Name: "Phó Bản Thử 81", StageKey: "dungeon_test_fix81",
		Maps: []int{991900, 991901}, EntryMap: 991900, MinPlayers: 1, Duration: time.Hour, EnemyLevel: 90,
		QuestIDs: []int{991800},
		Battles: map[int]BattleRule{
			tGuard:  {NPCID: tGuard, MapID: 991900, RequiredWins: 3, Rank: RankElite, CreatureID: 1, Followers: []int{2, 2}, Label: "Vệ Binh"},
			tBoss:   {NPCID: tBoss, MapID: 991901, RequiredWins: 2, Rank: RankFinalBoss, CreatureID: 1},
			tFake:   {NPCID: tFake, MapID: 991901, RequiredWins: 10, Fake: true, Rank: RankElite, CreatureID: 1},
			tTotemA: {NPCID: tTotemA, MapID: 991900}, tTotemB: {NPCID: tTotemB, MapID: 991900}, tTotemC: {NPCID: tTotemC, MapID: 991900},
		},
		Actions: map[int]ActionRule{tHerb: {Kind: ActionCollect, MapID: 991900, PerClaim: 3, Required: 8}},
		Spawns: []SpawnRule{
			{NPCID: tHerb, MapID: 991900, Points: three},
			{NPCID: tGuard, MapID: 991900, Points: three, Needs: []int{tHerb}},
			{NPCID: tGate, MapID: 991900, Points: at(5, 5), Needs: []int{tGuard}},
			{NPCID: tBoss, MapID: 991901, Points: at(5, 5)},
			{NPCID: tFake, MapID: 991901, Points: make([]Point, 12), Initial: 1, PerWin: 2, MaxExtra: 9, GoneWith: []int{tBoss}},
			{NPCID: tTotemA, MapID: 991900, Points: at(1, 1)},
			{NPCID: tTotemB, MapID: 991900, Points: at(2, 2)},
			{NPCID: tTotemC, MapID: 991900, Points: at(3, 3)},
		},
		Timed:        &TimedGroup{NPCIDs: []int{tTotemA, tTotemB, tTotemC}, Window: 5 * time.Minute, Label: "trụ"},
		Hunts:        []HuntRule{{CreatureIDs: []int{718}, MapID: 991901, NPCID: tHunt, Required: 4, Label: "Dê"}},
		QuestNeeds:   map[int]QuestNeed{991800: {Done: []int{tHerb, tGuard}, Hint: "chưa xong"}},
		Difficulties: []Difficulty{{StatPct: 100, RewardPct: 100}, {StatPct: 150, RewardPct: 125}, {StatPct: 200, RewardPct: 150}},
		Final:        &FinalReward{BossNPCID: tBoss, Rounds: 1, Percent: 200, OncePerDay: true, Drops: []RewardDrop{{TemplateID: 7, Qty: 12, Rate: 1}, {TemplateID: 8, Qty: 1, Rate: 1}}},
	}
	RegisterSpec(spec)
	return spec
}

func count(spawns []Spawn, npcID int) int {
	n := 0
	for _, sp := range spawns {
		if sp.NPCID == npcID {
			n++
		}
	}
	return n
}

func slotWin(svc *Service, spec DungeonSpec, runID int64, npcID, slot int, ids ...int64) {
	svc.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{
		StageKey: spec.StageKey, BossNID: npcID, InstanceRunID: runID, SpawnSlot: slot, Won: true, PlayerIDs: ids,
	}, nil, func() float64 { return 0 })
}

func findFor(t *testing.T, svc *Service, charID int64, mapID, npcID int) Spawn {
	t.Helper()
	for _, sp := range svc.SpawnsFor(charID, mapID) {
		if sp.NPCID == npcID {
			return sp
		}
	}
	t.Fatalf("npc %d is not standing for %d", npcID, charID)
	return Spawn{}
}

func TestFix81_CollectThenGuardsThenGate(t *testing.T) {
	spec, repo := spawnSpec(t), newMemRepo()
	svc, ctx := NewService(repo), context.Background()
	run := frameRun(t, svc, spec, 1)
	if got := svc.SpawnsFor(1, 991900); count(got, tHerb) != 3 || count(got, tGuard) != 0 {
		t.Fatalf("start %v", got)
	}
	herb := findFor(t, svc, 1, 991900, tHerb)
	if total, err := svc.Collect(ctx, run.ID, spec.Actions[tHerb], herb); err != nil || total != 3 {
		t.Fatalf("collect %d %v", total, err)
	}
	if _, err := svc.Collect(ctx, run.ID, spec.Actions[tHerb], herb); !errors.Is(err, ErrSpawnGone) {
		t.Fatalf("same copy twice: %v", err)
	}
	if _, ok := svc.FindSpawn(1, 991900, herb.ID); ok {
		t.Fatal("a taken copy still answers clicks")
	}
	for range 2 {
		if _, err := svc.Collect(ctx, run.ID, spec.Actions[tHerb], findFor(t, svc, 1, 991900, tHerb)); err != nil {
			t.Fatal(err)
		}
	}
	slotWin(svc, spec, run.ID, tGuard, 1, 1)
	slotWin(svc, spec, run.ID, tGuard, 1, 1)

	again := NewService(repo)
	if _, err := again.LoadActiveRuns(ctx); err != nil {
		t.Fatal(err)
	}
	if got := again.SpawnsFor(1, 991900); count(got, tHerb) != 0 || count(got, tGuard) != 2 || count(got, tGate) != 0 {
		t.Fatalf("after a restart %v", got)
	}
	cur, _ := again.GetRun(run.ID)
	if _, blocked := QuestBlocked(cur, 991800); !blocked {
		t.Fatal("quest accepted before the guards are done")
	}
	slotWin(again, spec, run.ID, tGuard, 0, 1)
	slotWin(again, spec, run.ID, tGuard, 2, 1)
	cur, _ = again.GetRun(run.ID)
	if _, blocked := QuestBlocked(cur, 991800); blocked || count(again.SpawnsFor(1, 991900), tGate) != 1 {
		t.Fatal("quest or gate still shut after everything is done")
	}
}

func TestFix81_RunsDoNotShareSpawns(t *testing.T) {
	spec := spawnSpec(t)
	svc := NewService(newMemRepo())
	a, b := frameRun(t, svc, spec, 1), frameRun(t, svc, spec, 2)
	mine := findFor(t, svc, 1, 991900, tHerb)
	if _, ok := svc.FindSpawn(2, 991900, mine.ID); ok {
		t.Fatal("an id of another run was accepted")
	}
	if _, ok := svc.FindSpawn(1, 991901, mine.ID); ok {
		t.Fatal("an id of another map was accepted")
	}
	if _, err := svc.Collect(context.Background(), a.ID, spec.Actions[tHerb], mine); err != nil {
		t.Fatal(err)
	}
	other, _ := svc.GetRun(b.ID)
	if count(svc.SpawnsFor(2, 991900), tHerb) != 3 || other.Progress.Wins[tHerb] != 0 {
		t.Fatal("progress leaked into the other run")
	}
}

func TestFix81_FakesGrowToNineMoreAndLeaveWithTheBoss(t *testing.T) {
	spec := spawnSpec(t)
	svc := NewService(newMemRepo())
	run := frameRun(t, svc, spec, 1)
	for i, want := range []int{2, 3, 4, 5, 5, 4} {
		slotWin(svc, spec, run.ID, tFake, i, 1)
		if got := count(svc.SpawnsFor(1, 991901), tFake); got != want {
			t.Fatalf("after %d wins: %d copies, want %d", i+1, got, want)
		}
	}
	slotWin(svc, spec, run.ID, tBoss, 0, 1)
	if state := func() string { r, _ := svc.GetRun(run.ID); return r.Members[1].RewardState }(); state != RewardStateNone {
		t.Fatalf("first of two wins already paid: %s", state)
	}
	if count(svc.SpawnsFor(1, 991901), tBoss) != 1 {
		t.Fatal("the boss left after one win")
	}
	slotWin(svc, spec, run.ID, tBoss, 0, 1)
	r, _ := svc.GetRun(run.ID)
	if r.Members[1].RewardState != RewardStatePending || len(svc.SpawnsFor(1, 991901)) != 0 {
		t.Fatalf("reward %s, still standing %v", r.Members[1].RewardState, svc.SpawnsFor(1, 991901))
	}
}

func TestFix81_TotemsNeedOnePerMemberInTime(t *testing.T) {
	spec := spawnSpec(t)
	svc := NewService(newMemRepo())
	now := time.Date(2026, 12, 27, 5, 0, 0, 0, time.UTC)
	svc.SetClock(func() time.Time { return now })
	ctx := context.Background()
	totems := func(id int64) int {
		got := svc.SpawnsFor(id, 991900)
		return count(got, tTotemA) + count(got, tTotemB) + count(got, tTotemC)
	}
	solo := frameRun(t, svc, spec, 9)
	slotWin(svc, spec, solo.ID, tTotemB, 0, 9)
	if totems(9) != 0 {
		t.Fatal("alone, one totem must be enough")
	}

	run := frameRun(t, svc, spec, 1, 2, 3)
	slotWin(svc, spec, run.ID, tTotemA, 0, 1, 2, 3)
	now = now.Add(4 * time.Minute)
	slotWin(svc, spec, run.ID, tTotemB, 0, 1, 2, 3)
	if totems(1) != 1 {
		t.Fatalf("%d totems stand, want 1", totems(1))
	}
	now = now.Add(time.Minute)
	svc.SettleTimed(ctx, run.ID)
	if totems(1) != 2 {
		t.Fatalf("%d totems stand after the first one timed out, want 2", totems(1))
	}
	slotWin(svc, spec, run.ID, tTotemC, 0, 1, 2, 3)
	if r, _ := svc.GetRun(run.ID); r.Progress.Done(tTotemA) {
		t.Fatal("two totems were enough for three members")
	}
	if _, err := svc.MarkLeft(ctx, run.ID, 3); err != nil {
		t.Fatal(err)
	}
	if r, _ := svc.GetRun(run.ID); !r.Progress.AllDone(spec.Timed.NPCIDs) {
		t.Fatal("a member left but the group still needs three")
	}
}

func TestFix81_HuntCountsOncePerBattle(t *testing.T) {
	spec := spawnSpec(t)
	svc := NewService(newMemRepo())
	run := frameRun(t, svc, spec, 1, 2)
	ctx := context.Background()
	if got, _ := svc.RecordHunt(ctx, 991900, []int64{1}, []int{718}); got != nil {
		t.Fatal("counted on another map")
	}
	if got, _ := svc.RecordHunt(ctx, 991901, []int64{77}, []int{718}); got != nil {
		t.Fatal("counted for an outsider")
	}
	if _, msg := svc.RecordHunt(ctx, 991901, []int64{1, 2}, []int{718, 713, 718}); msg != "Dê: 2/4." {
		t.Fatalf("message %q", msg)
	}
	svc.RecordHunt(ctx, 991901, []int64{2}, []int{718, 718, 718})
	if r, _ := svc.GetRun(run.ID); !r.Progress.Done(tHunt) || r.Progress.Wins[tHunt] != 4 {
		t.Fatalf("hunt %v", r.Progress.Wins)
	}
}

type creatureMap map[int]*models.CreatureTemplate

func (m creatureMap) GetCreature(id int) *models.CreatureTemplate { return m[id] }

func TestFix81_FormationAndRewardFollowDifficulty(t *testing.T) {
	spec := spawnSpec(t)
	src := creatureMap{
		M40ModelCreatureID: {ID: M40ModelCreatureID, Name: "Mẫu", Life: 9000, GrowBase: 1, AttStrength: 900, AttStamina: 900, AttIntelligence: 900, AttEnergy: 900, AptStrength: 4000, AptStamina: 4000, AptIntelligence: 4000, AptEnergy: 4000},
		1:                  {ID: 1, Name: "Chính", ResCode: 11},
		2:                  {ID: 2, Name: "Phụ", ResCode: 22},
	}
	base := appcombat.CalculateCreatureStats(src[M40ModelCreatureID], 90)
	for level, pct := range map[int]int{1: 100, 2: 150, 3: 200} {
		got, err := BuildRankedFormation(src, spec, spec.Battles[tGuard], level)
		if err != nil || len(got) != 3 {
			t.Fatalf("formation %v %v", got, err)
		}
		if got[0].Name != "Chính" || got[0].BossFlag != 1 || got[1].Name != "Phụ" || got[1].BossFlag != 2 {
			t.Fatalf("looks %+v", got[:2])
		}
		life := base.Life * M40EliteHP / 100 * pct / 100
		_, wantDef := appcombat.ScaleRawDefenseForLevel(base.RawDefenseOrDefense(), 90, M40EliteDef, FullPercent)
		if got[0].Life != life || got[0].Defense != wantDef || got[1].Defense != got[0].Defense {
			t.Fatalf("level %d: life %d want %d, defense %d want %d", level, got[0].Life, life, got[0].Defense, wantDef)
		}
		if got[1].Life != life*M40FollowerHPPct/100 || got[1].Attack != got[0].Attack*M40FollowerAtkPct/100 {
			t.Fatalf("follower %+v", got[1])
		}
	}
	if _, err := BuildRankedFormation(creatureMap{}, spec, spec.Battles[tGuard], 1); err == nil {
		t.Fatal("a missing model creature must be an error")
	}
	full := calcFinalReward(spec.Final, 120, 100, func() float64 { return 0 })
	hard := calcFinalReward(spec.Final, 120, spec.DifficultyAt(3).RewardPct, func() float64 { return 0 })
	if hard.Exp != full.Exp*150/100 || hard.MoneyBind != full.MoneyBind*150/100 || hard.Items[0].Qty != 18 || hard.Items[1].Qty != 1 {
		t.Fatalf("full %+v hard %+v", full, hard)
	}
}

func TestFix81_OneCopyCountsOnce(t *testing.T) {
	spec := spawnSpec(t)
	svc := NewService(newMemRepo())
	run, err := svc.CreateRun(context.Background(), spec, 1, 1, 1, []int64{1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.MutateProgress(context.Background(), run.ID, func(p *Progress) bool { return setFlag(&p.Marks, tHerb) }); err != nil {
		t.Fatal(err)
	}
	slotWin(svc, spec, run.ID, tGuard, 1, 1)
	slotWin(svc, spec, run.ID, tGuard, 1, 1)
	run, _ = svc.GetRun(run.ID)
	if run.Progress.Wins[tGuard] != 1 {
		t.Fatalf("%d wins from one copy, want 1", run.Progress.Wins[tGuard])
	}
}

func TestFix81_FinalRewardsAreOncePerDay(t *testing.T) {
	for _, key := range []string{LietDiemKey, LangHuyetKey, HutMauKey} {
		spec, ok := SpecByKey(key)
		if !ok || spec.Final == nil || !spec.Final.OncePerDay {
			t.Errorf("%s: final reward is not limited to once a day", key)
		}
	}
}
