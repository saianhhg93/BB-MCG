// In-memory rows of the war with the same rules as the Postgres functions, for the handler tests.
package guildwar

import (
	"context"
	"errors"
	"sync"
	"time"

	appguildwar "mcgame-server/internal/application/guildwar"
)

var errDown = errors.New("db down")

type fakeStore struct {
	mu       sync.Mutex
	regs     map[string][]appguildwar.Registration
	matches  map[string][]appguildwar.Match
	fighters map[string]map[int64]*appguildwar.Fighter
	guildOf  map[int64]int64
	settled  []int64
	secs     int64
	champion int64
	titles   map[int64]bool
	timed    map[int64]int
	until    time.Time
	before   time.Time
	drawMax  int
	regMax   [3]int64
	answer   string
	fail     error
}

func newStore() *fakeStore {
	return &fakeStore{regs: map[string][]appguildwar.Registration{}, matches: map[string][]appguildwar.Match{}, fighters: map[string]map[int64]*appguildwar.Fighter{},
		guildOf: map[int64]int64{}, titles: map[int64]bool{}, timed: map[int64]int{}, answer: "ok", drawMax: -1}
}

func (f *fakeStore) lock() func() { f.mu.Lock(); return f.mu.Unlock }

func (f *fakeStore) match(war string, slot int) *appguildwar.Match {
	for i := range f.matches[war] {
		if f.matches[war][i].Slot == slot {
			return &f.matches[war][i]
		}
	}
	return nil
}

func (f *fakeStore) Register(_ context.Context, war string, charID int64, minLevel int, minFunds, fee int64) (string, error) {
	defer f.lock()()
	f.regMax = [3]int64{int64(minLevel), minFunds, fee}
	if f.answer == "ok" && f.fail == nil {
		f.regs[war] = append(f.regs[war], appguildwar.Registration{GuildID: f.guildOf[charID], Name: "G", Level: 3, Status: "waiting"})
	}
	return f.answer, f.fail
}

func (f *fakeStore) Draw(_ context.Context, war string, limit int, channels []int) (int, error) {
	defer f.lock()()
	if f.fail != nil || len(f.regs[war]) == 0 || f.regs[war][0].Status != "waiting" {
		return 0, f.fail
	}
	f.drawMax = limit
	n := min(limit, len(f.regs[war]), 2*len(channels)) / 2
	for i := range f.regs[war] {
		f.regs[war][i].Status = "drawn"
	}
	for i := 0; i < n; i++ {
		a, b := f.regs[war][2*i], f.regs[war][2*i+1]
		f.matches[war] = append(f.matches[war], appguildwar.Match{Slot: i, ChannelID: channels[i], Guilds: [2]int64{a.GuildID, b.GuildID}, Names: [2]string{a.Name, b.Name}, State: "open"})
	}
	return n, nil
}

func (f *fakeStore) Registrations(_ context.Context, war string) ([]appguildwar.Registration, error) {
	defer f.lock()()
	return f.regs[war], f.fail
}

func (f *fakeStore) Matches(_ context.Context, war string) ([]appguildwar.Match, error) {
	defer f.lock()()
	return append([]appguildwar.Match(nil), f.matches[war]...), f.fail
}

func (f *fakeStore) Fighters(_ context.Context, war string) ([]appguildwar.Fighter, error) {
	defer f.lock()()
	var out []appguildwar.Fighter
	for _, row := range f.fighters[war] {
		out = append(out, *row)
	}
	return out, f.fail
}

func (f *fakeStore) Enter(_ context.Context, war string, id int64) (bool, error) {
	defer f.lock()()
	if row := f.fighters[war][id]; row != nil {
		if row.State == "out" {
			return false, f.fail
		}
		row.State = "in"
		return true, f.fail
	}
	for _, m := range f.matches[war] {
		if m.Side(f.guildOf[id]) >= 0 && m.State == "open" {
			if f.fighters[war] == nil {
				f.fighters[war] = map[int64]*appguildwar.Fighter{}
			}
			f.fighters[war][id] = &appguildwar.Fighter{CharacterID: id, GuildID: f.guildOf[id], Slot: m.Slot, Points: 100, State: "in"}
			return true, f.fail
		}
	}
	return false, f.fail
}

func (f *fakeStore) Spend(_ context.Context, war string, ids []int64, points int) ([]appguildwar.Fighter, error) {
	defer f.lock()()
	var out []appguildwar.Fighter
	for _, id := range ids {
		row := f.fighters[war][id]
		if row == nil || row.State != "in" || f.match(war, row.Slot).State != "open" {
			continue
		}
		if row.Points = max(0, row.Points-points); row.Points == 0 {
			row.State = "out"
		}
		out = append(out, *row)
	}
	return out, f.fail
}

func (f *fakeStore) Quit(_ context.Context, war string, id int64, state string) (bool, error) {
	defer f.lock()()
	row := f.fighters[war][id]
	if row == nil || row.State != "in" || f.match(war, row.Slot).State != "open" {
		return false, f.fail
	}
	row.State = state
	return true, f.fail
}

func (f *fakeStore) Settle(_ context.Context, war string, slot int, winner, secs, _ int64) (bool, error) {
	defer f.lock()()
	m := f.match(war, slot)
	if f.fail != nil || m.State != "open" {
		return false, f.fail
	}
	m.State, m.Winner = "won", winner
	if winner == 0 {
		m.State = "cancelled"
	}
	f.settled, f.secs = append(f.settled, winner), secs
	return true, nil
}

func (f *fakeStore) TakeChest(_ context.Context, war string, id int64, limit int) (bool, error) {
	defer f.lock()()
	row := f.fighters[war][id]
	if f.fail != nil || row == nil || row.State != "in" || row.Chests >= limit || f.match(war, row.Slot).Winner != row.GuildID {
		return false, f.fail
	}
	row.Chests++
	return true, nil
}

func (f *fakeStore) ReturnChest(_ context.Context, war string, id int64) error {
	defer f.lock()()
	f.fighters[war][id].Chests--
	return nil
}

func (f *fakeStore) Claim(_ context.Context, war string, id int64) (bool, error) {
	defer f.lock()()
	row := f.fighters[war][id]
	if row == nil || row.Claimed || row.State == "left" {
		return false, f.fail
	}
	if m := f.match(war, row.Slot); m.State == "open" || m.Winner == row.GuildID && row.State != "out" {
		return false, f.fail
	}
	row.Claimed = true
	return true, f.fail
}

func (f *fakeStore) Unclaim(_ context.Context, war string, id int64) error {
	defer f.lock()()
	f.fighters[war][id].Claimed = false
	return nil
}

func (f *fakeStore) Champion(context.Context, string) (int64, int, error) {
	defer f.lock()()
	return f.champion, 1, f.fail
}

func (f *fakeStore) ClaimTitle(_ context.Context, _ string, id, guildID int64, before time.Time) (string, error) {
	defer f.lock()()
	f.before = before
	switch {
	case f.guildOf[id] != guildID:
		return "stranger", f.fail
	case f.titles[id]:
		return "claimed", f.fail
	}
	f.titles[id] = true
	if id%10 == 1 {
		return "leader", f.fail
	}
	return "member", f.fail
}

func (f *fakeStore) UnclaimTitle(_ context.Context, _ string, id int64) error {
	defer f.lock()()
	delete(f.titles, id)
	return nil
}

func (f *fakeStore) GrantTimedTitle(_ context.Context, id int64, titleID int, until time.Time) error {
	defer f.lock()()
	f.timed[id], f.until = titleID, until
	return nil
}
