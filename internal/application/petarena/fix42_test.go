// FIX_42 regressions: weekly seasons, level groups, daily turns, waits, client prices, points and awards.
package petarena

import (
	"context"
	"errors"
	"testing"
	"time"

	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/domain/petarena"
)

func TestFix42RegisterRulesAndLockedName(t *testing.T) {
	ctx := context.Background()
	f := newArenaFixture(8, map[int64]int{1: 80, 2: 34})
	wantErr(t, "level", f.svc.Register(ctx, 2, "A", teamConf(), false), ErrLevelTooLow)
	wantErr(t, "name", f.svc.Register(ctx, 1, keepTeamName, teamConf(), false), ErrTeamName)
	wantErr(t, "empty", f.svc.Register(ctx, 1, "A", nil, false), apppet.ErrDuelEmpty)
	f.register(t, false, 1)
	if f.teams.rules.Seats != 3 || f.teams.rules.MinTopGrowth != 1.9 || f.teams.rules.LeadPetTIDs != nil {
		t.Fatalf("rules = %+v", f.teams.rules)
	}
	if err := f.svc.Register(ctx, 1, "Other", teamConf(), false); err != nil {
		t.Fatal(err)
	}
	rows, err := f.svc.Enemies(ctx, 1, false)
	if err != nil || len(rows) != 1 || rows[0]["tName"] != "Team" || rows[0]["rid"] != 1 || rows[0]["max"] != 20 || rows[0]["lrank"] != -1 {
		t.Fatalf("self row = %v err = %v", rows, err)
	}
	if conf, _ := f.svc.ArenaFormation(ctx, 1, false); conf["conf1"] == nil {
		t.Fatal("formation not kept for the next season")
	}
}

func TestFix42FightTurnsCooldownAndPoints(t *testing.T) {
	ctx := context.Background()
	f := newArenaFixture(8, map[int64]int{1: 40, 2: 50, 3: 100})
	f.register(t, false, 1, 2, 3)
	_, err := f.svc.Fight(ctx, 1, 3, false)
	wantErr(t, "other group", err, ErrOpponent)
	_, err = f.svc.Fight(ctx, 1, 1, false)
	wantErr(t, "self", err, ErrOpponent)

	out, err := f.svc.Fight(ctx, 1, 2, false)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Won || out.DefenderName != "P2" || out.Entry.UsedFights != 1 || out.MaxCombo != 1 || out.DefenderRank != 1 {
		t.Fatalf("outcome = %+v", out)
	}
	if out.Reward.ArenaPointsGain != 20 || f.chars.chars[1].PetArenaPoint != 20 {
		t.Fatalf("points = %+v", out.Reward)
	}
	if out.Entry.CooldownEndsAtMS != f.clock.UnixMilli()+600000 {
		t.Fatalf("cooldown = %d", out.Entry.CooldownEndsAtMS)
	}
	_, err = f.svc.Fight(ctx, 1, 2, false)
	wantErr(t, "cooldown", err, ErrCooldown)

	f.duel.win = false
	f.clock = f.clock.Add(11 * time.Minute)
	if out, err = f.svc.Fight(ctx, 1, 2, false); err != nil || out.Won || out.Reward.ArenaPointsGain != 5 {
		t.Fatalf("loss = %+v err = %v", out, err)
	}
	log, _ := f.svc.Log(ctx, 2, false)
	if len(log) != 2 || log[0]["guest"] != true || log[0]["result"] != 1 || log[0]["pnt"] != 20 || log[1]["result"] != 2 || log[1]["h_name"] != "P1" {
		t.Fatalf("defender log = %v", log)
	}
	if len(f.repo.battles[0].Replay.Rounds) == 0 || f.repo.battles[0].AttackerPetID != 10 {
		t.Fatalf("battle = %+v", f.repo.battles[0])
	}
}

