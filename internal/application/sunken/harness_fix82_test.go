// FIX_82 harness: the real Sunken City service on database rows, with runs, weeks and ranking kept in memory.
package sunken

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type memRuns struct {
	dungeonrun.Repository
	runs map[int64]*dungeonrun.Run
	fail error
}

func (r *memRuns) CreateRun(_ context.Context, key string, leader int64, channel, diff int, start, end time.Time, ids []int64) (int64, error) {
	id := int64(len(r.runs) + 1)
	run := &dungeonrun.Run{ID: id, Dungeon: key, LeaderID: leader, ChannelID: channel, Difficulty: diff, StartedAt: start, EndAt: end, Status: dungeonrun.RunStatusActive, Members: map[int64]*dungeonrun.Member{}}
	for i, cid := range ids {
		run.Members[cid] = &dungeonrun.Member{RunID: id, CharacterID: cid, JoinOrder: i + 1, Status: dungeonrun.MemberStatusIn}
	}
	r.runs[id] = run
	return id, nil
}

func (r *memRuns) ListActiveRuns(context.Context) ([]*dungeonrun.Run, error) {
	var out []*dungeonrun.Run
	for _, run := range r.runs {
		if run.Status == dungeonrun.RunStatusActive {
			out = append(out, run.Clone())
		}
	}
	return out, nil
}

func (r *memRuns) UpdateProgress(_ context.Context, id int64, p dungeonrun.Progress) (bool, error) {
	if r.fail != nil {
		return false, r.fail
	}
	r.runs[id].Progress = dungeonrun.ParseProgress(p.Marshal())
	return true, nil
}

func (r *memRuns) EndRun(_ context.Context, id int64) (bool, error) {
	r.runs[id].Status = dungeonrun.RunStatusEnded
	return true, nil
}

type memWeeks struct {
	rows map[string]map[int64]WeekRecord
	fail error
}

func (w *memWeeks) ClaimWeek(_ context.Context, week string, runID int64, ids []int64) (bool, error) {
	if w.fail != nil {
		return false, w.fail
	}
	for _, id := range ids {
		if _, used := w.rows[week][id]; used {
			return false, nil
		}
	}
	if w.rows[week] == nil {
		w.rows[week] = map[int64]WeekRecord{}
	}
	for _, id := range ids {
		w.rows[week][id] = WeekRecord{CharacterID: id, RunID: runID}
	}
	return true, nil
}

func (w *memWeeks) WeekStatus(_ context.Context, week string, ids []int64) (map[int64]WeekRecord, error) {
	out := map[int64]WeekRecord{}
	for _, id := range ids {
		if rec, ok := w.rows[week][id]; ok {
			out[id] = rec
		}
	}
	return out, w.fail
}

func (w *memWeeks) MarkStage(_ context.Context, week string, ids []int64, stages int, cleared bool) error {
	for _, id := range ids {
		rec := w.rows[week][id]
		rec.Stages, rec.Cleared = max(rec.Stages, stages), rec.Cleared || cleared
		w.rows[week][id] = rec
	}
	return w.fail
}

func (w *memWeeks) SetGift(_ context.Context, week string, id int64, taken bool) (bool, error) {
	rec, ok := w.rows[week][id]
	if !ok || rec.GiftTaken == taken {
		return false, nil
	}
	rec.GiftTaken = taken
	w.rows[week][id] = rec
	return true, nil
}

type memRanks struct {
	rows []domainpk.SunkenRunRecord
	fail error
}

func (r *memRanks) UpsertSunkenRun(_ context.Context, run domainpk.SunkenRunRecord) (int64, error) {
	if r.fail != nil {
		return 0, r.fail
	}
	r.rows = append(r.rows, run)
	return int64(len(r.rows)), nil
}

func (r *memRanks) ListSunkenRanks(_ context.Context, week string, limit int) ([]domainpk.SunkenRunRecord, error) {
	var out []domainpk.SunkenRunRecord
	for _, row := range r.rows {
		if row.WeekKey == week && row.Cleared {
			out = append(out, row)
		}
	}
	slices.SortStableFunc(out, func(a, b domainpk.SunkenRunRecord) int {
		if a.Lives != b.Lives {
			return b.Lives - a.Lives
		}
		return int(a.DurationMs - b.DurationMs)
	})
	return out[:min(limit, len(out))], r.fail
}

type memChars struct{}

func (memChars) GetByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return &domainchar.Character{ID: id, Name: "P", Level: 100}, nil
}

type table struct {
	*testing.T
	s     *Service
	runs  *dungeonrun.Service
	repo  *memRuns
	weeks *memWeeks
	ranks *memRanks
	now   time.Time
	runID int64
	ids   []int64
	rolls []int
}

var calmWeek = time.Date(2026, 12, 24, 12, 0, 0, 0, gametime.Now().Location())

