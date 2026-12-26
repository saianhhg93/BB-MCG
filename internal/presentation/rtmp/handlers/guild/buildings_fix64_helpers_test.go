// Test helpers and mocks for FIX_64 Part 0 guild building tests.
package guild

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appguild "mcgame-server/internal/application/guild"
	domainchar "mcgame-server/internal/domain/character"
	domainguild "mcgame-server/internal/domain/guild"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

type cbRecord struct {
	method string
	args   []interface{}
}

type fix64Transport struct {
	mu  sync.Mutex
	cbs []cbRecord
}

func (t *fix64Transport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cbs = append(t.cbs, cbRecord{method: method, args: args})
	return nil
}
func (t *fix64Transport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *fix64Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *fix64Transport) WriteError(context.Context, int64, error) error        { return nil }
func (t *fix64Transport) Kind() string                                          { return "test" }
func (t *fix64Transport) Close() error                                          { return nil }

func (t *fix64Transport) last(method string) (cbRecord, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i := len(t.cbs) - 1; i >= 0; i-- {
		if t.cbs[i].method == method {
			return t.cbs[i], true
		}
	}
	return cbRecord{}, false
}

type fix64GDRepo struct {
	tables map[string][]json.RawMessage
}

func (r *fix64GDRepo) GetAllByTable(_ context.Context, table string) ([]json.RawMessage, error) {
	return r.tables[table], nil
}
func (r *fix64GDRepo) GetByTableAndID(context.Context, string, int) (json.RawMessage, error) {
	return nil, nil
}
func (r *fix64GDRepo) Upsert(context.Context, string, int, json.RawMessage) error { return nil }
func (r *fix64GDRepo) UpsertBatch(context.Context, string, []gamedata.Record) error {
	return nil
}
func (r *fix64GDRepo) DeleteByTableAndID(context.Context, string, int) error { return nil }
func (r *fix64GDRepo) DeleteAllByTable(context.Context, string) error        { return nil }
func (r *fix64GDRepo) CountByTable(context.Context, string) (int, error)     { return 0, nil }
func (r *fix64GDRepo) GetTableNames(context.Context) ([]string, error) {
	return []string{models.TableExtendPosition, models.TableBuilding}, nil
}

type fix64MultiRepo struct {
	mu        sync.Mutex
	guilds    map[int64]*domainguild.Guild
	members   map[int64][]*domainguild.GuildMember
	warehouse map[int64][]*domainguild.GuildWarehouseSlot
}

func newFix64MultiRepo() *fix64MultiRepo {
	return &fix64MultiRepo{
		guilds:    make(map[int64]*domainguild.Guild),
		members:   make(map[int64][]*domainguild.GuildMember),
		warehouse: make(map[int64][]*domainguild.GuildWarehouseSlot),
	}
}

func (r *fix64MultiRepo) cloneGuildLocked(g *domainguild.Guild) *domainguild.Guild {
	if g == nil {
		return nil
	}
	cp := *g
	cp.Buildings = make(map[int]int, len(g.Buildings))
	for k, v := range g.Buildings {
		cp.Buildings[k] = v
	}
	return &cp
}