func TestFix42TurnsRunOutAndResetNextDay(t *testing.T) {
	ctx := context.Background()
	f := newArenaFixture(8, map[int64]int{1: 40, 2: 50})
	f.register(t, false, 1, 2)
	for i := 0; i < BaseDailyFights; i++ {
		if _, err := f.svc.Fight(ctx, 1, 2, false); err != nil {
			t.Fatalf("fight %d: %v", i+1, err)
		}
		f.clock = f.clock.Add(601 * time.Second)
	}
	_, err := f.svc.Fight(ctx, 1, 2, false)
	wantErr(t, "turns", err, ErrNoFights)
	if _, newMax, err := f.svc.BuyExtraFight(ctx, 1, false); err != nil || newMax != 21 {
		t.Fatalf("buy: %d %v", newMax, err)
	}
	if _, err := f.svc.Fight(ctx, 1, 2, false); err != nil {
		t.Fatalf("bought turn: %v", err)
	}
	f.clock = f.clock.AddDate(0, 0, 1)
	rows, _ := f.svc.Enemies(ctx, 1, false)
	for _, row := range rows {
		if row["cid"] == int64(1) && (row["today"] != 0 || row["max"] != 20) {
			t.Fatalf("daily reset missing: %v", row)
		}
	}
}

func TestFix42PricesMatchClient(t *testing.T) {
	ctx := context.Background()
	f := newArenaFixture(8, map[int64]int{1: 40, 2: 50})
	_, _, err := f.svc.BuyExtraFight(ctx, 1, false)
	wantErr(t, "unregistered", err, ErrNotRegistered)
	f.register(t, false, 1, 2)
	spent := int64(0)
	for i := 1; i <= 10; i++ {
		spent += int64(i * 5)
		char, _, err := f.svc.BuyExtraFight(ctx, 1, false)
		if err != nil || char.Gold != 1000-spent {
			t.Fatalf("purchase %d: gold %v err %v", i, char, err)
		}
	}
	_, _, err = f.svc.BuyExtraFight(ctx, 1, false)
	wantErr(t, "cap", err, ErrFightCap)

	if _, err := f.svc.Fight(ctx, 1, 2, false); err != nil {
		t.Fatal(err)
	}
	f.clock = f.clock.Add(9*time.Minute + 25*time.Second)
	before := f.chars.chars[1].Gold
	char, err := f.svc.ClearCooldown(ctx, 1, false)
	if err != nil || before-char.Gold != 2 {
		t.Fatalf("35 s left must cost 2 gold, paid %d err %v", before-char.Gold, err)
	}
	if again, err := f.svc.ClearCooldown(ctx, 1, false); err != nil || again.Gold != char.Gold {
		t.Fatalf("nothing left to skip must be free: %v", err)
	}
	f.repo.saveErr = errors.New("db down")
	f.repo.entries[arenaKey{1, weekSeason(f.clock)}] = petarena.Entry{CharacterID: 1, Season: weekSeason(f.clock), MaxFights: 20}
	if _, _, err := f.svc.BuyExtraFight(ctx, 1, false); err == nil || f.chars.chars[1].Gold != char.Gold {
		t.Fatalf("failed purchase must refund: gold %d err %v", f.chars.chars[1].Gold, err)
	}
}

func TestFix42SeasonAwardOnceFromLastWeek(t *testing.T) {
	ctx := context.Background()
	f := newArenaFixture(8, map[int64]int{1: 40, 2: 50, 3: 100})
	f.register(t, false, 1, 2, 3)
	if _, err := f.svc.Fight(ctx, 1, 2, false); err != nil {
		t.Fatal(err)
	}
	_, _, err := f.svc.ClaimSeasonReward(ctx, 1, false)
	wantErr(t, "running season", err, ErrNoAward)

	f.clock = f.clock.AddDate(0, 0, 7)
	f.chars.fail = errors.New("db down")
	if _, _, err := f.svc.ClaimSeasonReward(ctx, 2, false); err == nil {
		t.Fatal("credit failure must surface")
	}
	f.chars.fail = nil
	char, points, err := f.svc.ClaimSeasonReward(ctx, 2, false)
	if err != nil || points != seasonAward(0, 1) || char.PetArenaPoint != points {
		t.Fatalf("award after a failed credit: %d %v", points, err)
	}
	_, _, err = f.svc.ClaimSeasonReward(ctx, 2, false)
	wantErr(t, "second claim", err, ErrClaimed)
	if _, points, _ := f.svc.ClaimSeasonReward(ctx, 3, false); points != seasonAward(2, 0) {
		t.Fatalf("group C winner got %d", points)
	}
	if seasonAward(0, 0) != 2058 || seasonAward(0, 199) != 40 {
		t.Fatalf("award formula: %d %d", seasonAward(0, 0), seasonAward(0, 199))
	}
	f.register(t, false, 1)
	rows, _ := f.svc.Enemies(ctx, 1, false)
	if rows[0]["lrank"] != 0 {
		t.Fatalf("lrank = %v, want 0", rows[0]["lrank"])
	}
	groups, _ := f.svc.LastRanks(ctx)
	if first := groups["0"].([]map[string]interface{}); len(groups) != 6 || len(first) != 2 || first[0]["name"] != "P1" || first[0]["rank"] != 0 {
		t.Fatalf("last ranks = %v", groups)
	}
}

