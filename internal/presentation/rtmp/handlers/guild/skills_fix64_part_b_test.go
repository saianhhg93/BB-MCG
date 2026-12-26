// FIX_64 Part B tests: developSkill validation (all rejected cases deduct nothing), level 1->2,
// concurrent double-click, flat getGuildPrivateSkillData vs wrapped onShowGuildSkillPanel, and N1 ExecBuildFunc.
package guild

import (
	"context"
	"errors"
	"sync"
	"testing"

	appguild "mcgame-server/internal/application/guild"
	domainguild "mcgame-server/internal/domain/guild"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func fix64PartBGameData(t *testing.T) *struct {
	h    *Handler
	repo *fix64MultiRepo
	svc  *appguild.Service
} {
	t.Helper()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_BUILDING": {
			`{"id":2,"code_name":"BUILD100001","name":"Đại sảnh","level":1,"func_script":"showDonatePanel"}`,
			`{"id":5,"code_name":"BUILD100002","name":"Kho","level":1,"func_script":"showGuildWarehouse"}`,
			`{"id":10,"code_name":"BUILD100004","name":"Học Viện","level":1,"func_script":"showGuildSkillPanel"}`,
		},
		"TBL_SKILL": {
			`{"id":3935,"name":"Cự Man Lực","code_name":"SKILL700101","level":1,"use_env":4,"guild_dev_money":120000,"guild_dev_exp":192000}`,
			`{"id":3940,"name":"Cự Man Lực","code_name":"SKILL700101","level":2,"use_env":4,"guild_dev_money":252000,"guild_dev_exp":403200}`,
			`{"id":3945,"name":"Cự Man Lực","code_name":"SKILL700101NO","level":7,"use_env":4,"guild_dev_money":1,"guild_dev_exp":1}`,
			`{"id":5246,"name":"Thủ Thuật Nấu Ăn","code_name":"SKILL534701","level":1,"use_env":4,"guild_dev_money":240000,"guild_dev_exp":259274}`,
			`{"id":5256,"name":"Thủ Thuật Chế Dược","code_name":"SKILL534801","level":1,"use_env":4,"guild_dev_money":240000,"guild_dev_exp":259274}`,
			`{"id":5266,"name":"Thuật Mê Tông","code_name":"SKILL534901","level":1,"use_env":4,"guild_dev_money":240000,"guild_dev_exp":259274}`,
			`{"id":5276,"name":"Thuật Truy Tông","code_name":"SKILL535001","level":1,"use_env":4,"guild_dev_money":240000,"guild_dev_exp":259274}`,
			`{"id":1001,"name":"Skill Nghề","code_name":"SKILL1001","level":1,"use_env":1,"guild_dev_money":0,"guild_dev_exp":0}`,
		},
	})
	repo := newFix64MultiRepo()
	repo.guilds[1] = &domainguild.Guild{
		ID: 1, Name: "Test", LeaderID: 10, Level: 1,
		Experience: 1000000, Funds: 1000000,
		Buildings:   map[int]int{},
		SkillLevels: map[int]int{},
	}
	repo.members[1] = []*domainguild.GuildMember{
		{GuildID: 1, CharacterID: 10, Rank: domainguild.RankLeader},
		{GuildID: 1, CharacterID: 20, Rank: domainguild.RankMember},
	}

	svc := appguild.NewService(repo, nil, zap.NewNop())
	svc.SetGameDataManager(gd)
	h := NewHandler(zap.NewNop())
	h.SetGuildService(svc)
	h.SetGameDataManager(gd)
	return &struct {
		h    *Handler
		repo *fix64MultiRepo
		svc  *appguild.Service
	}{h: h, repo: repo, svc: svc}
}

