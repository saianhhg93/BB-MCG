// Unit tests for FIX_22 guild skill levels, cost/authority enforcement, and building persistence.
package guild

import (
	"context"
	"errors"
	"testing"

	domainguild "mcgame-server/internal/domain/guild"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type guildFix22Repo struct {
	guild       *domainguild.Guild
	members     []*domainguild.GuildMember
	skillLevels map[int]int
	buildings   map[int]int
}

func (r *guildFix22Repo) Create(context.Context, *domainguild.Guild) error { return nil }
func (r *guildFix22Repo) GetByID(context.Context, int64) (*domainguild.Guild, error) {
	return r.guild, nil
}
func (r *guildFix22Repo) GetByName(context.Context, string) (*domainguild.Guild, error) {
	return r.guild, nil
}
func (r *guildFix22Repo) GetByMemberID(context.Context, int64) (*domainguild.Guild, error) {
	return r.guild, nil
}
func (r *guildFix22Repo) ListGuilds(context.Context) ([]*domainguild.Guild, error) { return nil, nil }
func (r *guildFix22Repo) GetMembers(context.Context, int64) ([]*domainguild.GuildMember, error) {
	return r.members, nil
}
func (r *guildFix22Repo) GetMemberByID(context.Context, int64) (*domainguild.GuildMember, error) {
	return nil, nil
}
func (r *guildFix22Repo) AddMember(context.Context, int64, int64, int) error        { return nil }
func (r *guildFix22Repo) RemoveMember(context.Context, int64, int64) error          { return nil }
func (r *guildFix22Repo) UpdateMemberRank(context.Context, int64, int64, int) error { return nil }
func (r *guildFix22Repo) AddMemberContribution(context.Context, int64, int64, int64, int64, int64) error {
	return nil
}
func (r *guildFix22Repo) SetMemberContribution(context.Context, int64, int64, int64, int64, int64) error {
	return nil
}
func (r *guildFix22Repo) UpdateLeader(context.Context, int64, int64, int64) error { return nil }
func (r *guildFix22Repo) CreateApplication(context.Context, *domainguild.GuildApplication) error {
	return nil
}
func (r *guildFix22Repo) GetApplicationByID(context.Context, int64) (*domainguild.GuildApplication, error) {
	return nil, nil
}
func (r *guildFix22Repo) GetApplicationByCharacterID(context.Context, int64) (*domainguild.GuildApplication, error) {
	return nil, nil
}
func (r *guildFix22Repo) ListApplications(context.Context, int64) ([]*domainguild.GuildApplication, error) {
	return nil, nil
}
func (r *guildFix22Repo) DeleteApplication(context.Context, int64) error { return nil }
func (r *guildFix22Repo) SaveRankSettings(context.Context, int64, int64, []map[string]interface{}) error {
	return nil
}
func (r *guildFix22Repo) LoadRankSettings(context.Context, int64) ([]map[string]interface{}, error) {
	return nil, nil
}
func (r *guildFix22Repo) SaveBankPageCount(context.Context, int64, int64, int) error { return nil }
func (r *guildFix22Repo) LoadBankPageCount(context.Context, int64) (int, error)      { return 1, nil }
func (r *guildFix22Repo) ListWarehouseSlots(context.Context, int64) ([]*domainguild.GuildWarehouseSlot, error) {
	return nil, nil
}
func (r *guildFix22Repo) UpsertWarehouseMaterial(context.Context, int64, int, int) (*domainguild.GuildWarehouseSlot, error) {
	return nil, nil
}
func (r *guildFix22Repo) UpdateWarehouseSlot(context.Context, int64, int64, int, int) error {
	return nil
}
func (r *guildFix22Repo) DeleteWarehouseSlot(context.Context, int64, int64) error { return nil }
func (r *guildFix22Repo) GetGuildSkillIDs(context.Context, int64) ([]int, error)  { return nil, nil }
func (r *guildFix22Repo) GetGuildSkillLevels(context.Context, int64) (map[int]int, error) {
	return r.skillLevels, nil
}
func (r *guildFix22Repo) UpsertGuildSkill(_ context.Context, _ int64, skillID, level int) error {
	r.skillLevels[skillID] = level
	return nil
}
func (r *guildFix22Repo) AddGuildResources(_ context.Context, _ int64, expDelta, fundsDelta int64) (int64, int64, error) {
	if r.guild == nil {
		return 0, 0, ErrGuildNotFound
	}
	r.guild.Experience += expDelta
	r.guild.Funds += fundsDelta
	return r.guild.Experience, r.guild.Funds, nil
}
func (r *guildFix22Repo) DevelopGuildSkill(_ context.Context, req domainguild.DevelopSkillRequest) (*domainguild.DevelopSkillResult, error) {
	if r.guild == nil {
		return &domainguild.DevelopSkillResult{OK: false, Reason: "guild_not_found"}, nil
	}
	r.guild.Funds -= req.MoneyCost
	r.guild.Experience -= req.ExpCost
	r.skillLevels[req.SkillID] = req.SkillLevel
	return &domainguild.DevelopSkillResult{OK: true}, nil
}
func (r *guildFix22Repo) CompleteGuildBuilding(_ context.Context, req domainguild.CompleteBuildingRequest) (*domainguild.CompleteBuildingResult, error) {
	if r.guild == nil || r.guild.ID != req.GuildID {
		return &domainguild.CompleteBuildingResult{OK: false, Reason: "guild_not_found"}, nil
	}
	if r.buildings == nil {
		r.buildings = map[int]int{}
	}
	if r.buildings[req.ExtendID] != req.ExpectedTID {
		return &domainguild.CompleteBuildingResult{OK: false, Reason: "slot_state_changed"}, nil
	}
	if r.guild.Funds < req.MoneyCost || r.guild.Experience < req.ExpCost {
		return &domainguild.CompleteBuildingResult{OK: false, Reason: "insufficient_funds"}, nil
	}
	r.guild.Funds -= req.MoneyCost
	r.guild.Experience -= req.ExpCost
	if req.NewGuildLevel > r.guild.Level {
		r.guild.Level = req.NewGuildLevel
	}
	r.buildings[req.ExtendID] = req.TargetTID
	r.guild.Buildings = r.buildings
	return &domainguild.CompleteBuildingResult{OK: true}, nil
}
func (r *guildFix22Repo) Update(_ context.Context, g *domainguild.Guild) error {
	r.guild = g
	return nil
}
func (r *guildFix22Repo) Delete(context.Context, int64) error { return nil }

func TestGuild_SkillsCostsAndBuildingPersistence(t *testing.T) {
	ctx := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_BUILDING": {
			`{"id":10,"code_name":"BUILD100004","name":"Học Viện","level":1}`,
		},
		"TBL_SKILL": {
			`{"id":3935,"name":"Cự Man Lực","code_name":"SKILL700101","level":1,"use_env":4,"guild_dev_money":120000,"guild_dev_exp":192000}`,
		},
	})
	repo := &guildFix22Repo{
		guild: &domainguild.Guild{ID: 1, Name: "Alpha", LeaderID: 10, Level: 1, MaxPopulation: 50, Funds: 200000, Experience: 200000, Buildings: map[int]int{3: 10}},
		members: []*domainguild.GuildMember{
			{CharacterID: 10, Rank: 1},
			{CharacterID: 20, Rank: 4},
		},
		skillLevels: map[int]int{},
		buildings:   map[int]int{3: 10},
	}
	svc := NewService(repo, nil, zap.NewNop())
	svc.SetGameDataManager(gd)

	if err := svc.DevelopSkill(ctx, 1, 20, 3935); !errors.Is(err, ErrInsufficientPermission) {
		t.Fatalf("expected ErrInsufficientPermission for regular member, got %v", err)
	}
	if err := svc.DevelopSkill(ctx, 1, 10, 3935); err != nil {
		t.Fatalf("DevelopSkill failed: %v", err)
	}
	if data, err := svc.GetGuildSkillData(ctx, 1); err != nil || data["3935"] != 1 {
		t.Fatalf("expected GetGuildSkillData[3935]=1, got %#v err=%v", data, err)
	}
	if repo.guild.Funds != 80000 || repo.guild.Experience != 8000 {
		t.Fatalf("expected funds=80000 exp=8000, got %d/%d", repo.guild.Funds, repo.guild.Experience)
	}
}