func TestFix42ActivityArenaIsSeparate(t *testing.T) {
	ctx := context.Background()
	f := newArenaFixture(8, map[int64]int{1: 40, 2: 50})
	f.register(t, true, 1, 2)
	if f.teams.rules.Seats != 3 || len(f.teams.rules.LeadPetTIDs) != 2 {
		t.Fatalf("event rules = %+v", f.teams.rules)
	}
	_, err := f.svc.Enemies(ctx, 1, false)
	wantErr(t, "regular arena", err, ErrNotRegistered)
	if _, err := f.svc.Fight(ctx, 1, 2, true); err != nil || f.chars.chars[1].PetArenaActPoint != 15 {
		t.Fatalf("event points = %d err = %v", f.chars.chars[1].PetArenaActPoint, err)
	}
	info := f.svc.ActivityInfo()["actinfo"].(map[string]interface{})
	if info["id"] != 1 || len(info["leadPetId"].([]interface{})) != 2 || info["endTime"].(float64) <= float64(f.clock.UnixMilli()) {
		t.Fatalf("actinfo = %v", info)
	}
	f.clock = f.clock.AddDate(0, 0, 21)
	if len(f.svc.ActivityInfo()) != 0 {
		t.Fatal("rest week must have no actinfo")
	}
	wantErr(t, "rest week", f.svc.Register(ctx, 1, "A", teamConf(), true), ErrActivityClosed)
	weeks, err := f.svc.LastActivityRanks(ctx)
	if err != nil || len(weeks) != 3 || len(weeks["0"].(map[string]interface{})["0"].([]map[string]interface{})) != 2 {
		t.Fatalf("weeks = %v err = %v", weeks, err)
	}
}

func TestFix42RankPanelAndSystemMessage(t *testing.T) {
	ctx := context.Background()
	f := newArenaFixture(8, map[int64]int{1: 40, 2: 50})
	f.register(t, false, 1, 2)
	if msg, _ := f.svc.SystemMessage(ctx, 0, false); len(msg) != 0 {
		t.Fatalf("no streak yet: %v", msg)
	}
	for i := 0; i < 3; i++ {
		if _, err := f.svc.Fight(ctx, 1, 2, false); err != nil {
			t.Fatal(err)
		}
		f.clock = f.clock.Add(601 * time.Second)
	}
	msg, _ := f.svc.SystemMessage(ctx, 0, false)
	if data, _ := msg["data"].([]interface{}); len(data) != 4 || data[0] != 1 || data[2] != "P1" || data[3] != 3 {
		t.Fatalf("message = %v", msg)
	}
	panel, _ := f.svc.RankPanel(ctx, 1, false)
	ranks, streaks := panel["r"].([]map[string]interface{}), panel["c"].([]map[string]interface{})
	if len(ranks) != 2 || ranks[0]["rank"] != 0 || ranks[0]["level"] != 40 || ranks[0]["tName"] != "Team" {
		t.Fatalf("r = %v", ranks)
	}
	if len(streaks) != 1 || streaks[0]["combo"] != 3 {
		t.Fatalf("c = %v", streaks)
	}
}