func (r *fix64MultiRepo) Create(context.Context, *domainguild.Guild) error { return nil }
func (r *fix64MultiRepo) GetByID(_ context.Context, guildID int64) (*domainguild.Guild, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cloneGuildLocked(r.guilds[guildID]), nil
}
func (r *fix64MultiRepo) GetByName(_ context.Context, name string) (*domainguild.Guild, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, g := range r.guilds {
		if g.Name == name {
			return r.cloneGuildLocked(g), nil
		}
	}
	return nil, nil
}
func (r *fix64MultiRepo) GetByMemberID(_ context.Context, characterID int64) (*domainguild.Guild, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for gid, list := range r.members {
		for _, m := range list {
			if m.CharacterID == characterID {
				return r.cloneGuildLocked(r.guilds[gid]), nil
			}
		}
	}
	return nil, nil
}
func (r *fix64MultiRepo) ListGuilds(context.Context) ([]*domainguild.Guild, error) { return nil, nil }
func (r *fix64MultiRepo) GetMembers(_ context.Context, guildID int64) ([]*domainguild.GuildMember, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainguild.GuildMember, len(r.members[guildID]))
	copy(out, r.members[guildID])
	return out, nil
}
func (r *fix64MultiRepo) GetMemberByID(context.Context, int64) (*domainguild.GuildMember, error) {
	return nil, nil
}
func (r *fix64MultiRepo) AddMember(context.Context, int64, int64, int) error        { return nil }
func (r *fix64MultiRepo) RemoveMember(context.Context, int64, int64) error          { return nil }
func (r *fix64MultiRepo) UpdateMemberRank(context.Context, int64, int64, int) error { return nil }
func (r *fix64MultiRepo) AddMemberContribution(context.Context, int64, int64, int64, int64, int64) error {
	return nil
}
func (r *fix64MultiRepo) SetMemberContribution(context.Context, int64, int64, int64, int64, int64) error {
	return nil
}
func (r *fix64MultiRepo) UpdateLeader(context.Context, int64, int64, int64) error { return nil }
func (r *fix64MultiRepo) CreateApplication(context.Context, *domainguild.GuildApplication) error {
	return nil
}
func (r *fix64MultiRepo) GetApplicationByID(context.Context, int64) (*domainguild.GuildApplication, error) {
	return nil, nil
}
func (r *fix64MultiRepo) GetApplicationByCharacterID(context.Context, int64) (*domainguild.GuildApplication, error) {
	return nil, nil
}
func (r *fix64MultiRepo) ListApplications(context.Context, int64) ([]*domainguild.GuildApplication, error) {
	return nil, nil
}
func (r *fix64MultiRepo) DeleteApplication(context.Context, int64) error { return nil }
func (r *fix64MultiRepo) SaveRankSettings(context.Context, int64, int64, []map[string]interface{}) error {
	return nil
}
func (r *fix64MultiRepo) LoadRankSettings(context.Context, int64) ([]map[string]interface{}, error) {
	return nil, nil
}
func (r *fix64MultiRepo) SaveBankPageCount(context.Context, int64, int64, int) error { return nil }
func (r *fix64MultiRepo) LoadBankPageCount(context.Context, int64) (int, error)      { return 1, nil }
func (r *fix64MultiRepo) ListWarehouseSlots(_ context.Context, guildID int64) ([]*domainguild.GuildWarehouseSlot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainguild.GuildWarehouseSlot, 0, len(r.warehouse[guildID]))
	for _, s := range r.warehouse[guildID] {
		cp := *s
		out = append(out, &cp)
	}
	return out, nil
}
func (r *fix64MultiRepo) UpsertWarehouseMaterial(context.Context, int64, int, int) (*domainguild.GuildWarehouseSlot, error) {
	return nil, nil
}
func (r *fix64MultiRepo) UpdateWarehouseSlot(context.Context, int64, int64, int, int) error {
	return nil
}
func (r *fix64MultiRepo) DeleteWarehouseSlot(context.Context, int64, int64) error { return nil }
func (r *fix64MultiRepo) GetGuildSkillIDs(context.Context, int64) ([]int, error)  { return nil, nil }
func (r *fix64MultiRepo) GetGuildSkillLevels(context.Context, int64) (map[int]int, error) {
	return map[int]int{}, nil
}
func (r *fix64MultiRepo) UpsertGuildSkill(context.Context, int64, int, int) error { return nil }
func (r *fix64MultiRepo) GetGuildBuildings(_ context.Context, guildID int64) (map[int]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g := r.guilds[guildID]
	if g == nil {
		return map[int]int{}, nil
	}
	return r.cloneGuildLocked(g).Buildings, nil
}
func (r *fix64MultiRepo) SetGuildBuildings(_ context.Context, guildID int64, b map[int]int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if g := r.guilds[guildID]; g != nil {
		g.Buildings = b
	}
	return nil
}
func (r *fix64MultiRepo) AddGuildResources(_ context.Context, guildID, expDelta, fundsDelta int64) (int64, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g := r.guilds[guildID]
	if g == nil {
		return 0, 0, appguild.ErrGuildNotFound
	}
	g.Experience += expDelta
	g.Funds += fundsDelta
	return g.Experience, g.Funds, nil
}
func (r *fix64MultiRepo) DevelopGuildSkill(_ context.Context, req domainguild.DevelopSkillRequest) (*domainguild.DevelopSkillResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g := r.guilds[req.GuildID]
	if g == nil {
		return &domainguild.DevelopSkillResult{OK: false, Reason: "guild_not_found"}, nil
	}
	if g.SkillLevels == nil {
		g.SkillLevels = map[int]int{}
	}
	if g.Level < req.SkillLevel {
		return &domainguild.DevelopSkillResult{OK: false, Reason: "guild_level_too_low"}, nil
	}
	cur := 0
	for _, id := range req.FamilySkillIDs {
		if lv := g.SkillLevels[id]; lv > cur {
			cur = lv
		}
	}
	if cur >= req.SkillLevel {
		return &domainguild.DevelopSkillResult{OK: false, Reason: "already_developed"}, nil
	}
	if req.SkillLevel != cur+1 {
		return &domainguild.DevelopSkillResult{OK: false, Reason: "invalid_skill_level_order"}, nil
	}
	if g.Funds < req.MoneyCost || g.Experience < req.ExpCost {
		return &domainguild.DevelopSkillResult{OK: false, Reason: "insufficient_funds"}, nil
	}
	g.Funds -= req.MoneyCost
	g.Experience -= req.ExpCost
	g.SkillLevels[req.SkillID] = req.SkillLevel
	return &domainguild.DevelopSkillResult{OK: true}, nil
}
func (r *fix64MultiRepo) CompleteGuildBuilding(_ context.Context, req domainguild.CompleteBuildingRequest) (*domainguild.CompleteBuildingResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	g := r.guilds[req.GuildID]
	if g == nil {
		return &domainguild.CompleteBuildingResult{OK: false, Reason: "guild_not_found"}, nil
	}
	if g.Buildings == nil {
		g.Buildings = map[int]int{}
	}
	if g.Buildings[req.ExtendID] != req.ExpectedTID {
		return &domainguild.CompleteBuildingResult{OK: false, Reason: "slot_state_changed"}, nil
	}
	if g.Funds < req.MoneyCost || g.Experience < req.ExpCost {
		return &domainguild.CompleteBuildingResult{OK: false, Reason: "insufficient_funds"}, nil
	}
	totals := map[int]int{}
	for _, s := range r.warehouse[req.GuildID] {
		totals[s.TemplateID] += s.StackCount
	}
	if totals[guildMaterialNormalTemplate] < req.GenMCost ||
		totals[guildMaterialRareTemplate] < req.RareMCost ||
		totals[guildMaterialSpecialTemplate] < req.SPMCost {
		return &domainguild.CompleteBuildingResult{OK: false, Reason: "insufficient_materials"}, nil
	}
	changes := make([]domainguild.BuildingSlotChange, 0)
	pairs := [][2]int{{guildMaterialNormalTemplate, req.GenMCost}, {guildMaterialRareTemplate, req.RareMCost}, {guildMaterialSpecialTemplate, req.SPMCost}}
	for _, p := range pairs {
		rem := p[1]
		if rem <= 0 {
			continue
		}
		slots := r.warehouse[req.GuildID]
		sort.Slice(slots, func(i, j int) bool { return slots[i].SlotIndex < slots[j].SlotIndex })
		kept := make([]*domainguild.GuildWarehouseSlot, 0, len(slots))
		for _, s := range slots {
			if rem > 0 && s.TemplateID == p[0] {
				if s.StackCount <= rem {
					changes = append(changes, domainguild.BuildingSlotChange{SlotID: s.ID, SID: 500 + s.SlotIndex + 1, StackNum: 0, Deleted: true})
					rem -= s.StackCount
					continue
				}
				s.StackCount -= rem
				changes = append(changes, domainguild.BuildingSlotChange{SlotID: s.ID, SID: 500 + s.SlotIndex + 1, StackNum: s.StackCount, Deleted: false})
				rem = 0
			}
			kept = append(kept, s)
		}
		r.warehouse[req.GuildID] = kept
	}
	g.Funds -= req.MoneyCost
	g.Experience -= req.ExpCost
	if req.NewGuildLevel > g.Level {
		g.Level = req.NewGuildLevel
	}
	g.Buildings[req.ExtendID] = req.TargetTID
	return &domainguild.CompleteBuildingResult{OK: true, SlotChanges: changes}, nil
}
func (r *fix64MultiRepo) Update(_ context.Context, g *domainguild.Guild) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.guilds[g.ID] = r.cloneGuildLocked(g)
	return nil
}
func (r *fix64MultiRepo) Delete(context.Context, int64) error { return nil }

