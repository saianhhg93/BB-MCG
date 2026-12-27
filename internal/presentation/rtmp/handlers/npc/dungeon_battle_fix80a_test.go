// FIX_80A Part D tests: out-of-map click 689 rejected, 3-player group boss battle, in-battle M35 stats, Q3 and Q8.
package npc

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap/zaptest"
)

type spyDTBattleRepo struct {
	battles map[string]*combatdomain.Battle
}

func newSpyDTBattleRepo() *spyDTBattleRepo {
	return &spyDTBattleRepo{battles: make(map[string]*combatdomain.Battle)}
}
func (r *spyDTBattleRepo) Store(b *combatdomain.Battle) error { r.battles[b.ID] = b; return nil }
func (r *spyDTBattleRepo) GetByID(id string) (*combatdomain.Battle, error) {
	return r.battles[id], nil
}
func (r *spyDTBattleRepo) Remove(id string) error { delete(r.battles, id); return nil }
func (r *spyDTBattleRepo) GetByParticipant(pid string) (*combatdomain.Battle, error) {
	for _, b := range r.battles {
		if b.IsActive() && b.GetParticipant(pid) != nil {
			return b, nil
		}
	}
	return nil, nil
}
func (r *spyDTBattleRepo) GetAllActive() []*combatdomain.Battle {
	out := make([]*combatdomain.Battle, 0, len(r.battles))
	for _, b := range r.battles {
		if b.IsActive() {
			out = append(out, b)
		}
	}
	return out
}

type dtEmptyPetRepo struct{}

func (r *dtEmptyPetRepo) Save(context.Context, *domainpet.Pet) error              { return nil }
func (r *dtEmptyPetRepo) FindByID(context.Context, int64) (*domainpet.Pet, error) { return nil, nil }
func (r *dtEmptyPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}
func (r *dtEmptyPetRepo) FindFollowingPet(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (r *dtEmptyPetRepo) Delete(context.Context, int64) error                  { return nil }
func (r *dtEmptyPetRepo) Count(context.Context, int64) (int, error)            { return 0, nil }
func (r *dtEmptyPetRepo) UpdateFollowState(context.Context, int64, bool) error { return nil }
func (r *dtEmptyPetRepo) ClearFollowing(context.Context, int64) error          { return nil }

type realDTStageStarter struct {
	svc    *appcombat.Service
	last   *combatdomain.Battle
	roster []int64
}

func (s *realDTStageStarter) ResolveStageRoster(context.Context, int64, int) (bool, bool, bool, []*domainchar.Character, error) {
	return false, true, false, nil, nil
}
func (s *realDTStageStarter) StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error) {
	s.roster = append([]int64(nil), roster...)
	b, err := s.svc.StartStageBattle(ctx, roster, mapID, channelID, enemies, playerInFront, bossCtx)
	if err == nil {
		s.last = b
	}
	return b, err
}

