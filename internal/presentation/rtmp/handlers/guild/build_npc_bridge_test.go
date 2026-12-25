// Unit tests for FIX_64 Part 0 guild building signpost NPC bridge (Flash #1009 guard and dynamic menus).
package guild

import (
	"context"
	"testing"
)

func TestFIX64Part0_BuildNPCBridge(t *testing.T) {
	h, repo, trans := setupFix64Fixture(t)
	ctx1 := makeCtx(1, trans[1], h)
	ctx2 := makeCtx(2, trans[2], h)

	_, opts, err := h.BuildNPCMenu(ctx1, 1, 1103, 1)
	if err != nil {
		t.Fatalf("BuildNPCMenu empty manager failed: %v", err)
	}
	if len(opts) != 1 || opts[0]["func"] != "guild_build_new" {
		t.Fatalf("unexpected empty manager options: %+v", opts)
	}
	_, memOpts, err := h.BuildNPCMenu(ctx2, 2, 1103, 1)
	if err != nil {
		t.Fatalf("BuildNPCMenu empty member failed: %v", err)
	}
	if len(memOpts) != 0 {
		t.Fatalf("expected no options for member on empty plot, got %+v", memOpts)
	}

	if handled, err := h.ExecBuildNPCScript(ctx1, 1, "buildInfo"); err != nil || !handled {
		t.Fatalf("ExecBuildNPCScript buildInfo empty failed: handled=%v err=%v", handled, err)
	}
	if _, crashed := trans[1].last("onShowBuildInfo"); crashed {
		t.Fatalf("must not push onShowBuildInfo for an empty plot")
	}
	if _, alerted := trans[1].last("a"); !alerted {
		t.Fatalf("expected alert when requesting info on an empty plot")
	}

	if handled, err := h.ExecBuildNPCScript(ctx1, 1, "startConstruction"); err != nil || !handled {
		t.Fatalf("ExecBuildNPCScript startConstruction failed: handled=%v err=%v", handled, err)
	}
	newCB, ok := trans[1].last("onShowNewBuildManager")
	if !ok || newCB.args[0] != 1 {
		t.Fatalf("expected onShowNewBuildManager(1), got %+v", newCB)
	}

	if _, err := h.ConstructBuild(ctx1, []interface{}{float64(1), float64(2), float64(constructionCreateMode), float64(49)}); err != nil {
		t.Fatalf("ConstructBuild Hall lv1 failed: %v", err)
	}
	if active := h.ActiveBuildExtIDs(context.Background(), 1); !active[1] {
		t.Fatalf("expected ActiveBuildExtIDs[1]=true, got %+v", active)
	}
	_, progOpts, err := h.BuildNPCMenu(ctx1, 1, 1103, 1)
	if err != nil || len(progOpts) != 1 || progOpts[0]["func"] != "guild_build_progress" {
		t.Fatalf("unexpected progress menu: %+v err=%v", progOpts, err)
	}
	if handled, err := h.ExecBuildNPCScript(ctx1, 1, "guild_build_progress"); err != nil || !handled {
		t.Fatalf("ExecBuildNPCScript progress failed: handled=%v err=%v", handled, err)
	}
	if cb, ok := trans[1].last("onShowBuildProgress"); !ok || cb.args[0] != 161 {
		t.Fatalf("expected onShowBuildProgress(161), got %+v", cb)
	}

	if _, err := h.FinishCreate(ctx1, []interface{}{float64(161)}); err != nil {
		t.Fatalf("FinishCreate Hall lv1 failed: %v", err)
	}
	_, hallOpts, err := h.BuildNPCMenu(ctx1, 1, 1103, 1)
	if err != nil || len(hallOpts) != 2 || hallOpts[0]["func"] != "guild_build_info" || hallOpts[1]["func"] != "guild_build_upgrade" {
		t.Fatalf("unexpected Hall lv1 menu: %+v err=%v", hallOpts, err)
	}
	if handled, err := h.ExecBuildNPCScript(ctx1, 1, "guild_build_info"); err != nil || !handled {
		t.Fatalf("ExecBuildNPCScript info failed: handled=%v err=%v", handled, err)
	}
	if cb, ok := trans[1].last("onShowBuildInfo"); !ok || cb.args[0] != 161 {
		t.Fatalf("expected onShowBuildInfo(161), got %+v", cb)
	}
	if handled, err := h.ExecBuildNPCScript(ctx1, 1, "guild_build_upgrade"); err != nil || !handled {
		t.Fatalf("ExecBuildNPCScript upgrade failed: handled=%v err=%v", handled, err)
	}
	if cb, ok := trans[1].last("onShowUpgradeManager"); !ok || cb.args[0] != 161 {
		t.Fatalf("expected onShowUpgradeManager(161), got %+v", cb)
	}

	repo.guilds[1].Buildings[5] = 5
	_, whOpts, err := h.BuildNPCMenu(ctx1, 1, 1102, 5)
	if err != nil || len(whOpts) < 3 {
		t.Fatalf("unexpected Warehouse menu: %+v err=%v", whOpts, err)
	}
	if handled, err := h.ExecBuildNPCScript(ctx1, 1, "showGuildWarehouse"); err != nil || !handled {
		t.Fatalf("ExecBuildNPCScript warehouse failed: handled=%v err=%v", handled, err)
	}
	if cb, ok := trans[1].last("onShowGuildWarehouse"); !ok || cb.args[0] != guildWarehousePanelID {
		t.Fatalf("expected onShowGuildWarehouse(%d), got %+v", guildWarehousePanelID, cb)
	}
}