func newFix64GameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	posRows := make([]json.RawMessage, 0, 11)
	for i := 1; i <= 11; i++ {
		raw := fmt.Sprintf(`{"id":%d,"mid":49,"tid":1,"build_type":1,"pos_x":%d,"pos_y":%d,"pos_dir":0}`, i, 100*i, 200*i)
		posRows = append(posRows, json.RawMessage(raw))
	}
	bRows := []json.RawMessage{
		json.RawMessage(`{"id":1,"code_name":"EXT_POINT","name":"Đất trống","type":3,"level":0,"num_limit":-1}`),
		json.RawMessage(`{"id":2,"code_name":"BUILD100001","name":"Đại sảnh cấp 1","type":1,"level":1,"num_limit":1}`),
		json.RawMessage(`{"id":3,"code_name":"BUILD100002","name":"Nhà cấp 1","type":1,"level":1,"num_limit":2,"money_cost":60000,"exp_cost":192000,"gen_m_cost":300,"sp_m_cost":100,"pre_building":"2"}`),
		json.RawMessage(`{"id":4,"code_name":"BUILD100004","name":"Học viện cấp 1","type":1,"level":1,"num_limit":1,"money_cost":630000,"exp_cost":1008000,"gen_m_cost":1500,"rare_m_cost":800,"sp_m_cost":1000,"pre_building":"6","func_script":"showGuildSkillPanel"}`),
		json.RawMessage(`{"id":5,"code_name":"BUILD100003","name":"Kho cấp 1","type":1,"level":1,"num_limit":1,"pre_building":"2","func_script":"showGuildWarehouse;showDonatePanel"}`),
		json.RawMessage(`{"id":6,"code_name":"BUILD100001","name":"Đại sảnh cấp 2","type":1,"level":2,"num_limit":1,"money_cost":1260000,"exp_cost":2016000,"gen_m_cost":3000,"rare_m_cost":1600,"sp_m_cost":2000,"pre_building":"2|3|5"}`),
		json.RawMessage(`{"id":7,"code_name":"BUILD100001","name":"Đại sảnh cấp 3","type":1,"level":3,"num_limit":1,"money_cost":2400000,"exp_cost":3840000,"pre_building":"6|8|5|4"}`),
		json.RawMessage(`{"id":10,"code_name":"EXT_POINT","name":"Đang xây","type":1,"level":0,"num_limit":-1}`),
	}
	mgr := gamedata.NewManager(&fix64GDRepo{
		tables: map[string][]json.RawMessage{
			models.TableExtendPosition: posRows,
			models.TableBuilding:       bRows,
		},
	}, zaptest.NewLogger(t))
	if err := mgr.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return mgr
}