func TestDesertTreasureBattle_GroupRosterM35Q3AndQ8(t *testing.T) {
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)
	rawC324, _ := json.Marshal(models.CreatureTemplate{ID: 324, Name: "Bất Hủ Vương", Life: 3500, GrowBase: 1, AttStrength: 900, AttAgility: 200, AttStamina: 600, AttIntelligence: 300, AttEnergy: 200, AptStrength: 4000, AptAgility: 3000, AptStamina: 3000, AptIntelligence: 3500, AptEnergy: 3500})
	rawC321, _ := json.Marshal(models.CreatureTemplate{ID: 321, Name: "Pharaoh Cabu III", Life: 3500, GrowBase: 1, AttStrength: 900, AttAgility: 300, AttStamina: 600, AttIntelligence: 400, AttEnergy: 800, AptStrength: 4000, AptAgility: 3000, AptStamina: 4000, AptIntelligence: 3000, AptEnergy: 3000})
	rawC204, _ := json.Marshal(models.CreatureTemplate{ID: 204, Name: "Tư Tế Bồi Táng", Life: 3500, GrowBase: 0.8, AttStrength: 1000, AttAgility: 1000, AttStamina: 1000, AttIntelligence: 1000, AttEnergy: 1000, AptStrength: 5000, AptAgility: 5000, AptStamina: 5000, AptIntelligence: 5000, AptEnergy: 5000})
	_ = gd.GetCache().LoadTable(models.TableCreature, []json.RawMessage{rawC324, rawC321, rawC204})

	rawNC684, _ := json.Marshal(models.NpcCreatureTemplate{ID: 1451, Nid: 684, Cid: 324, Level: 60, BossFlag: 1})
	rawNC689, _ := json.Marshal(models.NpcCreatureTemplate{ID: 1501, Nid: 689, Cid: 321, Level: 60, BossFlag: 1})
	rawNC898, _ := json.Marshal(models.NpcCreatureTemplate{ID: 48, Nid: 898, Cid: 204, Level: 60, BossFlag: 1})
	_ = gd.GetCache().LoadTable(models.TableNpcCreature, []json.RawMessage{rawNC684, rawNC689, rawNC898})

	charRepo := &dtTestCharRepo{chars: map[int64]*domainchar.Character{
		1: {ID: 1, Name: "Leader", Level: 60, CurrentHP: 1000, MapID: 500},
		2: {ID: 2, Name: "M2", Level: 60, CurrentHP: 1000, MapID: 500},
		3: {ID: 3, Name: "M3", Level: 60, CurrentHP: 1000, MapID: 500},
	}}
	dRepo := &npcMemDungeonRepo{runs: map[int64]*dungeonrun.Run{}}
	dSvc := dungeonrun.NewService(dRepo)
	spec, _ := dungeonrun.SpecByKey(dungeonrun.DesertTreasureKey)
	run, _ := dSvc.CreateRun(context.Background(), spec, 1, 1, 1, []int64{1, 2, 3})

	qRepo := &dtTestQuestRepo{}
	qSvc := appquest.NewService(qRepo, logger)
	bRepo := newSpyDTBattleRepo()
	combatSvc := appcombat.NewService(bRepo, nil, nil, charRepo, nil, &dtEmptyPetRepo{}, logger)
	combatSvc.SetGameDataManager(gd)
	starter := &realDTStageStarter{svc: combatSvc}

	srv := infrartmp.NewServer(config.RTMPConfig{}, logger, nil)
	h := NewHandler(nil, appchar.NewService(charRepo, logger), qSvc, infrartmp.NewSceneManager(), nil, logger)
	h.SetCombatService(combatSvc)
	h.SetStageCombatStarter(starter)
	h.SetDungeonRunService(dSvc)
	h.SetRTMPServer(srv)
	h.SetGameDataManager(gd)

	conns := map[int64]*infrartmp.Connection{}
	for _, cid := range []int64{1, 2, 3} {
		conn := infrartmp.NewConnection(uint32(cid), nil, nil, logger)
		conn.SetTransport(&spyNPCTransport{})
		conn.SetChannelID(1)
		conn.SetSession("s", "a", "u")
		conn.SetCharacter(string(rune('0' + cid)))
		conn.SetSceneInfo(500, cid)
		srv.RegisterConnection(conn)
		conns[cid] = conn
	}

	ctxTownConn := infrartmp.NewConnection(99, nil, nil, logger)
	ctxTownConn.SetTransport(&spyNPCTransport{})
	ctxTownConn.SetSceneInfo(9, 1)
	if handled, _, _ := h.tryHandleDesertTreasureBattleClick(&infrartmp.RPCContext{Context: context.Background(), ConnID: 99, CharacterID: "1", Connection: ctxTownConn}, 1, 689); !handled || starter.last != nil {
		t.Fatal("clickNpc(689) from map 9 must be rejected")
	}

	ctx500 := &infrartmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conns[1]}
	handled, resp, err := h.tryHandleDesertTreasureBattleClick(ctx500, 1, 684)
	if !handled || err != nil || resp == nil || starter.last == nil {
		t.Fatalf("leader click 684 failed: handled=%v err=%v resp=%v", handled, err, resp)
	}
	if len(starter.roster) != 3 || starter.roster[0] != 1 || starter.roster[1] != 2 || starter.roster[2] != 3 {
		t.Fatalf("expected deterministic 3-player roster [1 2 3], got %v", starter.roster)
	}
	if got := len(starter.last.GetParticipantsBySide(combatdomain.SidePlayer)); got != 3 {
		t.Fatalf("expected 3 players in same battle, got %d", got)
	}
	_ = bRepo.Remove(starter.last.ID)
	starter.last = nil

	for _, cid := range []int64{1, 2, 3} {
		conns[cid].SetSceneInfo(504, cid)
	}
	if _, _, err := h.tryHandleDesertTreasureBattleClick(ctx500, 1, 689); err != nil || starter.last == nil {
		t.Fatalf("leader click 689 on map 504 failed: %v", err)
	}
	enemies := starter.last.GetParticipantsBySide(combatdomain.SideEnemy)
	if len(enemies) != 1 {
		t.Fatalf("expected 1 Pharaoh enemy, got %d", len(enemies))
	}
	p := enemies[0]
	if p.MaxHP != 16919 || p.Attack != 1247 || p.Defense != 1512 {
		t.Fatalf("Pharaoh in-battle M35 mismatch: HP=%d Atk=%d Def=%d (want 16919/1247/1512)", p.MaxHP, p.Attack, p.Defense)
	}
	_ = bRepo.Remove(starter.last.ID)
	starter.last = nil

	_, _ = dSvc.MutateProgress(context.Background(), run.ID, func(pr *dungeonrun.Progress) bool {
		pr.KilledBosses = map[int]bool{684: true}
		pr.KilledTreasures = map[int]bool{898: true}
		return true
	})
	qRepo.progress = []*domainquest.QuestProgress{
		{
			CharacterID: 1,
			QuestID:     1457,
			Status:      0,
			Objectives: []domainquest.Objective{
				{Target: 324, Current: 1, Required: 1},
				{Target: 323, Current: 0, Required: 1},
			},
		},
	}
	if h.rosterNeedsBossQuestKill(context.Background(), []int64{1, 2, 3}, 1457, 324) {
		t.Fatal("Q3: must reject re-fighting 684 when creature 324 is already 1/1 even if 323 is 0/1")
	}
	if !h.rosterNeedsBossQuestKill(context.Background(), []int64{1, 2, 3}, 1457, 323) {
		t.Fatal("Q3: must allow fighting 685 when creature 323 is still 0/1")
	}

	conns[1].SetSceneInfo(501, 1)
	if _, _, _ = h.tryHandleDesertTreasureBattleClick(ctx500, 1, 898); starter.last != nil {
		t.Fatal("Q8: killed Bồi Táng Phẩm 898 must be rejected")
	}
}

