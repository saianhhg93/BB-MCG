// In-memory rows of the hunt, following the rules of the SQL functions that the real-database test checks.
package treasurehunt

import (
	"context"

	apphunt "mcgame-server/internal/application/treasurehunt"
)

type fakeStore struct {
	entries  map[string]map[int64]*apphunt.Entry
	brackets map[string]map[int]*apphunt.Standing
	fail     error
}

func (f *fakeStore) Enter(_ context.Context, hunt string, id int64, bracket int, fee int64, tie int) (apphunt.Place, error) {
	if f.entries[hunt] == nil {
		f.entries[hunt], f.brackets[hunt] = map[int64]*apphunt.Entry{}, map[int]*apphunt.Standing{}
	}
	if e := f.entries[hunt][id]; e != nil {
		e.In = true
		return apphunt.Place{Side: e.Side, Bracket: e.Bracket}, f.fail
	}
	heads := [2]int{}
	for _, e := range f.entries[hunt] {
		if e.Bracket == bracket && e.In {
			heads[e.Side]++
		}
	}
	side := tie
	if heads[0] != heads[1] {
		side = 0
		if heads[1] < heads[0] {
			side = 1
		}
	}
	if f.brackets[hunt][bracket] == nil {
		f.brackets[hunt][bracket] = &apphunt.Standing{Bracket: bracket, State: apphunt.BracketOpen, Winner: -1}
	}
	f.entries[hunt][id] = &apphunt.Entry{CharacterID: id, Bracket: bracket, Side: side, Fee: fee, In: true}
	return apphunt.Place{Side: side, Bracket: bracket, Created: true}, f.fail
}
func (f *fakeStore) Drop(_ context.Context, hunt string, id int64) error {
	delete(f.entries[hunt], id)
	return nil
}
func (f *fakeStore) Leave(_ context.Context, hunt string, id int64) error {
	f.entries[hunt][id].In = false
	return nil
}
func (f *fakeStore) Entries(_ context.Context, hunt string) (out []apphunt.Entry, _ error) {
	for _, e := range f.entries[hunt] {
		out = append(out, *e)
	}
	return out, nil
}
func (f *fakeStore) Standings(_ context.Context, hunt string) (out []apphunt.Standing, _ error) {
	for _, s := range f.brackets[hunt] {
		out = append(out, *s)
	}
	return out, nil
}
func (f *fakeStore) Score(_ context.Context, hunt string, bracket, side, points int) (apphunt.Standing, bool, error) {
	s := f.brackets[hunt][bracket]
	if s.State != apphunt.BracketOpen {
		return apphunt.Standing{}, false, nil
	}
	s.Score[side] += points
	return *s, true, nil
}
func (f *fakeStore) Settle(_ context.Context, hunt string, bracket, winner int) (bool, error) {
	f.brackets[hunt][bracket].State, f.brackets[hunt][bracket].Winner = apphunt.BracketWon, winner
	return true, nil
}
func (f *fakeStore) Cancel(_ context.Context, hunt string, bracket int) (bool, error) {
	f.brackets[hunt][bracket].State = apphunt.BracketCancelled
	return true, nil
}
func (f *fakeStore) TakeRefund(_ context.Context, hunt string, id int64, taken bool) (bool, error) {
	e := f.entries[hunt][id]
	changed := e.Refunded != taken
	e.Refunded = taken
	return changed, nil
}
func (f *fakeStore) Dig(_ context.Context, hunt string, id int64, limit int) (bool, error) {
	e := f.entries[hunt][id]
	if e == nil || !e.In || e.Digs >= limit || f.brackets[hunt][e.Bracket].Winner != e.Side {
		return false, nil
	}
	e.Digs++
	return true, nil
}
func (f *fakeStore) Undig(_ context.Context, hunt string, id int64) error {
	f.entries[hunt][id].Digs--
	return nil
}
