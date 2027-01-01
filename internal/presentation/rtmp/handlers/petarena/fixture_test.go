// Handler fixtures: recording transport, in-memory arena storage and scripted duels.
package petarena

import (
	"bytes"
	"context"
	"sync"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	apppetarena "mcgame-server/internal/application/petarena"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainarena "mcgame-server/internal/domain/petarena"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/yutopp/go-amf0"
	"go.uber.org/zap"
)

type sentCommand struct {
	method string
	args   []interface{}
}

type recordingTransport struct {
	mu   sync.Mutex
	cmds []sentCommand
}

func (t *recordingTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, sentCommand{method, args})
	return nil
}

func (t *recordingTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *recordingTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *recordingTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *recordingTransport) Kind() string                                          { return "mock" }
func (t *recordingTransport) Close() error                                          { return nil }

func (t *recordingTransport) find(method string) (sentCommand, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, cmd := range t.cmds {
		if cmd.method == method {
			return cmd, true
		}
	}
	return sentCommand{}, false
}

func (t *recordingTransport) methods() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]string, 0, len(t.cmds))
	for _, cmd := range t.cmds {
		out = append(out, cmd.method)
	}
	return out
}

type seasonKey struct {
	charID int64
	season int
}

type memoryRepo struct {
	domainarena.Repository
	entries  map[seasonKey]*domainarena.Entry
	rankings map[seasonKey]*domainarena.ArenaRanking
	configs  map[string]map[string]interface{}
	battles  []*domainarena.ArenaBattle
}

func (r *memoryRepo) GetOrCreateRanking(_ context.Context, id int64, season int) (*domainarena.ArenaRanking, error) {
	key := seasonKey{id, season}
	if r.rankings[key] == nil {
		r.rankings[key] = domainarena.NewArenaRanking(id, season)
	}
	return r.rankings[key], nil
}
func (r *memoryRepo) SaveRanking(context.Context, *domainarena.ArenaRanking) error { return nil }
func (r *memoryRepo) GetTopRankings(_ context.Context, season, _, _ int) ([]*domainarena.ArenaRanking, error) {
	var out []*domainarena.ArenaRanking
	for key, ranking := range r.rankings {
		if key.season == season {
			out = append(out, ranking)
		}
	}
	return out, nil
}
func (r *memoryRepo) SaveBattle(_ context.Context, battle *domainarena.ArenaBattle) error {
	battle.ID = int64(len(r.battles) + 1)
	r.battles = append(r.battles, battle)
	return nil
}
func (r *memoryRepo) GetBattle(_ context.Context, id int64) (*domainarena.ArenaBattle, error) {
	if id < 1 || int(id) > len(r.battles) {
		return nil, pkgerrors.ErrNotFound
	}
	return r.battles[id-1], nil
}
func (r *memoryRepo) GetBattleHistory(context.Context, int64, int) ([]*domainarena.ArenaBattle, error) {
	return r.battles, nil
}
func (r *memoryRepo) GetReward(context.Context, int64, int) (*domainarena.ArenaReward, error) {
	return nil, pkgerrors.ErrNotFound
}
func (r *memoryRepo) GetFightConfig(_ context.Context, _ int64, key string) (*domainarena.FightConfig, error) {
	if r.configs[key] == nil {
		return nil, pkgerrors.ErrNotFound
	}
	return &domainarena.FightConfig{ConfData: r.configs[key]}, nil
}
func (r *memoryRepo) SaveFightConfig(_ context.Context, config *domainarena.FightConfig) error {
	r.configs[config.ConfigKey] = config.ConfData
	return nil
}
func (r *memoryRepo) GetEntry(_ context.Context, id int64, season int) (*domainarena.Entry, error) {
	if entry := r.entries[seasonKey{id, season}]; entry != nil {
		return entry, nil
	}
	return nil, pkgerrors.ErrNotFound
}
func (r *memoryRepo) SaveEntry(_ context.Context, entry *domainarena.Entry) error {
	r.entries[seasonKey{entry.CharacterID, entry.Season}] = entry
	return nil
}
func (r *memoryRepo) ListEntries(_ context.Context, season, _ int) ([]*domainarena.Entry, error) {
	var out []*domainarena.Entry
	for key, entry := range r.entries {
		if key.season == season {
			out = append(out, entry)
		}
	}
	return out, nil
}

