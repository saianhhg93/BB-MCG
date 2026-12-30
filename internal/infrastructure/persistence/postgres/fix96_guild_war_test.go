// FIX_96 against the compose database: sign-up takes the fee once under a race, the draw pairs by rank and refunds the rest once, points
// and exits never go back, a war is settled once, and chests, consolation and titles are each paid as often as the rules allow.
package postgres

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appguildwar "mcgame-server/internal/application/guildwar"

	"github.com/jackc/pgx/v5/pgxpool"
)

const fix96Base = int64(9_600_000_000)

type fix96DB struct {
	t    *testing.T
	pool *pgxpool.Pool
	repo *GuildWarEventRepository
}

func (d fix96DB) exec(sql string) {
	d.t.Helper()
	if _, err := d.pool.Exec(context.Background(), "set local session_replication_role = replica; "+sql); err != nil {
		d.t.Fatal(err)
	}
}

func (d fix96DB) clean() {
	d.exec(`delete from player.guild_war_registrations where war < '2000-01-01'; delete from player.guild_war_matches where war < '2000-01-01';
		delete from player.guild_war_fighters where war < '2000-01-01'; delete from player.guild_war_title_claims where month < '2000-01-01';
		delete from player.guild_war_ranks where gid > 9600000000; delete from player.guild_members where guild_id > 9600000000;
		delete from player.guilds where id > 9600000000`)
}

func (d fix96DB) number(sql string, args ...any) int64 {
	d.t.Helper()
	var n int64
	if err := d.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		d.t.Fatal(err)
	}
	return n
}

func (d fix96DB) funds(guild int64) int64 {
	return d.number("select funds from player.guilds where id = $1", fix96Base+guild)
}

func newFix96DB(t *testing.T) fix96DB {
	pool := openFix80ATestPool(t)
	d := fix96DB{t, pool, NewGuildWarEventRepository(&Database{pool: pool})}
	d.clean()
	t.Cleanup(d.clean)
	for g := int64(1); g <= 7; g++ {
		level, funds := 10-g, int64(30_000_000)
		switch g {
		case 6:
			level = 1
		case 7:
			funds = 20_000_000
		}
		d.exec(fmt.Sprintf(`insert into player.guilds (id, name, leader_id, level, funds) values (%d, 'fix96 %d', %d, %d, %d);
			insert into player.guild_members (guild_id, character_id, rank, joined_at) values (%[1]d, %[3]d, 1, '1999-01-01'), (%[1]d, %[6]d, 6, '1999-01-29 13:30+00')`,
			fix96Base+g, g, fix96Base+g*10+1, level, funds, fix96Base+g*10+2))
	}
	return d
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func expect[T comparable](t *testing.T, what string, got, wanted T) {
	t.Helper()
	if got != wanted {
		t.Fatalf("%s: got %v, want %v", what, got, wanted)
	}
}

func TestFix96_RealDBGuildWar(t *testing.T) {
	d, ctx := newFix96DB(t), context.Background()
	const war = "1999-01-29"
	register := func(day string, id int64) string {
		return must[string](t)(d.repo.Register(ctx, day, fix96Base+id, 2, 20_000_000, 3_000_000))
	}
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if res, err := d.repo.Register(ctx, war, fix96Base+51, 2, 20_000_000, 3_000_000); err != nil {
				t.Error(err)
			} else if res == "ok" {
				ok.Add(1)
			}
		}()
	}
	wg.Wait()
	expect(t, "signed up once", ok.Load(), 1)
	expect(t, "fee once", d.funds(5), 27_000_000)
	expect(t, "member", register(war, 12), "not_leader")
	expect(t, "low guild", register(war, 61), "level")
	expect(t, "poor guild", register(war, 71), "funds")
	for _, id := range []int64{41, 31, 21, 11} {
		expect(t, "leader", register(war, id), "ok")
	}
	regs := must[[]appguildwar.Registration](t)(d.repo.Registrations(ctx, war))
	expect(t, "best first", fmt.Sprintln(len(regs), regs[0].GuildID-fix96Base, regs[0].Level, regs[4].GuildID-fix96Base, regs[0].Status), "5 1 9 5 waiting\n")

	var drawn atomic.Int32
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := d.repo.Draw(ctx, war, 16, []int{7, 8, 9})
			if err != nil {
				t.Error(err)
			}
			drawn.Add(int32(n))
		}()
	}
	wg.Wait()
	expect(t, "drawn once", drawn.Load(), 2)
	matches := must[[]appguildwar.Match](t)(d.repo.Matches(ctx, war))
	expect(t, "pairs", fmt.Sprint(matches), fmt.Sprintf("[{0 7 [%d %d] [fix96 1 fix96 2] open 0} {1 8 [%d %d] [fix96 3 fix96 4] open 0}]", fix96Base+1, fix96Base+2, fix96Base+3, fix96Base+4))
	expect(t, "odd one refunded once", d.funds(5), 30_000_000)
	expect(t, "drawn pays", d.funds(1), 27_000_000)
	expect(t, "after the draw", register(war, 51), "already")
	d.exec("update player.guilds set level = 5 where id = 9600000006")
	expect(t, "sign-up closed", register(war, 61), "closed")

	enter := func(id int64) bool { return must[bool](t)(d.repo.Enter(ctx, war, fix96Base+id)) }
	for _, id := range []int64{11, 12, 21, 22, 31} {
		expect(t, "enter", enter(id), true)
	}
	expect(t, "no match", enter(51), false)
	quit := func(id int64, state string) bool { return must[bool](t)(d.repo.Quit(ctx, war, fix96Base+id, state)) }
	expect(t, "left", quit(12, "left"), true)
	expect(t, "left twice", quit(12, "out"), false)
	expect(t, "comes back", enter(12), true)
	spend := func(points int, ids ...int64) string {
		real := make([]int64, len(ids))
		for i, id := range ids {
			real[i] = fix96Base + id
		}
		out := map[int64]string{}
		for _, f := range must[[]appguildwar.Fighter](t)(d.repo.Spend(ctx, war, real, points)) {
			out[f.CharacterID-fix96Base] = fmt.Sprintf("%d %s", f.Points, f.State)
		}
		return fmt.Sprint(out)
	}
	expect(t, "fight", spend(5, 11, 21), "map[11:95 in 21:95 in]")
	expect(t, "last points", spend(95, 21, 22), "map[21:0 out 22:5 in]")
	expect(t, "no points left", spend(5, 21), "map[]")
	expect(t, "out for good", enter(21), false)
	expect(t, "early chest", must[bool](t)(d.repo.TakeChest(ctx, war, fix96Base+11, 2)), false)
	expect(t, "early claim", must[bool](t)(d.repo.Claim(ctx, war, fix96Base+21)), false)

	settle := func(slot int, winner int64) bool {
		return must[bool](t)(d.repo.Settle(ctx, war, slot, winner, 600, 1000))
	}
	expect(t, "foreign winner", settle(0, fix96Base+3), false)
	expect(t, "settled", settle(0, fix96Base+1), true)
	expect(t, "settled once", settle(0, fix96Base+2), false)
	expect(t, "cancelled", settle(1, 0), true)
	expect(t, "guild exp", d.number("select experience from player.guilds where id = $1", fix96Base+1), 9000)
	expect(t, "loser exp", d.number("select experience from player.guilds where id = $1", fix96Base+2), 0)
	expect(t, "ranks", d.number("select sum(win_num) * 10000 + sum(total_time) from player.guild_war_ranks where gid > $1", fix96Base), 11200)
	expect(t, "no points after the war", spend(5, 11), "map[]")
	expect(t, "nobody leaves after the war", quit(11, "left"), false)

	chest := func(id int64) bool { return must[bool](t)(d.repo.TakeChest(ctx, war, fix96Base+id, 2)) }
	expect(t, "chests", fmt.Sprint(chest(11), chest(11), chest(11), chest(22), chest(31)), "true true false false false")
	if err := d.repo.ReturnChest(ctx, war, fix96Base+11); err != nil {
		t.Fatal(err)
	}
	expect(t, "chest given back", chest(11), true)
	claim := func(id int64) bool { return must[bool](t)(d.repo.Claim(ctx, war, fix96Base+id)) }
	expect(t, "claims", fmt.Sprint(claim(11), claim(21), claim(21), claim(22), claim(31), claim(51)), "false true false true true false")
	if err := d.repo.Unclaim(ctx, war, fix96Base+21); err != nil {
		t.Fatal(err)
	}
	expect(t, "claim given back", claim(21), true)
	fighters := must[[]appguildwar.Fighter](t)(d.repo.Fighters(ctx, war))
	expect(t, "rows", fmt.Sprint(len(fighters), fighters[0]), fmt.Sprintf("5 {%d %d 0 95 in 2 false}", fix96Base+11, fix96Base+1))
}

