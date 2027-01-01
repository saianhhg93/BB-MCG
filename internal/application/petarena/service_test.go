// In-memory fixtures for the pet arena service tests: repository, characters, team provider and scripted duels.
package petarena

import (
	"context"
	"errors"
	"testing"
	"time"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/petarena"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type arenaKey struct {
	charID int64
	season int
}

type memoryArenaRepo struct {
	petarena.Repository
	entries  map[arenaKey]petarena.Entry
	rankings map[arenaKey]*petarena.ArenaRanking
	rewards  map[arenaKey]petarena.ArenaReward
	battles  []*petarena.ArenaBattle
	configs  map[string]map[string]interface{}
	saveErr  error
}

func (r *memoryArenaRepo) GetOrCreateRanking(_ context.Context, id int64, season int) (*petarena.ArenaRanking, error) {
	key := arenaKey{id, season}
	if r.rankings[key] == nil {
		r.rankings[key] = petarena.NewArenaRanking(id, season)
	}
	return r.rankings[key], nil
}

func (r *memoryArenaRepo) SaveRanking(_ context.Context, ranking *petarena.ArenaRanking) error {
	r.rankings[arenaKey{ranking.CharacterID, ranking.Season}] = ranking
	return nil
}

func (r *memoryArenaRepo) GetTopRankings(_ context.Context, season, _, _ int) ([]*petarena.ArenaRanking, error) {
	var out []*petarena.ArenaRanking
	for key, ranking := range r.rankings {
		if key.season == season {
			out = append(out, ranking)
		}
	}
	return out, nil
}

func (r *memoryArenaRepo) SaveBattle(_ context.Context, battle *petarena.ArenaBattle) error {
	battle.ID = int64(len(r.battles) + 1)
	r.battles = append(r.battles, battle)
	return nil
}

func (r *memoryArenaRepo) GetBattleHistory(_ context.Context, id int64, _ int) ([]*petarena.ArenaBattle, error) {
	var out []*petarena.ArenaBattle
	for i := len(r.battles) - 1; i >= 0; i-- {
		if r.battles[i].AttackerID == id || r.battles[i].DefenderID == id {
			out = append(out, r.battles[i])
		}
	}
	return out, nil
}

func (r *memoryArenaRepo) GetReward(_ context.Context, id int64, season int) (*petarena.ArenaReward, error) {
	reward, ok := r.rewards[arenaKey{id, season}]
	if !ok {
		return nil, pkgerrors.ErrNotFound
	}
	return &reward, nil
}

func (r *memoryArenaRepo) SaveReward(_ context.Context, reward *petarena.ArenaReward) error {
	r.rewards[arenaKey{reward.CharacterID, reward.Season}] = *reward
	return nil
}

func (r *memoryArenaRepo) GetFightConfig(_ context.Context, _ int64, key string) (*petarena.FightConfig, error) {
	conf, ok := r.configs[key]
	if !ok {
		return nil, pkgerrors.ErrNotFound
	}
	return &petarena.FightConfig{ConfigKey: key, ConfData: conf}, nil
}

func (r *memoryArenaRepo) SaveFightConfig(_ context.Context, config *petarena.FightConfig) error {
	r.configs[config.ConfigKey] = config.ConfData
	return nil
}

func (r *memoryArenaRepo) GetEntry(_ context.Context, id int64, season int) (*petarena.Entry, error) {
	entry, ok := r.entries[arenaKey{id, season}]
	if !ok {
		return nil, pkgerrors.ErrNotFound
	}
	return &entry, nil
}

func (r *memoryArenaRepo) SaveEntry(_ context.Context, entry *petarena.Entry) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.entries[arenaKey{entry.CharacterID, entry.Season}] = *entry
	return nil
}

func (r *memoryArenaRepo) ListEntries(_ context.Context, season, _ int) ([]*petarena.Entry, error) {
	var out []*petarena.Entry
	for key, entry := range r.entries {
		if key.season == season {
			copied := entry
			out = append(out, &copied)
		}
	}
	return out, nil
}

type memoryChars struct {
	chars map[int64]*domainchar.Character
	fail  error
}

func (r *memoryChars) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	if r.chars[id] == nil {
		return nil, nil
	}
	copied := *r.chars[id]
	return &copied, nil
}

func (r *memoryChars) Update(_ context.Context, char *domainchar.Character) error {
	if r.fail != nil {
		return r.fail
	}
	r.chars[char.ID] = char
	return nil
}

type fakeTeams struct {
	refuse error
	rules  apppet.DuelRules
}

func (f *fakeTeams) CheckDuelFormation(_ context.Context, _ int64, conf map[string]interface{}, rules apppet.DuelRules) error {
	f.rules = rules
	if len(conf) == 0 {
		return apppet.ErrDuelEmpty
	}
	return f.refuse
}

