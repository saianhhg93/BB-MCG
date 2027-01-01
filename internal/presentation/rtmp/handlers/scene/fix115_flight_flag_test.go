// FIX_115 R4 Part C tests: BeginFlying/StopFlying toggle flag, and R1 groups 4/5/6/7 teleport paths clear flight and quiz via map-change hook.
package scene

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	appscene "mcgame-server/internal/application/scene"
	appwb "mcgame-server/internal/application/worldboss"
	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	grouphandler "mcgame-server/internal/presentation/rtmp/handlers/group"
	wbhandler "mcgame-server/internal/presentation/rtmp/handlers/worldboss"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix115ScenePosCharRepo struct {
	*memrepo.Characters
}

func (r *fix115ScenePosCharRepo) UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error {
	c, err := r.Characters.FindByID(ctx, id)
	if err != nil {
		return err
	}
	c.MapID = pos.MapID
	c.PosX = pos.X
	c.PosY = pos.Y
	return r.Characters.Update(ctx, c)
}

type fix115StaticGroupRepo struct {
	g *domaingroup.Group
}

func (r *fix115StaticGroupRepo) FindByID(context.Context, int64) (*domaingroup.Group, error) {
	return r.g, nil
}
func (r *fix115StaticGroupRepo) FindByMember(context.Context, int64) (*domaingroup.Group, error) {
	return r.g, nil
}
func (r *fix115StaticGroupRepo) Create(_ context.Context, g *domaingroup.Group) (*domaingroup.Group, error) {
	r.g = g
	return g, nil
}
func (r *fix115StaticGroupRepo) Update(_ context.Context, g *domaingroup.Group) error {
	r.g = g
	return nil
}
func (r *fix115StaticGroupRepo) Delete(context.Context, int64) error { return nil }
func (r *fix115StaticGroupRepo) ListByMap(context.Context, int) ([]*domaingroup.Group, error) {
	if r.g == nil {
		return nil, nil
	}
	return []*domaingroup.Group{r.g}, nil
}

func TestFix115_R4_BeginAndStopFlyingToggleFlag(t *testing.T) {
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)

	rawEquips := []models.EquiptTemplateTemplate{
		{ID: 9001, Name: "Phi Hành Test", Position: 14, ReqLevel: 50},
	}
	eb, _ := json.Marshal(rawEquips)
	var eRows []json.RawMessage
	_ = json.Unmarshal(eb, &eRows)
	_ = gd.GetCache().LoadTable(models.TableEquiptTemplate, eRows)

	char := domainchar.NewCharacter(uuid.New(), "FlySceneHero", 1, 0)
	char.ID = 601
	char.Level = 60
	char.MapID = 32
	charRepo := &fix115ScenePosCharRepo{Characters: memrepo.NewCharacters(char)}
	charSvc := appchar.NewService(charRepo, logger)
	sceneSvc := appscene.NewService(charRepo, nil, nil, nil, logger)
	sceneSvc.SetGameDataManager(gd)

	itemRepo := memrepo.NewItems()
	itemRepo.Put(&domainitem.Item{
		ID:          7201,
		CharacterID: char.ID,
		TemplateID:  9001,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   13,
		StackCount:  1,
	})
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)

	sm := rtmp.NewSceneManager()
	h := NewHandler(charSvc, sceneSvc, sm, logger)
	h.SetItemService(itemSvc)
	h.SetGameDataManager(gd)

	conn := rtmp.NewConnection(1, nil, nil, logger)
	conn.SetCharacter(strconv.FormatInt(char.ID, 10))
	conn.SetSceneInfo(32, char.ID)
	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		Connection:  conn,
		CharacterID: strconv.FormatInt(char.ID, 10),
		ConnID:      1,
	}

	if _, err := h.BeginFlying(ctx, nil); err != nil {
		t.Fatalf("BeginFlying returned error: %v", err)
	}
	if !conn.IsFlying() {
		t.Fatalf("BeginFlying must set IsFlying=true")
	}

	if _, err := h.StopFlying(ctx, nil); err != nil {
		t.Fatalf("StopFlying returned error: %v", err)
	}
	if conn.IsFlying() {
		t.Fatalf("StopFlying must set IsFlying=false")
	}
}