func TestFix96_RealDBRefundAndTitles(t *testing.T) {
	d, ctx := newFix96DB(t), context.Background()
	for _, id := range []int64{11, 21} {
		must[string](t)(d.repo.Register(ctx, "1999-02-05", fix96Base+id, 2, 20_000_000, 3_000_000))
	}
	expect(t, "missed draw", must[int](t)(d.repo.Draw(ctx, "1999-02-05", 0, []int{0})), 0)
	expect(t, "refund", d.funds(1)+d.funds(2), 60_000_000)
	for i, w := range []struct {
		war    string
		winner int64
		secs   int64
	}{{"1999-01-08", 1, 900}, {"1999-01-15", 2, 600}, {"1999-02-12", 3, 1}, {"1998-12-25", 3, 1}} {
		d.exec(fmt.Sprintf(`insert into player.guild_war_matches (war, slot, channel_id, guild_a, guild_b, name_a, name_b, state, winner, seconds)
			values ('%s', %d, 0, 1, 2, '', '', 'won', %d, %d)`, w.war, i, fix96Base+w.winner, w.secs))
	}
	champion := func(month string) string {
		id, wins, err := d.repo.Champion(ctx, month)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(id%100, " ", wins)
	}
	expect(t, "faster of equals", champion("1999-01-01"), "2 1")
	expect(t, "other month", champion("1999-02-01"), "3 1")
	expect(t, "empty month", champion("1999-03-01"), "0 0")
	start := time.Date(1999, 1, 29, 13, 0, 0, 0, time.UTC)
	title := func(id, guild int64, before time.Time) string {
		return must[string](t)(d.repo.ClaimTitle(ctx, "1999-01-01", fix96Base+id, fix96Base+guild, before))
	}
	expect(t, "titles", strings.Join([]string{title(21, 2, start), title(21, 2, start), title(22, 2, start), title(22, 2, start.Add(time.Hour)), title(11, 2, start)}, " "),
		"leader claimed stranger member stranger")
	if err := d.repo.UnclaimTitle(ctx, "1999-01-01", fix96Base+21); err != nil {
		t.Fatal(err)
	}
	expect(t, "title given back", title(21, 2, start), "leader")
}
