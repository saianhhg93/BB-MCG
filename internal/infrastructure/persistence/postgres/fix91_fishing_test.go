// FIX_91 against the compose database: ties go to who scored first, ranks are written once, prizes are claimed once and in time,
// and a timed title starts again after it ran out.
package postgres

import (
	"context"
	"testing"
	"time"
)

func TestFix91_RealDBFishingContest(t *testing.T) {
	pool := openFix80ATestPool(t)
	repo, ctx := NewFishingRepository(&Database{pool: pool}), context.Background()
	const season = "1999-01-03"
	clean := func() {
		if _, err := pool.Exec(ctx, "delete from player.fishing_contest_entries where season = '1999-01-03'"); err != nil {
			t.Fatal(err)
		}
	}
	clean()
	defer clean()
	check := func(ok bool, what string, got ...any) {
		t.Helper()
		if !ok {
			t.Fatalf("%s: %v", what, got)
		}
	}
	for id, name := range map[int64]string{-911: "A", -912: "B", -913: "C", -914: "D"} {
		if err := repo.Join(ctx, season, id, name); err != nil {
			t.Fatal(err)
		}
	}
	_, ok, err := repo.AddScore(ctx, season, -999, 5)
	check(!ok && err == nil, "stranger scored", err)
	for _, step := range []struct {
		id     int64
		points int
		want   int
	}{{-911, 10, 10}, {-912, 4, 4}, {-912, 6, 10}, {-913, 28, 28}} {
		score, ok, err := repo.AddScore(ctx, season, step.id, step.points)
		check(ok && err == nil && score == step.want, "add score", step, score, err)
	}
	if err := repo.Join(ctx, season, -913, "C2"); err != nil {
		t.Fatal(err)
	}
	st, err := repo.Standing(ctx, season, -912)
	check(err == nil && st.Joined && st.Score == 10 && st.Place == 3, "standing", st, err)
	st, err = repo.Standing(ctx, season, -999)
	check(err == nil && !st.Joined, "stranger standing", st, err)
	board, err := repo.Board(ctx, season, 2)
	check(err == nil && len(board) == 2 && board[0].Name == "C2" && board[1].CharacterID == -911, "board", board, err)
	top, err := repo.Settle(ctx, season)
	check(err == nil && len(top) == 3 && top[0].CharacterID == -913 && top[2].CharacterID == -912, "settle", top, err)
	top, err = repo.Settle(ctx, season)
	check(err == nil && len(top) == 0, "second settle", top, err)
	_, ok, err = repo.AddScore(ctx, season, -911, 50)
	check(!ok && err == nil, "score after closing", err)
	_, place, err := repo.Claim(ctx, -913, "1999-01-04")
	check(err == nil && place == 0, "claim too late", place, err)
	got, place, err := repo.Claim(ctx, -913, season)
	check(err == nil && got == season && place == 1, "claim", got, place, err)
	_, place, _ = repo.Claim(ctx, -913, season)
	check(place == 0, "claimed twice", place)
	if err := repo.Unclaim(ctx, season, -913); err != nil {
		t.Fatal(err)
	}
	_, place, _ = repo.Claim(ctx, -913, season)
	check(place == 1, "claim after giving back", place)
	_, place, _ = repo.Claim(ctx, -914, season)
	check(place == 0, "claim without a rank", place)
}

func TestFix91_RealDBTimedTitle(t *testing.T) {
	pool, ctx := openFix80ATestPool(t), context.Background()
	const titleID = 142
	var charID int64
	err := pool.QueryRow(ctx, "select c.id from player.characters c where not exists (select 1 from player.character_titles t where t.character_id = c.id and t.title_id = $1) limit 1", titleID).Scan(&charID)
	if err != nil {
		t.Skipf("no character without the title: %v", err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, "delete from player.character_titles where character_id = $1 and title_id = $2", charID, titleID)
	}()
	repo, titles := NewFishingRepository(&Database{pool: pool}), NewTitleRepository(&Database{pool: pool})
	for _, step := range []struct {
		expires time.Duration
		has     bool
	}{{-time.Hour, false}, {time.Hour, true}, {-time.Hour, true}} {
		if err := repo.GrantTimedTitle(ctx, charID, titleID, time.Now().Add(step.expires)); err != nil {
			t.Fatal(err)
		}
		if has, err := titles.HasTitle(ctx, charID, titleID); err != nil || has != step.has {
			t.Fatalf("after %v: has=%v err=%v", step.expires, has, err)
		}
	}
}