func (f *fakeTeams) DuelTeam(_ context.Context, id int64, _ map[string]interface{}) ([]petarena.DuelUnit, error) {
	return []petarena.DuelUnit{{Pet: &domainpet.Pet{ID: id * 10}, OwnerID: id, Seat: 5}}, nil
}

type fakeDuel struct{ win bool }

func (f *fakeDuel) SimulatePetDuel(_, _ []petarena.DuelUnit, id string) *petarena.DuelResult {
	return &petarena.DuelResult{ChallengerWon: f.win, Replay: petarena.DuelReplay{Start: map[string]interface{}{"battleFieldId": id}, Rounds: []interface{}{"r"}}}
}

type arenaFixture struct {
	svc   *Service
	repo  *memoryArenaRepo
	chars *memoryChars
	teams *fakeTeams
	duel  *fakeDuel
	clock time.Time
}

func newArenaFixture(week int, levels map[int64]int) *arenaFixture {
	f := &arenaFixture{
		repo: &memoryArenaRepo{entries: map[arenaKey]petarena.Entry{}, rankings: map[arenaKey]*petarena.ArenaRanking{},
			rewards: map[arenaKey]petarena.ArenaReward{}, configs: map[string]map[string]interface{}{}},
		chars: &memoryChars{chars: map[int64]*domainchar.Character{}},
		teams: &fakeTeams{},
		duel:  &fakeDuel{win: true},
		clock: seasonEpoch.AddDate(0, 0, 7*week).Add(10 * time.Hour),
	}
	for id, level := range levels {
		f.chars.chars[id] = &domainchar.Character{ID: id, Name: "P" + string(rune('0'+id)), Level: level, Gold: 1000}
	}
	f.svc = NewService(f.repo, zap.NewNop())
	f.svc.SetCharacterRepository(f.chars)
	f.svc.SetDuelDependencies(f.teams, f.duel)
	f.svc.now = func() time.Time { return f.clock }
	return f
}

func (f *arenaFixture) register(t *testing.T, activity bool, ids ...int64) {
	t.Helper()
	for _, id := range ids {
		if err := f.svc.Register(context.Background(), id, "Team", teamConf(), activity); err != nil {
			t.Fatalf("register %d: %v", id, err)
		}
	}
}

func teamConf() map[string]interface{} {
	return map[string]interface{}{"5": map[string]interface{}{"pid": float64(10), "pos": float64(5)}}
}

func wantErr(t *testing.T, label string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("%s: err = %v, want %v", label, err, want)
	}
}

func TestFarmFormationRoundTrip(t *testing.T) {
	f := newArenaFixture(8, map[int64]int{1: 40})
	if conf, err := f.svc.FarmFormation(context.Background(), 1); conf != nil || err != nil {
		t.Fatalf("missing formation must be nil, got %v %v", conf, err)
	}
	if err := f.svc.SaveFarmFormation(context.Background(), 1, teamConf()); err != nil {
		t.Fatal(err)
	}
	conf, _ := f.svc.FarmFormation(context.Background(), 1)
	if inner, _ := conf["conf1"].(map[string]interface{}); inner["5"] == nil {
		t.Fatalf("conf = %v", conf)
	}
}

func TestSeasonCalendar(t *testing.T) {
	monday := time.Date(2026, 12, 21, 0, 0, 0, 0, gametime.ICT)
	if weekSeason(monday) != weekSeason(monday.AddDate(0, 0, 7).Add(-time.Second)) || weekSeason(monday)+1 != weekSeason(monday.AddDate(0, 0, 7)) {
		t.Fatal("a season must last one ICT week")
	}
	rests := 0
	for i := 0; i < 8; i++ {
		now := monday.AddDate(0, 0, 7*i)
		season, err := currentSeason(now, true)
		if err != nil {
			rests++
			continue
		}
		if prev := previousSeason(now, true); prev >= season || activityWeek(prev-activitySeasonOffset) >= activityWeeks {
			t.Fatalf("previous event season %d of %d", prev, season)
		}
	}
	if rests != 2 {
		t.Fatalf("rest weeks = %d in 8, want 2", rests)
	}
}

func TestLevelRegions(t *testing.T) {
	for level, want := range map[int]int{35: 0, 74: 0, 75: 1, 94: 1, 95: 2, 115: 3, 135: 4, 154: 4, 155: 5} {
		if got := levelRegion(level); got != want {
			t.Fatalf("level %d: region %d, want %d", level, got, want)
		}
	}
}

func (f *fakeTeams) FieldTeam(ctx context.Context, id int64, conf map[string]interface{}) ([]petarena.DuelUnit, error) {
	return f.DuelTeam(ctx, id, conf)
}

func (f *fakeTeams) FieldRoster(context.Context, int64, int) ([]*domainpet.Pet, error) {
	return nil, nil
}
