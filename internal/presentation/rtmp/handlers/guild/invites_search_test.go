// Unit tests for guild invitations (inviteToMyGuild/inviteReturned) and SQLi-safe getGuildInfo/getGuildList.
package guild

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appguild "mcgame-server/internal/application/guild"
	domainchar "mcgame-server/internal/domain/character"
	domainguild "mcgame-server/internal/domain/guild"
	domainsocial "mcgame-server/internal/domain/social"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

type gStubConn struct{}

func (gStubConn) Read([]byte) (int, error)         { return 0, nil }
func (gStubConn) Write(b []byte) (int, error)      { return len(b), nil }
func (gStubConn) Close() error                     { return nil }
func (gStubConn) LocalAddr() net.Addr              { return nil }
func (gStubConn) RemoteAddr() net.Addr             { return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 1935} }
func (gStubConn) SetDeadline(time.Time) error      { return nil }
func (gStubConn) SetReadDeadline(time.Time) error  { return nil }
func (gStubConn) SetWriteDeadline(time.Time) error { return nil }

type gTestCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *gTestCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *gTestCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *gTestCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *gTestCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *gTestCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *gTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c
	return nil
}
func (r *gTestCharRepo) Delete(context.Context, int64) error                              { return nil }
func (r *gTestCharRepo) ExistsByName(context.Context, string) (bool, error)               { return false, nil }
func (r *gTestCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }
func (r *gTestCharRepo) UpdateStats(context.Context, int64, int, int, int) error          { return nil }
func (r *gTestCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type gTestRepo struct {
	g       *domainguild.Guild
	members map[int64]*domainguild.GuildMember
}

func (r *gTestRepo) Create(context.Context, *domainguild.Guild) error { return nil }
func (r *gTestRepo) GetByID(_ context.Context, id int64) (*domainguild.Guild, error) {
	if r.g != nil && r.g.ID == id {
		return r.g, nil
	}
	return nil, nil
}
func (r *gTestRepo) GetByName(context.Context, string) (*domainguild.Guild, error) { return r.g, nil }
func (r *gTestRepo) GetByMemberID(_ context.Context, cid int64) (*domainguild.Guild, error) {
	if _, ok := r.members[cid]; ok {
		return r.g, nil
	}
	return nil, nil
}
func (r *gTestRepo) ListGuilds(context.Context) ([]*domainguild.Guild, error) {
	return []*domainguild.Guild{r.g}, nil
}
func (r *gTestRepo) GetMembers(context.Context, int64) ([]*domainguild.GuildMember, error) {
	var out []*domainguild.GuildMember
	for _, m := range r.members {
		out = append(out, m)
	}
	return out, nil
}
func (r *gTestRepo) GetMemberByID(_ context.Context, cid int64) (*domainguild.GuildMember, error) {
	return r.members[cid], nil
}
func (r *gTestRepo) AddMember(_ context.Context, gid, cid int64, rank int) error {
	r.members[cid] = &domainguild.GuildMember{GuildID: gid, CharacterID: cid, Rank: rank}
	r.g.Population++
	return nil
}
func (r *gTestRepo) RemoveMember(context.Context, int64, int64) error          { return nil }
func (r *gTestRepo) UpdateMemberRank(context.Context, int64, int64, int) error { return nil }
func (r *gTestRepo) AddMemberContribution(context.Context, int64, int64, int64, int64, int64) error {
	return nil
}
func (r *gTestRepo) SetMemberContribution(context.Context, int64, int64, int64, int64, int64) error {
	return nil
}
func (r *gTestRepo) UpdateLeader(context.Context, int64, int64, int64) error { return nil }
func (r *gTestRepo) CreateApplication(context.Context, *domainguild.GuildApplication) error {
	return nil
}
func (r *gTestRepo) GetApplicationByID(context.Context, int64) (*domainguild.GuildApplication, error) {
	return nil, nil
}
func (r *gTestRepo) GetApplicationByCharacterID(context.Context, int64) (*domainguild.GuildApplication, error) {
	return nil, nil
}
func (r *gTestRepo) ListApplications(context.Context, int64) ([]*domainguild.GuildApplication, error) {
	return nil, nil
}
func (r *gTestRepo) DeleteApplication(context.Context, int64) error { return nil }
func (r *gTestRepo) SaveRankSettings(context.Context, int64, int64, []map[string]interface{}) error {
	return nil
}
func (r *gTestRepo) LoadRankSettings(context.Context, int64) ([]map[string]interface{}, error) {
	return nil, nil
}
func (r *gTestRepo) SaveBankPageCount(context.Context, int64, int64, int) error { return nil }
func (r *gTestRepo) LoadBankPageCount(context.Context, int64) (int, error)      { return 1, nil }
func (r *gTestRepo) ListWarehouseSlots(context.Context, int64) ([]*domainguild.GuildWarehouseSlot, error) {
	return nil, nil
}
func (r *gTestRepo) UpsertWarehouseMaterial(context.Context, int64, int, int) (*domainguild.GuildWarehouseSlot, error) {
	return nil, nil
}
func (r *gTestRepo) UpdateWarehouseSlot(context.Context, int64, int64, int, int) error { return nil }
func (r *gTestRepo) DeleteWarehouseSlot(context.Context, int64, int64) error           { return nil }
func (r *gTestRepo) GetGuildSkillIDs(context.Context, int64) ([]int, error)            { return nil, nil }
func (r *gTestRepo) GetGuildSkillLevels(context.Context, int64) (map[int]int, error)   { return nil, nil }
func (r *gTestRepo) UpsertGuildSkill(context.Context, int64, int, int) error           { return nil }
func (r *gTestRepo) GetGuildBuildings(context.Context, int64) (map[int]int, error) {
	return map[int]int{}, nil
}
func (r *gTestRepo) SetGuildBuildings(context.Context, int64, map[int]int) error { return nil }
func (r *gTestRepo) AddGuildResources(context.Context, int64, int64, int64) (int64, int64, error) {
	return 0, 0, nil
}
func (r *gTestRepo) DevelopGuildSkill(context.Context, domainguild.DevelopSkillRequest) (*domainguild.DevelopSkillResult, error) {
	return &domainguild.DevelopSkillResult{OK: true}, nil
}
func (r *gTestRepo) CompleteGuildBuilding(context.Context, domainguild.CompleteBuildingRequest) (*domainguild.CompleteBuildingResult, error) {
	return &domainguild.CompleteBuildingResult{OK: true}, nil
}
func (r *gTestRepo) Update(context.Context, *domainguild.Guild) error { return nil }
func (r *gTestRepo) Delete(context.Context, int64) error              { return nil }

type gSearchStore struct {
	lastKeyword string
}

func (s *gSearchStore) SearchGuildsSafe(_ context.Context, kw string, _ int) ([]*domainsocial.GuildSearchRow, error) {
	s.lastKeyword = kw
	return []*domainsocial.GuildSearchRow{
		{ID: 9, Name: "Dragon", LeaderID: 1, Level: 5, Population: 1, MaxPopulation: 50},
	}, nil
}

func TestGuildInviteAndSafeSearch(t *testing.T) {
	c1 := domainchar.NewCharacter(uuid.New(), "GuildBoss", 1, 0)
	c1.ID, c1.Level = 1, 50
	c2 := domainchar.NewCharacter(uuid.New(), "Recruit", 2, 1)
	c2.ID, c2.Level = 2, 35

	charSvc := appchar.NewService(&gTestCharRepo{chars: map[int64]*domainchar.Character{1: c1, 2: c2}}, zaptest.NewLogger(t))
	gRepo := &gTestRepo{
		g:       &domainguild.Guild{ID: 9, Name: "Dragon", LeaderID: 1, Level: 5, Population: 1, MaxPopulation: 50},
		members: map[int64]*domainguild.GuildMember{1: {GuildID: 9, CharacterID: 1, Rank: domainguild.RankLeader}},
	}
	gSvc := appguild.NewService(gRepo, charSvc, zaptest.NewLogger(t))
	searchStore := &gSearchStore{}

	h := NewHandler(zaptest.NewLogger(t))
	h.SetCharacterService(charSvc)
	h.SetGuildService(gSvc)
	h.SetPhase4Repository(searchStore)

	ctx1 := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: infrartmp.NewConnection(1, gStubConn{}, nil, zaptest.NewLogger(t))}
	ctx2 := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "2", Connection: infrartmp.NewConnection(2, gStubConn{}, nil, zaptest.NewLogger(t))}

	_, _ = h.InviteToMyGuild(ctx1, []interface{}{float64(2)})
	_, _ = h.InviteReturned(ctx2, []interface{}{map[string]interface{}{"agree": float64(1)}})
	if _, joined := gRepo.members[2]; !joined {
		t.Fatalf("expected target character added to guild on inviteReturned(agree=1)")
	}

	info, _ := h.GetGuildInfo(ctx1, []interface{}{float64(9)})
	infoMap := info.(map[string]interface{})
	if infoMap["name"] != "Dragon" {
		t.Fatalf("GetGuildInfo unexpected response: %+v", infoMap)
	}

	_, _ = h.GetGuildList(ctx1, []interface{}{"' OR 1=1 --"})
	if searchStore.lastKeyword != "' OR 1=1 --" {
		t.Fatalf("expected parameterized SearchGuildsSafe to receive literal sentinel, got %q", searchStore.lastKeyword)
	}
	searchStore.lastKeyword = ""
	badRes, _ := h.GetGuildList(ctx1, []interface{}{strings.Repeat("a", 50)})
	if len(badRes.(map[string]interface{})) != 0 || searchStore.lastKeyword != "" {
		t.Fatalf("expected overlong keyword blocked before DB call")
	}
	badCtrl, _ := h.GetGuildList(ctx1, []interface{}{"bad\x00name"})
	if len(badCtrl.(map[string]interface{})) != 0 || searchStore.lastKeyword != "" {
		t.Fatalf("expected control-byte keyword blocked before DB call")
	}
}