func setupFix64Fixture(t *testing.T) (*Handler, *fix64MultiRepo, map[int64]*fix64Transport) {
	t.Helper()
	repo := newFix64MultiRepo()
	now := time.Now()
	repo.guilds[1] = &domainguild.Guild{ID: 1, Name: "Alpha", LeaderID: 1, Level: 1, Buildings: map[int]int{}, CreatedAt: now}
	repo.guilds[2] = &domainguild.Guild{ID: 2, Name: "Beta", LeaderID: 3, Level: 1, Buildings: map[int]int{}, CreatedAt: now}
	repo.members[1] = []*domainguild.GuildMember{{ID: 1, GuildID: 1, CharacterID: 1, Rank: 1}, {ID: 2, GuildID: 1, CharacterID: 2, Rank: 6}}
	repo.members[2] = []*domainguild.GuildMember{{ID: 3, GuildID: 2, CharacterID: 3, Rank: 1}}

	c1, c2, c3 := domainchar.NewCharacter(uuid.New(), "Boss1", 1, 0), domainchar.NewCharacter(uuid.New(), "Mem1", 1, 0), domainchar.NewCharacter(uuid.New(), "Boss2", 1, 0)
	c1.ID, c2.ID, c3.ID = 1, 2, 3
	charSvc := appchar.NewService(&gTestCharRepo{chars: map[int64]*domainchar.Character{1: c1, 2: c2, 3: c3}}, zaptest.NewLogger(t))
	gSvc := appguild.NewService(repo, charSvc, zaptest.NewLogger(t))

	h := NewHandler(zaptest.NewLogger(t))
	h.SetCharacterService(charSvc)
	h.SetGuildService(gSvc)
	h.SetGameDataManager(newFix64GameData(t))
	trans := map[int64]*fix64Transport{1: {}, 2: {}, 3: {}}
	return h, repo, trans
}

func makeCtx(charID int64, tr *fix64Transport, h *Handler) *infrartmp.RPCContext {
	c := infrartmp.NewConnection(uint32(charID), gStubConn{}, nil, h.logger)
	c.SetTransport(tr)
	c.SetSceneInfo(guildMapID, 1)
	return &infrartmp.RPCContext{Context: context.Background(), CharacterID: fmt.Sprintf("%d", charID), Connection: c}
}