func TestFix115_R4_AllOtherR1TeleportGroupsClearFlight(t *testing.T) {
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)

	rawMaps := []models.MapTemplate{
		{ID: 32, Name: "Map 32 Flyable", Flyable: 1, SafeX: 100, SafeY: 100},
		{ID: 10, Name: "Map 10 Ground Only", Flyable: -1, SafeX: 200, SafeY: 200},
		{ID: appwb.WorldBossSafeMapID, Name: "WB Safe Ground Only", Flyable: -1, SafeX: 200, SafeY: 200},
	}
	mb, _ := json.Marshal(rawMaps)
	var mRows []json.RawMessage
	_ = json.Unmarshal(mb, &mRows)
	_ = gd.GetCache().LoadTable(models.TableMap, mRows)

	quizCleared := map[int64]bool{}
	srv := rtmp.NewServer(config.RTMPConfig{}, logger, rtmp.NewRPCDispatcher(logger))
	srv.SetMapChangeHandler(func(conn *rtmp.Connection, charID int64, _, newMapID int) {
		if mt := gd.GetMap(newMapID); mt != nil && int(mt.Flyable) != 1 {
			conn.SetFlying(false)
		}
		quizCleared[charID] = true
	})
	sm := srv.GetSceneManager()

	leader := domainchar.NewCharacter(uuid.New(), "Leader", 1, 0)
	leader.ID = 701
	leader.Level = 60
	leader.MapID = 10
	leader.PosX = 200
	leader.PosY = 200

	follower := domainchar.NewCharacter(uuid.New(), "Follower", 1, 0)
	follower.ID = 702
	follower.Level = 60
	follower.MapID = 32

	charRepo := &fix115ScenePosCharRepo{Characters: memrepo.NewCharacters(leader, follower)}
	charSvc := appchar.NewService(charRepo, logger)
	sceneSvc := appscene.NewService(charRepo, nil, nil, nil, logger)
	sceneSvc.SetGameDataManager(gd)

	leaderConn := rtmp.NewConnection(1, nil, nil, logger)
	leaderConn.SetCharacter(strconv.FormatInt(leader.ID, 10))
	leaderConn.SetSceneInfo(10, leader.ID)
	srv.RegisterConnection(leaderConn)
	sm.AddToScene(0, 10, leaderConn)

	followerConn := rtmp.NewConnection(2, nil, nil, logger)
	followerConn.SetCharacter(strconv.FormatInt(follower.ID, 10))
	followerConn.SetSceneInfo(32, follower.ID)
	srv.RegisterConnection(followerConn)
	sm.AddToScene(0, 32, followerConn)

	t.Run("group follower follows leader to non-flyable map", func(t *testing.T) {
		quizCleared[follower.ID] = false
		followerConn.SetSceneInfo(32, follower.ID)
		followerConn.SetFlying(true)
		grpRepo := &fix115StaticGroupRepo{g: &domaingroup.Group{
			ID:       1,
			LeaderID: leader.ID,
			Members: []domaingroup.Member{
				{CharID: leader.ID, AFK: false},
				{CharID: follower.ID, AFK: false},
			},
		}}
		deps := &rtmputils.GroupTransportDeps{
			Logger:       logger,
			GroupService: appgroup.NewService(grpRepo),
			CharService:  charSvc,
			SceneService: sceneSvc,
			SceneManager: sm,
			LookupConn:   srv.GetConnectionByCharacterID,
		}
		deps.FollowLeaderToMap(context.Background(), leader.ID, 32, 10, 200, 200)
		if followerConn.IsFlying() {
			t.Fatalf("FollowLeaderToMap to non-flyable map must clear IsFlying")
		}
		if !quizCleared[follower.ID] {
			t.Fatalf("FollowLeaderToMap must trigger quiz clear hook")
		}
	})

	t.Run("AFK return to leader on non-flyable map", func(t *testing.T) {
		quizCleared[follower.ID] = false
		followerConn.SetSceneInfo(32, follower.ID)
		followerConn.SetFlying(true)
		grpRepo := &fix115StaticGroupRepo{g: &domaingroup.Group{
			ID:       2,
			LeaderID: leader.ID,
			Members: []domaingroup.Member{
				{CharID: leader.ID, AFK: false},
				{CharID: follower.ID, AFK: true},
			},
		}}
		gh := grouphandler.NewHandler(logger, appgroup.NewService(grpRepo))
		gh.SetCharService(charSvc)
		gh.SetSceneService(sceneSvc)
		gh.SetSceneManager(sm)
		gh.SetRTMPServer(srv)
		ctx := &rtmp.RPCContext{
			Context:     context.Background(),
			Connection:  followerConn,
			CharacterID: strconv.FormatInt(follower.ID, 10),
			ConnID:      followerConn.ID,
		}
		if _, err := gh.UnGroupAFK(ctx, []interface{}{false}); err != nil {
			t.Fatalf("UnGroupAFK returned error: %v", err)
		}
		if followerConn.IsFlying() {
			t.Fatalf("AFK return to non-flyable map must clear IsFlying")
		}
		if !quizCleared[follower.ID] {
			t.Fatalf("AFK return must trigger quiz clear hook")
		}
	})

	t.Run("instance TransportToScene to non-flyable map", func(t *testing.T) {
		quizCleared[follower.ID] = false
		followerConn.SetSceneInfo(32, follower.ID)
		followerConn.SetFlying(true)
		ctx := &rtmp.RPCContext{
			Context:     context.Background(),
			Connection:  followerConn,
			CharacterID: strconv.FormatInt(follower.ID, 10),
			ConnID:      followerConn.ID,
		}
		rtmputils.TransportToScene(ctx, nil, sm, follower.ID, 10, 200, 200)
		if followerConn.IsFlying() {
			t.Fatalf("TransportToScene to non-flyable map must clear IsFlying")
		}
		if !quizCleared[follower.ID] {
			t.Fatalf("TransportToScene must trigger quiz clear hook")
		}
	})

	t.Run("WorldBoss WbLeaveMap to non-flyable safe map", func(t *testing.T) {
		quizCleared[follower.ID] = false
		followerConn.SetSceneInfo(32, follower.ID)
		followerConn.SetFlying(true)
		wbh := wbhandler.NewHandler(nil, sm, nil)
		ctx := &rtmp.RPCContext{
			Context:     context.Background(),
			Connection:  followerConn,
			CharacterID: strconv.FormatInt(follower.ID, 10),
			ConnID:      followerConn.ID,
		}
		if _, err := wbh.WbLeaveMap(ctx, nil); err != nil {
			t.Fatalf("WbLeaveMap returned error: %v", err)
		}
		if followerConn.IsFlying() {
			t.Fatalf("WbLeaveMap to non-flyable map must clear IsFlying")
		}
		if !quizCleared[follower.ID] {
			t.Fatalf("WbLeaveMap must trigger quiz clear hook")
		}
	})
}
