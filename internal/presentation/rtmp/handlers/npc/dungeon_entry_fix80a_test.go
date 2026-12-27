// FIX_80A Part B tests: Desert Treasure entry checks, ticket rollback, and exit NPCs 190/194.
package npc

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	appscene "mcgame-server/internal/application/scene"
	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/config"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

type dtTestCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *dtTestCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	if c, ok := r.chars[id]; ok {
		return c.Clone(), nil
	}
	return nil, errors.New("char not found")
}
func (r *dtTestCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *dtTestCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *dtTestCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *dtTestCharRepo) Create(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c.Clone()
	return nil
}
func (r *dtTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c.Clone()
	return nil
}
func (r *dtTestCharRepo) Delete(_ context.Context, id int64) error {
	delete(r.chars, id)
	return nil
}
func (r *dtTestCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *dtTestCharRepo) UpdatePosition(_ context.Context, id int64, pos domainchar.Position) error {
	if c := r.chars[id]; c != nil {
		c.MapID, c.PosX, c.PosY, c.Direction = pos.MapID, pos.X, pos.Y, pos.Direction
	}
	return nil
}
func (r *dtTestCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *dtTestCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type dtTestItemRepo struct {
	nextID int64
	items  map[int64]*domainitem.Item
}

func newDTTestItemRepo() *dtTestItemRepo {
	return &dtTestItemRepo{nextID: 1, items: make(map[int64]*domainitem.Item)}
}
func (r *dtTestItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	if it, ok := r.items[id]; ok {
		return it.Clone(), nil
	}
	return nil, errors.New("item not found")
}
func (r *dtTestItemRepo) FindByCharacterID(_ context.Context, cid int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *dtTestItemRepo) FindByCharacterAndSlotType(_ context.Context, cid int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *dtTestItemRepo) FindBySlot(_ context.Context, cid int64, st domainitem.SlotType, slotIdx int) (*domainitem.Item, error) {
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st && it.SlotIndex == slotIdx {
			return it.Clone(), nil
		}
	}
	return nil, errors.New("slot empty")
}
func (r *dtTestItemRepo) FindEquipped(_ context.Context, cid int64) ([]*domainitem.Item, error) {
	return r.FindByCharacterAndSlotType(context.Background(), cid, domainitem.SlotTypeEquipped)
}
func (r *dtTestItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	it.ID = r.nextID
	r.nextID++
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *dtTestItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *dtTestItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *dtTestItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *dtTestItemRepo) MoveItem(_ context.Context, id int64, st domainitem.SlotType, slotIdx int) error {
	if it, ok := r.items[id]; ok {
		it.SlotType, it.SlotIndex = st, slotIdx
	}
	return nil
}
func (r *dtTestItemRepo) UpdateStack(_ context.Context, id int64, stack int) error {
	if it, ok := r.items[id]; ok {
		it.StackCount = stack
	}
	return nil
}
func (r *dtTestItemRepo) FindFirstEmptySlot(_ context.Context, cid int64, st domainitem.SlotType, maxSlots int) (int, error) {
	used := map[int]bool{}
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			used[it.SlotIndex] = true
		}
	}
	for i := 0; i < maxSlots; i++ {
		if !used[i] {
			return i, nil
		}
	}
	return -1, errors.New("inventory full")
}
func (r *dtTestItemRepo) CountBySlotType(_ context.Context, cid int64, st domainitem.SlotType) (int, error) {
	n := 0
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			n++
		}
	}
	return n, nil
}

type spyNPCTransport struct {
	msgs []struct {
		method string
		args   []interface{}
	}
}

func (s *spyNPCTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	cp := make([]interface{}, len(args))
	copy(cp, args)
	s.msgs = append(s.msgs, struct {
		method string
		args   []interface{}
	}{method, cp})
	return nil
}
func (s *spyNPCTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return s.WriteCommand(ctx, method, args)
}
func (s *spyNPCTransport) WriteResult(_ context.Context, _ int64, _ interface{}) error { return nil }
func (s *spyNPCTransport) WriteError(_ context.Context, _ int64, _ error) error        { return nil }
func (s *spyNPCTransport) Kind() string                                                { return "spy" }
func (s *spyNPCTransport) Close() error                                                { return nil }

type npcMemDungeonRepo struct {
	failCreate bool
	nextID     int64
	runs       map[int64]*dungeonrun.Run
}

