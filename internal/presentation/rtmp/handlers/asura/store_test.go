// In-memory rows of the matches and fighters for the test bench.
package asura

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	appasura "mcgame-server/internal/application/asura"
	domain "mcgame-server/internal/domain/asura"
)

type fakeStore struct {
	fighters map[string]map[int64]*appasura.Fighter
	records  map[string]map[int]*appasura.Record
	fail     error
	saves    int
}

func (f *fakeStore) Open(_ context.Context, c string, index int, sides map[int64]int) (bool, error) {
	if f.records[c] == nil {
		f.records[c], f.fighters[c] = map[int]*appasura.Record{}, map[int64]*appasura.Fighter{}
	}
	if f.fail != nil || f.records[c][index] != nil {
		return false, f.fail
	}
	f.records[c][index] = &appasura.Record{Arena: index}
	for id, side := range sides {
		f.fighters[c][id] = &appasura.Fighter{CharacterID: id, Name: fmt.Sprint("P", id), Arena: index, Side: side}
	}
	return true, nil
}

func (f *fakeStore) Matches(_ context.Context, c string) ([]appasura.Record, error) {
	var out []appasura.Record
	for i := 0; i < domain.MaxArenas; i++ {
		if r := f.records[c][i]; r != nil {
			out = append(out, *r)
		}
	}
	return out, f.fail
}

func (f *fakeStore) Fighters(_ context.Context, c string) ([]appasura.Fighter, error) {
	var out []appasura.Fighter
	for _, r := range f.fighters[c] {
		row := *r
		row.Rank = 1
		for _, o := range f.fighters[c] {
			if o.Arena == r.Arena && o.Score > r.Score {
				row.Rank++
			}
		}
		out = append(out, row)
	}
	slices.SortFunc(out, func(a, b appasura.Fighter) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.CharacterID, b.CharacterID))
	})
	return out, f.fail
}

func (f *fakeStore) Score(_ context.Context, c string, id int64, points, pvp int) (bool, error) {
	r := f.fighters[c][id]
	if f.fail != nil || r == nil || f.records[c][r.Arena].Winner != 0 {
		return false, f.fail
	}
	r.Score, r.PVP = r.Score+points, r.PVP+pvp
	return true, nil
}

func (f *fakeStore) Save(_ context.Context, c string, index int, state domain.Saved) error {
	f.saves++
	f.records[c][index].State = &state
	return f.fail
}

func (f *fakeStore) Finish(_ context.Context, c string, index, winner int, state domain.Saved) (int, error) {
	if f.fail != nil {
		return 0, f.fail
	}
	r := f.records[c][index]
	if r.Winner == 0 {
		r.Winner, r.State = winner, &state
	}
	return r.Winner, nil
}

func (f *fakeStore) Claim(_ context.Context, c string, id int64, byRank, taken bool) (bool, error) {
	r := f.fighters[c][id]
	flag := &r.ResultTaken
	if byRank {
		flag = &r.RankTaken
	}
	if f.fail != nil || *flag == taken {
		return false, f.fail
	}
	*flag = taken
	return true, nil
}