type memoryChars map[int64]*domainchar.Character

func (r memoryChars) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r[id], nil
}
func (r memoryChars) Update(context.Context, *domainchar.Character) error { return nil }

type scriptedDuel struct{}

func (scriptedDuel) CheckDuelFormation(context.Context, int64, map[string]interface{}, apppet.DuelRules) error {
	return nil
}
func (scriptedDuel) DuelTeam(_ context.Context, id int64, _ map[string]interface{}) ([]domainarena.DuelUnit, error) {
	return []domainarena.DuelUnit{{Pet: &domainpet.Pet{ID: id}, OwnerID: id, Seat: 5}}, nil
}
func (scriptedDuel) SimulatePetDuel(_, _ []domainarena.DuelUnit, id string) *domainarena.DuelResult {
	return &domainarena.DuelResult{ChallengerWon: true, Replay: domainarena.DuelReplay{
		Start:  map[string]interface{}{"battleFieldId": id},
		Rounds: []interface{}{[]map[string]interface{}{{"end": true, "type": 0, "result": 1}}},
	}}
}

type recordedTasks struct{ ids []string }

func (r *recordedTasks) RecordTask(_ context.Context, _ int64, taskID string, _ int) error {
	r.ids = append(r.ids, taskID)
	return nil
}

type connectionMap map[string]*rtmp.Connection

func (m connectionMap) GetConnectionByCharacterID(id string) *rtmp.Connection { return m[id] }

type arenaWorld struct {
	handler *Handler
	repo    *memoryRepo
	chars   memoryChars
	tasks   *recordedTasks
	online  connectionMap
	wires   map[string]*recordingTransport
}

func newArenaWorld() *arenaWorld {
	w := &arenaWorld{
		repo: &memoryRepo{entries: map[seasonKey]*domainarena.Entry{}, rankings: map[seasonKey]*domainarena.ArenaRanking{}, configs: map[string]map[string]interface{}{}},
		chars: memoryChars{
			55: {ID: 55, Name: "Hero", Level: 40, Gold: 500},
			66: {ID: 66, Name: "Rival", Level: 45, Gold: 500},
		},
		tasks:  &recordedTasks{},
		online: connectionMap{},
		wires:  map[string]*recordingTransport{},
	}
	svc := apppetarena.NewService(w.repo, zap.NewNop())
	svc.SetCharacterRepository(w.chars)
	svc.SetDuelDependencies(scriptedDuel{}, scriptedDuel{})
	w.handler = NewHandler(svc, zap.NewNop())
	w.handler.replays.delay = 0
	w.handler.SetDailyActRecorder(w.tasks)
	w.handler.SetConnectionFinder(w.online)
	return w
}

func (w *arenaWorld) login(characterID string, ws bool) *rtmp.RPCContext {
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	if ws {
		conn.SetProtocol("ws")
	}
	wire := &recordingTransport{}
	conn.SetTransport(wire)
	conn.SetCharacter(characterID)
	w.online[characterID], w.wires[characterID] = conn, wire
	return &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: characterID, Connection: conn}
}

func eventRunning() bool {
	return len(apppetarena.NewService(nil, zap.NewNop()).ActivityInfo()) > 0
}

func assertAMF0(t *testing.T, label string, value interface{}) {
	t.Helper()
	var buf bytes.Buffer
	if err := amf0.NewEncoder(&buf).Encode(value); err != nil {
		t.Fatalf("%s failed AMF0 encode: %v", label, err)
	}
}

func (d scriptedDuel) FieldTeam(ctx context.Context, id int64, conf map[string]interface{}) ([]domainarena.DuelUnit, error) {
	return d.DuelTeam(ctx, id, conf)
}

func (scriptedDuel) FieldRoster(context.Context, int64, int) ([]*domainpet.Pet, error) {
	return []*domainpet.Pet{{ID: 9007199254740993, Name: "Mèo", Level: 90, TemplateID: 5, GrowRate: 1.9}}, nil
}