func (r *npcMemDungeonRepo) CreateRun(_ context.Context, d string, l int64, ch, diff int, st, en time.Time, mids []int64) (int64, error) {
	if r.failCreate {
		return 0, errors.New("forced create failure")
	}
	r.nextID++
	run := &dungeonrun.Run{ID: r.nextID, Dungeon: d, LeaderID: l, ChannelID: ch, Difficulty: diff, StartedAt: st, EndAt: en, Status: dungeonrun.RunStatusActive, Members: map[int64]*dungeonrun.Member{}}
	for i, mid := range mids {
		run.Members[mid] = &dungeonrun.Member{RunID: r.nextID, CharacterID: mid, JoinOrder: i + 1, Status: dungeonrun.MemberStatusIn, RewardState: dungeonrun.RewardStateNone}
	}
	r.runs[r.nextID] = run
	return r.nextID, nil
}
func (r *npcMemDungeonRepo) ListActiveRuns(context.Context) ([]*dungeonrun.Run, error) {
	return nil, nil
}
func (r *npcMemDungeonRepo) UpdateProgress(_ context.Context, id int64, p dungeonrun.Progress) (bool, error) {
	if run, ok := r.runs[id]; ok {
		run.Progress = p.Clone()
		return true, nil
	}
	return false, nil
}
func (r *npcMemDungeonRepo) MarkMemberLeft(_ context.Context, id, cid int64) (bool, int64, bool, error) {
	run, ok := r.runs[id]
	if !ok {
		return false, 0, false, nil
	}
	m, ok := run.Members[cid]
	if !ok || m.Status != dungeonrun.MemberStatusIn {
		return false, run.LeaderID, run.Status == dungeonrun.RunStatusEnded, nil
	}
	m.Status = dungeonrun.MemberStatusLeft
	var active []*dungeonrun.Member
	for _, mm := range run.Members {
		if mm.Status == dungeonrun.MemberStatusIn {
			active = append(active, mm)
		}
	}
	if len(active) == 0 {
		run.Status = dungeonrun.RunStatusEnded
		return true, 0, true, nil
	}
	sort.Slice(active, func(i, j int) bool { return active[i].JoinOrder < active[j].JoinOrder })
	if run.LeaderID == cid {
		run.LeaderID = active[0].CharacterID
	}
	return true, run.LeaderID, false, nil
}
func (r *npcMemDungeonRepo) SetLeader(context.Context, int64, int64) (bool, error) { return true, nil }
func (r *npcMemDungeonRepo) EndRun(context.Context, int64) (bool, error)           { return true, nil }
func (r *npcMemDungeonRepo) SetMemberPendingReward(context.Context, int64, int64, dungeonrun.PendingReward) (bool, error) {
	return true, nil
}
func (r *npcMemDungeonRepo) ClaimMemberReward(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (r *npcMemDungeonRepo) SetMemberDailyReward(ctx context.Context, runID, charID int64, rw dungeonrun.PendingReward, _ string) (bool, error) {
	return r.SetMemberPendingReward(ctx, runID, charID, rw)
}
func (r *npcMemDungeonRepo) ListDailyRewarded(context.Context, string, string, []int64) ([]int64, error) {
	return nil, nil
}
func (r *npcMemDungeonRepo) RevertMemberRewardPending(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (r *npcMemDungeonRepo) ListPendingRewards(context.Context, int64) ([]dungeonrun.PendingRewardRecord, error) {
	return nil, nil
}

type staticGroupRepo struct {
	group *domaingroup.Group
}

func (r *staticGroupRepo) Create(_ context.Context, g *domaingroup.Group) (*domaingroup.Group, error) {
	r.group = g
	return g, nil
}
func (r *staticGroupRepo) FindByID(context.Context, int64) (*domaingroup.Group, error) {
	return r.group, nil
}
func (r *staticGroupRepo) FindByMember(context.Context, int64) (*domaingroup.Group, error) {
	return r.group, nil
}
func (r *staticGroupRepo) Update(context.Context, *domaingroup.Group) error { return nil }
func (r *staticGroupRepo) Delete(context.Context, int64) error              { return nil }
func (r *staticGroupRepo) ListByMap(context.Context, int) ([]*domaingroup.Group, error) {
	return nil, nil
}

func desertSpec(t *testing.T) dungeonrun.DungeonSpec {
	t.Helper()
	spec, ok := dungeonrun.SpecByKey(dungeonrun.DesertTreasureKey)
	if !ok {
		t.Fatal("desert treasure spec missing")
	}
	return spec
}

func countBagTemplate(t *testing.T, svc *appitem.Service, charID int64, tid int) int {
	t.Helper()
	items, err := svc.GetInventory(context.Background(), charID)
	if err != nil {
		t.Fatalf("GetInventory(%d): %v", charID, err)
	}
	total := 0
	for _, it := range items {
		if it != nil && it.TemplateID == tid && it.SlotType == domainitem.SlotTypeBag {
			total += it.StackCount
		}
	}
	return total
}

func TestDesertTreasureEntry_MissingTicketAndRollback(t *testing.T) {
	logger := zaptest.NewLogger(t)
	charRepo := &dtTestCharRepo{chars: map[int64]*domainchar.Character{
		1: {ID: 1, Name: "Leader", Level: 60, MapID: 14},
		2: {ID: 2, Name: "Alice", Level: 65, MapID: 14},
		3: {ID: 3, Name: "NoTicketBob", Level: 70, MapID: 14},
	}}
	charSvc := appchar.NewService(charRepo, logger)
	sceneSvc := appscene.NewService(charRepo, nil, nil, nil, logger)
	sm := infrartmp.NewSceneManager()
	srv := infrartmp.NewServer(config.RTMPConfig{}, logger, nil)

	itemRepo := newDTTestItemRepo()
	itemSvc := appitem.NewService(itemRepo, logger)
	_, _ = itemSvc.AddItemToSlot(context.Background(), 1, 293, domainitem.ItemTypeConsumable, 1, false, domainitem.SlotTypeBag)
	_, _ = itemSvc.AddItemToSlot(context.Background(), 2, 293, domainitem.ItemTypeConsumable, 1, false, domainitem.SlotTypeBag)

	g := &domaingroup.Group{
		ID:       10,
		LeaderID: 1,
		Members: []domaingroup.Member{
			{CharID: 1, IsLeader: true},
			{CharID: 2},
			{CharID: 3},
		},
	}
	groupSvc := appgroup.NewService(&staticGroupRepo{group: g})

	dRepo := &npcMemDungeonRepo{runs: make(map[int64]*dungeonrun.Run)}
	dSvc := dungeonrun.NewService(dRepo)

	h := NewHandler(sceneSvc, charSvc, nil, sm, nil, logger)
	h.SetItemService(itemSvc)
	h.SetGroupService(groupSvc)
	h.SetRTMPServer(srv)
	h.SetDungeonRunService(dSvc)

	var leaderSpy *spyNPCTransport
	for _, cid := range []int64{1, 2, 3} {
		conn := infrartmp.NewConnection(uint32(cid), nil, nil, logger)
		spy := &spyNPCTransport{}
		conn.SetTransport(spy)
		conn.SetChannelID(1)
		conn.SetSession("s", "a", "u")
		conn.SetCharacter(strconv.FormatInt(cid, 10))
		conn.SetSceneInfo(14, cid)
		sm.AddToScene(1, 14, conn)
		srv.RegisterConnection(conn)
		if cid == 1 {
			leaderSpy = spy
		}
	}

	ctx := &infrartmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: srv.GetConnection(1)}
	if err := h.enterDungeon(ctx, 1, 198, desertSpec(t), 1, false); err != nil {
		t.Fatalf("enterDesertTreasure err: %v", err)
	}
	if countBagTemplate(t, itemSvc, 1, 293) != 1 || countBagTemplate(t, itemSvc, 2, 293) != 1 {
		t.Fatal("tickets must not be consumed when any member fails validation")
	}
	foundName := false
	for _, m := range leaderSpy.msgs {
		if m.method == "onNpcMsg" && len(m.args) >= 2 {
			if s, ok := m.args[1].(string); ok && strings.Contains(s, "NoTicketBob") {
				foundName = true
			}
		}
	}
	if !foundName {
		t.Fatalf("expected error message naming NoTicketBob, got %+v", leaderSpy.msgs)
	}

	_, _ = itemSvc.AddItemToSlot(context.Background(), 3, 293, domainitem.ItemTypeConsumable, 1, false, domainitem.SlotTypeBag)
	dRepo.failCreate = true
	if err := h.enterDungeon(ctx, 1, 198, desertSpec(t), 1, false); err != nil {
		t.Fatalf("enterDesertTreasure rollback err: %v", err)
	}
	if countBagTemplate(t, itemSvc, 1, 293) != 1 || countBagTemplate(t, itemSvc, 2, 293) != 1 || countBagTemplate(t, itemSvc, 3, 293) != 1 {
		t.Fatal("all tickets must be refunded when CreateRun fails")
	}

	for _, exitNPC := range []int{190, 194} {
		spec := findInstanceExitByNPC(exitNPC)
		if spec == nil || spec.TargetMap != 14 || !spec.KeepQuests || exitLabelForSpec(spec) != "Rời phó bản" {
			t.Fatalf("unexpected exit spec for NPC %d: %+v", exitNPC, spec)
		}
	}
}

func TestDesertTreasureEntry_RollbackPreservesBoundAndSyncsSlots(t *testing.T) {
	logger := zaptest.NewLogger(t)
	charRepo := &dtTestCharRepo{chars: map[int64]*domainchar.Character{
		1: {ID: 1, Name: "Leader", Level: 60, MapID: 14},
		2: {ID: 2, Name: "Alice", Level: 65, MapID: 14},
	}}
	charSvc := appchar.NewService(charRepo, logger)
	sceneSvc := appscene.NewService(charRepo, nil, nil, nil, logger)
	sm := infrartmp.NewSceneManager()
	srv := infrartmp.NewServer(config.RTMPConfig{}, logger, nil)

	itemRepo := newDTTestItemRepo()
	_ = itemRepo.Create(context.Background(), &domainitem.Item{
		CharacterID: 1, TemplateID: 293, ItemType: domainitem.ItemTypeConsumable, StackCount: 1, IsBound: true, SlotType: domainitem.SlotTypeBag, SlotIndex: 2,
	})
	_ = itemRepo.Create(context.Background(), &domainitem.Item{
		CharacterID: 2, TemplateID: 293, ItemType: domainitem.ItemTypeConsumable, StackCount: 2, IsBound: true, SlotType: domainitem.SlotTypeBag, SlotIndex: 4,
	})
	itemSvc := appitem.NewService(itemRepo, logger)

	g := &domaingroup.Group{
		ID:       10,
		LeaderID: 1,
		Members:  []domaingroup.Member{{CharID: 1, IsLeader: true}, {CharID: 2}},
	}
	dRepo := &npcMemDungeonRepo{failCreate: true, runs: make(map[int64]*dungeonrun.Run)}
	h := NewHandler(sceneSvc, charSvc, nil, sm, nil, logger)
	h.SetItemService(itemSvc)
	h.SetGroupService(appgroup.NewService(&staticGroupRepo{group: g}))
	h.SetRTMPServer(srv)
	h.SetDungeonRunService(dungeonrun.NewService(dRepo))

	spies := map[int64]*spyNPCTransport{}
	for _, cid := range []int64{1, 2} {
		conn := infrartmp.NewConnection(uint32(cid), nil, nil, logger)
		spy := &spyNPCTransport{}
		spies[cid] = spy
		conn.SetTransport(spy)
		conn.SetChannelID(1)
		conn.SetSession("s", "a", "u")
		conn.SetCharacter(strconv.FormatInt(cid, 10))
		conn.SetSceneInfo(14, cid)
		sm.AddToScene(1, 14, conn)
		srv.RegisterConnection(conn)
	}

	ctx := &infrartmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: srv.GetConnection(1)}
	if err := h.enterDungeon(ctx, 1, 198, desertSpec(t), 1, false); err != nil {
		t.Fatalf("enterDesertTreasure err: %v", err)
	}

	it1, _ := itemSvc.GetInventory(context.Background(), 1)
	if len(it1) != 1 || !it1[0].IsBound || it1[0].StackCount != 1 || it1[0].SlotIndex != 2 {
		t.Fatalf("leader ticket rollback mismatch: %+v", it1)
	}
	it2, _ := itemSvc.GetInventory(context.Background(), 2)
	if len(it2) != 1 || !it2[0].IsBound || it2[0].StackCount != 2 || it2[0].SlotIndex != 4 {
		t.Fatalf("member ticket rollback mismatch: %+v", it2)
	}
	hasDel1, hasAdd1 := false, false
	for _, m := range spies[1].msgs {
		if m.method == "onDelCharactorSlot" {
			hasDel1 = true
		}
		if m.method == "onAddCharactorSlot" {
			hasAdd1 = true
		}
	}
	if !hasDel1 || !hasAdd1 {
		t.Fatalf("leader rollback must delete old slot and re-add restored item, got %+v", spies[1].msgs)
	}
	hasAdd2 := false
	for _, m := range spies[2].msgs {
		if m.method == "onAddCharactorSlot" {
			hasAdd2 = true
		}
	}
	if hasAdd2 {
		t.Fatalf("member stack=2 rollback must not add extra slot, got %+v", spies[2].msgs)
	}
}