func TestDesertTreasureBattle_DeadLeaderRejected(t *testing.T) {
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)
	rawC324, _ := json.Marshal(models.CreatureTemplate{ID: 324, Name: "Bất Hủ Vương", Life: 3500, GrowBase: 1, AttStrength: 900, AttAgility: 200, AttStamina: 600, AttIntelligence: 300, AttEnergy: 200, AptStrength: 4000, AptAgility: 3000, AptStamina: 3000, AptIntelligence: 3500, AptEnergy: 3500})
	rawNC684, _ := json.Marshal(models.NpcCreatureTemplate{ID: 1451, Nid: 684, Cid: 324, Level: 60, BossFlag: 1})
	_ = gd.GetCache().LoadTable(models.TableCreature, []json.RawMessage{rawC324})
	_ = gd.GetCache().LoadTable(models.TableNpcCreature, []json.RawMessage{rawNC684})

	charRepo := &dtTestCharRepo{chars: map[int64]*domainchar.Character{
		1: {ID: 1, Name: "DeadLeader", Level: 60, CurrentHP: 0, MapID: 500},
		2: {ID: 2, Name: "AliveMember", Level: 60, CurrentHP: 1000, MapID: 500},
	}}
	dSvc := dungeonrun.NewService(&npcMemDungeonRepo{runs: map[int64]*dungeonrun.Run{}})
	spec, _ := dungeonrun.SpecByKey(dungeonrun.DesertTreasureKey)
	_, _ = dSvc.CreateRun(context.Background(), spec, 1, 1, 1, []int64{1, 2})

	bRepo := newSpyDTBattleRepo()
	combatSvc := appcombat.NewService(bRepo, nil, nil, charRepo, nil, &dtEmptyPetRepo{}, logger)
	combatSvc.SetGameDataManager(gd)
	starter := &realDTStageStarter{svc: combatSvc}

	srv := infrartmp.NewServer(config.RTMPConfig{}, logger, nil)
	h := NewHandler(nil, appchar.NewService(charRepo, logger), nil, infrartmp.NewSceneManager(), nil, logger)
	h.SetCombatService(combatSvc)
	h.SetStageCombatStarter(starter)
	h.SetDungeonRunService(dSvc)
	h.SetRTMPServer(srv)
	h.SetGameDataManager(gd)

	leaderSpy := &spyNPCTransport{}
	c1 := infrartmp.NewConnection(1, nil, nil, logger)
	c1.SetTransport(leaderSpy)
	c1.SetChannelID(1)
	c1.SetSession("s1", "a1", "u1")
	c1.SetCharacter("1")
	c1.SetSceneInfo(500, 1)
	srv.RegisterConnection(c1)

	c2 := infrartmp.NewConnection(2, nil, nil, logger)
	c2.SetTransport(&spyNPCTransport{})
	c2.SetChannelID(1)
	c2.SetSession("s2", "a2", "u2")
	c2.SetCharacter("2")
	c2.SetSceneInfo(500, 2)
	srv.RegisterConnection(c2)

	ctx1 := &infrartmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: c1}
	handled, _, err := h.tryHandleDesertTreasureBattleClick(ctx1, 1, 684)
	if !handled || err != nil {
		t.Fatalf("unexpected result: handled=%v err=%v", handled, err)
	}
	if starter.last != nil {
		t.Fatalf("dead leader must not start battle or pull alive member in, roster=%v", starter.roster)
	}
	gotMsg := false
	for _, m := range leaderSpy.msgs {
		if m.method == "onSystemMidMsg" {
			gotMsg = true
		}
	}
	if !gotMsg {
		t.Fatalf("expected onSystemMidMsg explaining dead leader cannot start battle, got %+v", leaderSpy.msgs)
	}
}