func weekWithCurse(curse int) time.Time {
	at := calmWeek
	for CurseOf(at) != curse {
		at = at.AddDate(0, 0, weekDays)
	}
	return at
}

func newTable(t *testing.T, ids ...int64) *table {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	raw, err := os.ReadFile("testdata/gamedata.json")
	if err != nil {
		t.Fatal(err)
	}
	var tables map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &tables); err != nil {
		t.Fatal(err)
	}
	tables[models.TableAnswer] = []json.RawMessage{json.RawMessage(`{"id":3,"t":"Một cộng hai?","a":"một","b":"hai","c":"ba","d":"bốn","r":"c"}`)}
	for name, rows := range tables {
		if err := gd.GetCache().LoadTable(name, rows); err != nil {
			t.Fatal(err)
		}
	}
	d := &table{T: t, repo: &memRuns{runs: map[int64]*dungeonrun.Run{}}, weeks: &memWeeks{rows: map[string]map[int64]WeekRecord{}}, ranks: &memRanks{}, now: weekWithCurse(CurseHealth), ids: ids}
	d.runs = dungeonrun.NewService(d.repo)
	d.runs.SetClock(func() time.Time { return d.now })
	d.s = NewService(d.runs, d.weeks, d.ranks, memChars{}, gd, nil)
	return d
}

func (d *table) script(rolls ...int) {
	d.rolls = rolls
	old := d.s.roll
	d.s.roll = func(n int) int {
		if len(d.rolls) == 0 {
			return old(n)
		}
		v := d.rolls[0]
		d.rolls = d.rolls[1:]
		return v % n
	}
}

func (d *table) start(route ...int) {
	d.Helper()
	d.s.testRoute = route
	run, key, err := d.s.Start(context.Background(), d.ids[0], 1, d.ids, 100)
	if err != nil || run == nil {
		d.Fatalf("start: %q %v", key, err)
	}
	d.runID = run.ID
}

func onFloor(t *testing.T, floor int, ids ...int64) *table {
	t.Helper()
	if len(ids) == 0 {
		ids = []int64{1, 2, 3}
	}
	d := newTable(t, ids...)
	route := []int{floor}
	for f := 2; len(route) < 4; f++ {
		if f != floor && floorRules[f] != nil {
			route = append(route, f)
		}
	}
	d.start(route...)
	return d
}

func (d *table) city() *City {
	d.Helper()
	run, ok := d.runs.GetRun(d.runID)
	if !ok {
		d.Fatal("run is gone")
	}
	return CityOf(&run.Progress)
}

func (d *table) spawns(npcID int) []dungeonrun.Spawn {
	var out []dungeonrun.Spawn
	for _, sp := range d.runs.SpawnsFor(d.ids[0], d.city().MapID()) {
		if sp.NPCID == npcID {
			out = append(out, sp)
		}
	}
	return out
}

func (d *table) touchBy(who int64, npcID, slot int) Result {
	d.Helper()
	for _, sp := range d.spawns(npcID) {
		if slot < 0 || sp.Slot == slot {
			res, err := d.s.Touch(context.Background(), d.runID, sp, who, d.ids)
			if err != nil {
				d.Fatalf("touch %d/%d: %v", npcID, slot, err)
			}
			return res
		}
	}
	d.Fatalf("npc %d slot %d is not standing", npcID, slot)
	return Result{}
}

func (d *table) touch(npcID, slot int) Result {
	d.Helper()
	return d.touchBy(d.ids[0], npcID, slot)
}

func (d *table) finish(f *Fight, won bool, leadHP int) Result {
	d.Helper()
	if f == nil {
		d.Fatal("no fight was called")
	}
	res, err := d.s.BattleEnded(context.Background(), appcombat.StageBattleResult{
		StageKey: StageKey, StageFloor: d.city().FloorNo(), BossNID: f.NPC, InstanceRunID: d.runID, SpawnSlot: f.Slot, PlayerIDs: d.ids, Won: won, LeadHP: leadHP,
	})
	if err != nil {
		d.Fatalf("battle end: %v", err)
	}
	return res
}

func (d *table) beat(npcID, slot int) Result {
	d.Helper()
	return d.finish(d.touch(npcID, slot).Fight, true, 0)
}

func (d *table) tick(after time.Duration) Result {
	d.Helper()
	d.now = d.now.Add(after)
	res, err := d.s.Tick(context.Background(), d.runID, d.ids)
	if err != nil {
		d.Fatal(err)
	}
	return res
}

func (d *table) goal(cur int, cleared bool) {
	d.Helper()
	c := d.city()
	if c.Floor.Cur != cur || c.Cleared != cleared {
		d.Fatalf("goal %d/%d cleared=%v, want %d cleared=%v", c.Floor.Cur, c.Floor.Max, c.Cleared, cur, cleared)
	}
}

func (d *table) restart() {
	d.Helper()
	if _, err := d.runs.LoadActiveRuns(context.Background()); err != nil {
		d.Fatal(err)
	}
}