func TestFIX64B_DevelopSkillValidationOrderAndConcurrency(t *testing.T) {
	ctx := context.Background()
	fx := fix64PartBGameData(t)

	if err := fx.svc.DevelopSkill(ctx, 1, 20, 3935); !errors.Is(err, appguild.ErrInsufficientPermission) {
		t.Fatalf("rank>2 err=%v", err)
	}
	if err := fx.svc.DevelopSkill(ctx, 999, 10, 3935); !errors.Is(err, appguild.ErrNotInGuild) {
		t.Fatalf("wrong guild err=%v", err)
	}
	if err := fx.svc.DevelopSkill(ctx, 1, 10, 1001); !errors.Is(err, appguild.ErrInvalidGuildSkill) {
		t.Fatalf("non use_env=4 err=%v", err)
	}
	if err := fx.svc.DevelopSkill(ctx, 1, 10, 3945); !errors.Is(err, appguild.ErrInvalidGuildSkill) {
		t.Fatalf("NO lv7 err=%v", err)
	}
	for _, lockedID := range []int{5246, 5256, 5266, 5276} {
		if err := fx.svc.DevelopSkill(ctx, 1, 10, lockedID); !errors.Is(err, appguild.ErrGuildSkillLocked) {
			t.Fatalf("locked %d err=%v, want ErrGuildSkillLocked", lockedID, err)
		}
	}
	if err := fx.svc.DevelopSkill(ctx, 1, 10, 3935); !errors.Is(err, appguild.ErrGuildAcademyRequired) {
		t.Fatalf("missing academy err=%v", err)
	}
	if fx.repo.guilds[1].Funds != 1000000 || fx.repo.guilds[1].Experience != 1000000 {
		t.Fatalf("rejected calls must not deduct resources")
	}

	fx.repo.guilds[1].Buildings[1] = 10
	if err := fx.svc.DevelopSkill(ctx, 1, 10, 3940); !errors.Is(err, appguild.ErrGuildLevelTooLow) {
		t.Fatalf("guild lv1 developing lv2 err=%v", err)
	}
	fx.repo.guilds[1].Level = 2
	if err := fx.svc.DevelopSkill(ctx, 1, 10, 3940); !errors.Is(err, appguild.ErrGuildSkillOrderInvalid) {
		t.Fatalf("skipping lv1->lv2 err=%v", err)
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			errs[idx] = fx.svc.DevelopSkill(ctx, 1, 10, 3935)
		}(i)
	}
	wg.Wait()
	okCount := 0
	for _, e := range errs {
		if e == nil {
			okCount++
		}
	}
	if okCount != 1 {
		t.Fatalf("concurrent develop lv1 okCount=%d errs=%v, want 1", okCount, errs)
	}
	if fx.repo.guilds[1].Funds != 880000 || fx.repo.guilds[1].Experience != 808000 {
		t.Fatalf("funds/exp after concurrent lv1 = (%d, %d), want (880000, 808000)", fx.repo.guilds[1].Funds, fx.repo.guilds[1].Experience)
	}

	if err := fx.svc.DevelopSkill(ctx, 1, 10, 3935); !errors.Is(err, appguild.ErrGuildSkillAlreadyDeveloped) {
		t.Fatalf("repeat lv1 err=%v", err)
	}
	if err := fx.svc.DevelopSkill(ctx, 1, 10, 3940); err != nil {
		t.Fatalf("develop lv2 err=%v", err)
	}
	if fx.repo.guilds[1].Funds != 628000 || fx.repo.guilds[1].Experience != 404800 {
		t.Fatalf("funds/exp after lv2 = (%d, %d), want (628000, 404800)", fx.repo.guilds[1].Funds, fx.repo.guilds[1].Experience)
	}
}

func TestFIX64B_SplitSkillPayloadsAndN1ExecBuildFunc(t *testing.T) {
	fx := fix64PartBGameData(t)
	fx.repo.guilds[1].Buildings[1] = 10
	fx.repo.guilds[1].SkillLevels[3935] = 1
	fx.repo.guilds[1].SkillDevData = map[string]interface{}{"3935": 1}

	tr := &fix64Transport{}
	rpcCtx := makeCtx(10, tr, fx.h)

	flat, err := fx.h.GetGuildPrivateSkillData(rpcCtx, nil)
	if err != nil {
		t.Fatalf("GetGuildPrivateSkillData err=%v", err)
	}
	flatMap, ok := flat.(map[string]interface{})
	if !ok || flatMap["3935"] != 1 || flatMap["gid"] != nil || flatMap["skillDevData"] != nil {
		t.Fatalf("getGuildPrivateSkillData must return flat {id:1}, got %#v", flat)
	}

	wrapped, err := fx.h.buildGuildSkillPanelPayload(context.Background(), 10)
	if err != nil || wrapped["gid"] != int64(1) || wrapped["skillDevData"] == nil {
		t.Fatalf("onShowGuildSkillPanel payload = %#v err=%v", wrapped, err)
	}

	for _, fn := range []string{"showGuildWarehouse", "showDonatePanel"} {
		if _, err := fx.h.ExecBuildFunc(rpcCtx, []interface{}{fn, float64(161)}); err == nil {
			t.Fatalf("N1: ExecBuildFunc(%s) must reject slot without that building func", fn)
		}
	}
	if _, err := fx.h.ExecBuildFunc(rpcCtx, []interface{}{"showGuildSkillPanel", float64(162)}); err == nil {
		t.Fatalf("N1: ExecBuildFunc(showGuildSkillPanel) must reject empty slot")
	}
	if _, err := fx.h.ExecBuildFunc(rpcCtx, []interface{}{"showGuildSkillPanel", float64(161)}); err != nil {
		t.Fatalf("ExecBuildFunc(showGuildSkillPanel) on academy slot err=%v", err)
	}
}
