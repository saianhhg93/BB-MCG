// Unit and concurrency tests for FIX_64 Part 0 guild building map, menus, validation, and isolation.
package guild

import (
	"errors"
	"sync"
	"testing"

	appguild "mcgame-server/internal/application/guild"
	domainguild "mcgame-server/internal/domain/guild"
)

func TestFIX64Part0_EmptyMapMenusAndRules(t *testing.T) {
	h, repo, trans := setupFix64Fixture(t)
	ctx1 := makeCtx(1, trans[1], h)
	ctx2 := makeCtx(2, trans[2], h)

	raw, err := h.CreateGuildBuildings(ctx1, nil)
	if err != nil {
		t.Fatalf("CreateGuildBuildings failed: %v", err)
	}
	list := raw.([]interface{})
	if len(list) != 11 {
		t.Fatalf("expected 11 plots, got %d", len(list))
	}
	for _, entry := range list {
		m := entry.(map[string]interface{})
		if m["layer"] != "0" || m["tid"] != "1" {
			t.Fatalf("expected empty plot, got %+v", m)
		}
	}

	menuRaw, err := h.ClickBuild(ctx1, []interface{}{float64(1), float64(999)})
	if err != nil {
		t.Fatalf("ClickBuild empty failed: %v", err)
	}
	if _, ok := trans[1].last("onExtBuildFuncList"); !ok {
		t.Fatalf("expected onExtBuildFuncList callback")
	}
	menu := menuRaw.(map[string]interface{})
	if menu["1"].(map[string]interface{})["func"] != "showNewBuildManager" {
		t.Fatalf("unexpected empty menu: %+v", menu)
	}
	memMenu, err := h.ClickBuild(ctx2, []interface{}{float64(1), float64(3)})
	if err != nil {
		t.Fatalf("ClickBuild member empty failed: %v", err)
	}
	if _, hasOpt := memMenu.(map[string]interface{})["1"]; hasOpt {
		t.Fatalf("member should not see build option")
	}

	if _, err := h.ExecBuildFunc(ctx1, []interface{}{"showNewBuildManager", float64(1), float64(3)}); err != nil {
		t.Fatalf("ExecBuildFunc showNewBuildManager failed: %v", err)
	}
	if _, ok := trans[1].last("onShowNewBuildManager"); !ok {
		t.Fatalf("expected onShowNewBuildManager push")
	}

	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(1), float64(6), float64(constructionCreateMode), float64(49)}); !errors.Is(err, appguild.ErrInvalidBuildingState) {
		t.Fatalf("expected non-lv1 create rejected, got %v", err)
	}
	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(1), float64(5), float64(constructionCreateMode), float64(49)}); !errors.Is(err, appguild.ErrInvalidBuildingState) {
		t.Fatalf("expected missing pre_building rejected, got %v", err)
	}
	if _, err := h.ConstructBuild(ctx2, []interface{}{float64(10), float64(2), float64(constructionCreateMode), float64(49)}); !errors.Is(err, appguild.ErrInsufficientPermission) {
		t.Fatalf("expected member construct rejected, got %v", err)
	}

	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(10), float64(2), float64(constructionCreateMode), float64(49)}); err != nil {
		t.Fatalf("ConstructBuild Hall lv1 failed: %v", err)
	}
	cb, ok := trans[1].last("onCreateBuild")
	if !ok {
		t.Fatalf("expected onCreateBuild")
	}
	cbMap := cb.args[0].(map[string]interface{})
	if cbMap["tid"] != constructionPlaceholderTID || cbMap["buildState"] != "2" || cbMap["id"] != 170 {
		t.Fatalf("unexpected onCreateBuild payload: %+v", cbMap)
	}
	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(1), float64(2), float64(constructionCreateMode), float64(49)}); !errors.Is(err, appguild.ErrInvalidBuildingState) {
		t.Fatalf("expected num_limit rejected for second Hall, got %v", err)
	}
	if _, err := h.FinishCreate(ctx1, []interface{}{float64(170)}); err != nil {
		t.Fatalf("FinishCreate Hall lv1 failed: %v", err)
	}
	if repo.guilds[1].Buildings[10] != 2 {
		t.Fatalf("expected Hall lv1 saved at slot 10, got %+v", repo.guilds[1].Buildings)
	}
	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(10), float64(7), float64(constructionUpgradeMode), float64(49)}); !errors.Is(err, appguild.ErrInvalidBuildingState) {
		t.Fatalf("expected extendId rejected on upgrade, got %v", err)
	}
	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(170), float64(7), float64(constructionUpgradeMode), float64(49)}); !errors.Is(err, appguild.ErrInvalidBuildingState) {
		t.Fatalf("expected skip-level upgrade rejected, got %v", err)
	}
	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(170), float64(3), float64(constructionUpgradeMode), float64(49)}); !errors.Is(err, appguild.ErrInvalidBuildingState) {
		t.Fatalf("expected cross-family upgrade rejected, got %v", err)
	}

	repo.guilds[1].Buildings[10] = 7
	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(5), float64(5), float64(constructionCreateMode), float64(49)}); err != nil {
		t.Fatalf("expected higher-level Hall (lv3) to satisfy pre_building=2 for Warehouse lv1, got %v", err)
	}
	if _, err := h.FinishCreate(ctx1, []interface{}{float64(165)}); err != nil {
		t.Fatalf("FinishCreate Warehouse lv1 failed: %v", err)
	}
	whMenu, err := h.ClickBuild(ctx1, []interface{}{float64(165), float64(1)})
	if err != nil {
		t.Fatalf("ClickBuild warehouse failed: %v", err)
	}
	if _, ok := trans[1].last("onGuildBuildFuncList"); !ok {
		t.Fatalf("expected onGuildBuildFuncList")
	}
	if len(whMenu.(map[string]interface{})) < 4 {
		t.Fatalf("expected info + warehouse + donate menu items, got %+v", whMenu)
	}
}

