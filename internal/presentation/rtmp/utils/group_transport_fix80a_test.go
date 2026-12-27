// FIX_80A Part B test: FollowLeaderToMap only pulls members sharing the leader's instanceRunID.
package utils

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appgroup "mcgame-server/internal/application/group"
	appscene "mcgame-server/internal/application/scene"
	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

type gtCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *gtCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *gtCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *gtCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *gtCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *gtCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *gtCharRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (r *gtCharRepo) Delete(context.Context, int64) error                 { return nil }
func (r *gtCharRepo) ExistsByName(context.Context, string) (bool, error)  { return false, nil }
func (r *gtCharRepo) UpdatePosition(_ context.Context, id int64, pos domainchar.Position) error {
	if c := r.chars[id]; c != nil {
		c.MapID, c.PosX, c.PosY = pos.MapID, pos.X, pos.Y
	}
	return nil
}
func (r *gtCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *gtCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type gtGroupRepo struct{ g *domaingroup.Group }

func (r *gtGroupRepo) FindByID(context.Context, int64) (*domaingroup.Group, error) { return r.g, nil }
func (r *gtGroupRepo) FindByMember(context.Context, int64) (*domaingroup.Group, error) {
	return r.g, nil
}
func (r *gtGroupRepo) Create(_ context.Context, g *domaingroup.Group) (*domaingroup.Group, error) {
	r.g = g
	return g, nil
}
func (r *gtGroupRepo) Update(context.Context, *domaingroup.Group) error { return nil }
func (r *gtGroupRepo) Delete(context.Context, int64) error              { return nil }
func (r *gtGroupRepo) ListByMap(context.Context, int) ([]*domaingroup.Group, error) {
	return nil, nil
}

func TestFollowLeaderToMap_RespectsInstanceIsolation(t *testing.T) {
	logger := zaptest.NewLogger(t)
	charRepo := &gtCharRepo{chars: map[int64]*domainchar.Character{
		1: {ID: 1, Name: "Leader", MapID: 9, PosX: 100, PosY: 100},
		2: {ID: 2, Name: "InDungeon", MapID: 500, PosX: 500, PosY: 500},
		3: {ID: 3, Name: "Outside", MapID: 500, PosX: 500, PosY: 500},
	}}
	sm := rtmp.NewSceneManager()
	conns := map[string]*rtmp.Connection{}
	mkConn := func(id uint32, cid, runID int64, mapID int) *rtmp.Connection {
		c := rtmp.NewConnection(id, nil, nil, logger)
		c.SetChannelID(1)
		c.SetSceneInfo(mapID, cid)
		c.SetInstanceRunID(runID)
		sm.AddToScene(1, mapID, c)
		return c
	}
	conns["1"] = mkConn(1, 1, 0, 9)
	conns["2"] = mkConn(2, 2, 42, 500)
	conns["3"] = mkConn(3, 3, 0, 500)

	g := &domaingroup.Group{
		ID:       1,
		LeaderID: 1,
		Members:  []domaingroup.Member{{CharID: 1, IsLeader: true}, {CharID: 2}, {CharID: 3}},
	}
	deps := &GroupTransportDeps{
		Logger:       logger,
		GroupService: appgroup.NewService(&gtGroupRepo{g: g}),
		CharService:  appchar.NewService(charRepo, logger),
		SceneService: appscene.NewService(charRepo, nil, nil, nil, logger),
		SceneManager: sm,
		LookupConn:   func(id string) *rtmp.Connection { return conns[id] },
	}
	deps.FollowLeaderToMap(context.Background(), 1, 500, 9, 2057, 1309)

	if mapID, _ := conns["2"].GetSceneInfo(); mapID != 500 {
		t.Fatalf("member inside dungeon run 42 must stay in map 500 when leader leaves, got map %d", mapID)
	}
	if mapID, _ := conns["3"].GetSceneInfo(); mapID != 9 {
		t.Fatalf("member outside dungeon (instance 0) should follow leader to map 9, got map %d", mapID)
	}
}