func TestFIX64Part0_IsolationCancelResourcesAndConcurrentFinish(t *testing.T) {
	h, repo, trans := setupFix64Fixture(t)
	ctx1 := makeCtx(1, trans[1], h)
	ctx3 := makeCtx(3, trans[3], h)

	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(1), float64(2), float64(constructionCreateMode), float64(49)}); err != nil {
		t.Fatalf("guild 1 construct slot 1 failed: %v", err)
	}
	if _, err := h.ConstructBuild(ctx3, []interface{}{float64(1), float64(2), float64(constructionCreateMode), float64(49)}); err != nil {
		t.Fatalf("guild 2 construct slot 1 failed: %v", err)
	}
	if _, err := h.ResetConstruction(ctx3, []interface{}{float64(161)}); err != nil {
		t.Fatalf("guild 2 cancel slot 1 failed: %v", err)
	}
	cancelCB, ok := trans[3].last("onCancelCreate")
	if !ok {
		t.Fatalf("expected onCancelCreate on guild 2")
	}
	cancelMap := cancelCB.args[0].(map[string]interface{})
	if cancelMap["bid"] != 161 || cancelMap["ext"] == nil {
		t.Fatalf("unexpected onCancelCreate payload: %+v", cancelMap)
	}
	if h.getConstructionState(1, 1) == nil {
		t.Fatalf("guild 1 construction should be unaffected by guild 2 cancel")
	}
	if _, err := h.FinishCreate(ctx3, []interface{}{float64(161)}); err == nil {
		t.Fatalf("guild 2 should not finish guild 1 construction")
	}
	if _, err := h.FinishCreate(ctx1, []interface{}{float64(161)}); err != nil {
		t.Fatalf("guild 1 finish slot 1 failed: %v", err)
	}

	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(2), float64(3), float64(constructionCreateMode), float64(49)}); err != nil {
		t.Fatalf("start House lv1 without resources should succeed for progress panel: %v", err)
	}
	if _, err := h.FinishCreate(ctx1, []interface{}{float64(162)}); !errors.Is(err, appguild.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
	repo.guilds[1].Funds = 100000
	repo.guilds[1].Experience = 300000
	if _, err := h.FinishCreate(ctx1, []interface{}{float64(162)}); !errors.Is(err, appguild.ErrInsufficientMaterials) {
		t.Fatalf("expected ErrInsufficientMaterials, got %v", err)
	}
	if repo.guilds[1].Funds != 100000 || repo.guilds[1].Experience != 300000 {
		t.Fatalf("expected no deduction on insufficient materials")
	}
	repo.warehouse[1] = []*domainguild.GuildWarehouseSlot{
		{ID: 1, GuildID: 1, SlotIndex: 0, TemplateID: guildMaterialNormalTemplate, StackCount: 300},
		{ID: 2, GuildID: 1, SlotIndex: 1, TemplateID: guildMaterialSpecialTemplate, StackCount: 150},
	}

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, callErr := h.FinishCreate(ctx1, []interface{}{float64(162)})
			errs <- callErr
		}()
	}
	wg.Wait()
	close(errs)
	successes := 0
	for callErr := range errs {
		if callErr == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected exactly 1 concurrent FinishCreate success, got %d", successes)
	}
	if repo.guilds[1].Funds != 40000 || repo.guilds[1].Experience != 108000 {
		t.Fatalf("expected single deduction, got funds=%d exp=%d", repo.guilds[1].Funds, repo.guilds[1].Experience)
	}
	if _, ok := trans[1].last("onDelGuildSlot"); !ok {
		t.Fatalf("expected onDelGuildSlot push for consumed 2026 stack")
	}
	if _, ok := trans[1].last("onUpGuildSlotStackNum"); !ok {
		t.Fatalf("expected onUpGuildSlotStackNum push for partial 2039 stack")
	}

	repo.guilds[1].Buildings[5] = 5
	repo.guilds[1].Funds = 2000000
	repo.guilds[1].Experience = 3000000
	repo.warehouse[1] = []*domainguild.GuildWarehouseSlot{
		{ID: 10, GuildID: 1, SlotIndex: 0, TemplateID: guildMaterialNormalTemplate, StackCount: 3000},
		{ID: 11, GuildID: 1, SlotIndex: 1, TemplateID: guildMaterialRareTemplate, StackCount: 1600},
		{ID: 12, GuildID: 1, SlotIndex: 2, TemplateID: guildMaterialSpecialTemplate, StackCount: 2000},
	}
	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(161), float64(6), float64(constructionUpgradeMode), float64(49)}); err != nil {
		t.Fatalf("ConstructBuild upgrade Hall lv2 failed: %v", err)
	}
	upCB, ok := trans[1].last("reloadBuild")
	if !ok || upCB.args[0].(map[string]interface{})["tid"] != "2" || upCB.args[0].(map[string]interface{})["buildState"] != "6" {
		t.Fatalf("unexpected upgrade reloadBuild payload: %+v", upCB)
	}
	if _, err := h.FinishUpgrade(ctx1, []interface{}{float64(161)}); err != nil {
		t.Fatalf("FinishUpgrade Hall lv2 failed: %v", err)
	}
	if repo.guilds[1].Buildings[1] != 6 || repo.guilds[1].Level != 2 || repo.guilds[1].Funds != 740000 || repo.guilds[1].Experience != 984000 {
		t.Fatalf("unexpected guild state after Hall lv2 upgrade: %+v", repo.guilds[1])
	}
}
