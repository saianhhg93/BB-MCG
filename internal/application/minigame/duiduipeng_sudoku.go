// Duiduipeng (5 RPCs) and Sudoku (4 RPCs) puzzle mini-game logic.
package minigame

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

const (
	duiduiDefaultTimes   = 10
	duiduiBuyGold        = 20
	sudokuDefaultTimes   = 30
	sudokuBuyGold        = 10
	sudokuBuyMovesAmount = 5
)

type duiduiCard struct {
	N int
	F int
}

func (s *Service) newDuiduiDeck() []duiduiCard {
	vals := make([]int, 16)
	for i := 0; i < 8; i++ {
		vals[i*2] = i
		vals[i*2+1] = i
	}
	for i := len(vals) - 1; i > 0; i-- {
		j := s.randInt(i + 1)
		vals[i], vals[j] = vals[j], vals[i]
	}
	cards := make([]duiduiCard, 16)
	for i, v := range vals {
		cards[i] = duiduiCard{N: v, F: 0}
	}
	return cards
}

func encodeDuiduiCards(cards []duiduiCard) []interface{} {
	out := make([]interface{}, len(cards))
	for i, c := range cards {
		out[i] = map[string]interface{}{"n": c.N, "f": c.F}
	}
	return out
}

func decodeDuiduiCards(raw interface{}) []duiduiCard {
	arr, ok := raw.([]interface{})
	if !ok || len(arr) != 16 {
		return nil
	}
	out := make([]duiduiCard, 16)
	for i, item := range arr {
		m, ok := item.(map[string]interface{})
		if !ok {
			return nil
		}
		out[i] = duiduiCard{N: intFromMap(m, "n", i%8), F: intFromMap(m, "f", 0)}
	}
	return out
}

func (s *Service) ensureDuidui(st map[string]interface{}) (map[string]interface{}, []duiduiCard) {
	dp := mapFromState(st, "duiduipeng")
	cards := decodeDuiduiCards(dp["data"])
	if cards == nil {
		cards = s.newDuiduiDeck()
		dp["data"] = encodeDuiduiCards(cards)
		dp["times"] = duiduiDefaultTimes
		dp["score"] = 0
		dp["claimed"] = false
	}
	return dp, cards
}

func (s *Service) GetDuiduipengGameInfo(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	dp, cards := s.ensureDuidui(st)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag":  true,
		"times": intFromMap(dp, "times", duiduiDefaultTimes),
		"score": intFromMap(dp, "score", 0),
		"data":  encodeDuiduiCards(cards),
	}
}

func (s *Service) BuyTimesDuiduipengGame(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	char, ok := s.deductGold(ctx, charID, duiduiBuyGold)
	st := s.loadDayState(ctx, charID)
	dp, _ := s.ensureDuidui(st)
	times := intFromMap(dp, "times", duiduiDefaultTimes)
	if !ok {
		return char, map[string]interface{}{"flag": false, "times": times}
	}
	times++
	dp["times"] = times
	s.saveState(ctx, charID, st)
	return char, map[string]interface{}{"flag": true, "times": times}
}

func (s *Service) MinusDuiduipengGame(ctx context.Context, charID int64, id1 int) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	dp, _ := s.ensureDuidui(st)
	times := intFromMap(dp, "times", duiduiDefaultTimes)
	if times > 0 {
		times--
		dp["times"] = times
		dp["pendingId"] = id1
		s.saveState(ctx, charID, st)
	}
	return map[string]interface{}{
		"flag":  false,
		"times": times,
	}
}

func (s *Service) CheckMatchDuiduipengGame(ctx context.Context, charID int64, id1, id2 int) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	dp, cards := s.ensureDuidui(st)
	times := intFromMap(dp, "times", duiduiDefaultTimes)
	if id1 < 0 || id1 >= 16 || id2 < 0 || id2 >= 16 || id1 == id2 {
		return map[string]interface{}{
			"flag":       false,
			"times":      times,
			"data":       encodeDuiduiCards(cards),
			"notMatched": map[string]interface{}{"id1": id1, "id2": id2},
		}
	}
	matched := cards[id1].N%10 == cards[id2].N%10
	score := intFromMap(dp, "score", 0)
	var notMatched interface{}
	if matched {
		cards[id1].F = 1
		cards[id2].F = 1
		score += 20
		allCleared := true
		for _, c := range cards {
			if c.F == 0 {
				allCleared = false
				break
			}
		}
		if allCleared {
			score += 40
			cards = s.newDuiduiDeck()
		}
		dp["data"] = encodeDuiduiCards(cards)
		dp["score"] = score
	} else {
		notMatched = map[string]interface{}{"id1": id1, "id2": id2}
	}
	s.saveState(ctx, charID, st)
	s.upsertRank(ctx, "duiduipeng", charID, score)
	return map[string]interface{}{
		"flag":       true,
		"times":      times,
		"data":       encodeDuiduiCards(cards),
		"notMatched": notMatched,
	}
}

func (s *Service) GetDuiduipengGameAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	dp, _ := s.ensureDuidui(st)
	score := intFromMap(dp, "score", 0)
	claimedScore := intFromMap(dp, "claimedScore", 0)
	delta := score - claimedScore
	if delta <= 0 {
		return nil, map[string]interface{}{"score": score}
	}
	dp["claimedScore"] = score
	dp["claimed"] = true
	s.saveState(ctx, charID, st)
	money := int64(delta) * 300
	exp := int64(delta) * 150
	c := s.grantRewards(ctx, charID, money, exp, domainchar.CurrencySummerGame, delta/5)
	return c, map[string]interface{}{"score": score}
}

func (s *Service) newSolvableSudoku() []int {
	grid := []int{0, 1, 2, 3, 4, 5, 6, 7, 8}
	emptyIdx := 8
	last := -1
	for step := 0; step < 30; step++ {
		neighbors := adjacentSudokuNeighbors(emptyIdx)
		pick := neighbors[s.randInt(len(neighbors))]
		if pick == last && len(neighbors) > 1 {
			pick = neighbors[(s.randInt(len(neighbors)-1)+1)%len(neighbors)]
		}
		grid[emptyIdx], grid[pick] = grid[pick], grid[emptyIdx]
		last = emptyIdx
		emptyIdx = pick
	}
	if isSudokuSolved(grid) {
		grid[7], grid[8] = grid[8], grid[7]
	}
	return grid
}

func adjacentSudokuNeighbors(idx int) []int {
	r, c := idx/3, idx%3
	var out []int
	if r > 0 {
		out = append(out, (r-1)*3+c)
	}
	if r < 2 {
		out = append(out, (r+1)*3+c)
	}
	if c > 0 {
		out = append(out, r*3+(c-1))
	}
	if c < 2 {
		out = append(out, r*3+(c+1))
	}
	return out
}

func isSudokuSolved(grid []int) bool {
	if len(grid) != 9 {
		return false
	}
	for i := 0; i < 9; i++ {
		if grid[i] != i {
			return false
		}
	}
	return true
}

func (s *Service) ensureSudoku(st map[string]interface{}) (map[string]interface{}, []int) {
	sd := mapFromState(st, "sudoku")
	grid := intSliceFromMap(sd, "data")
	if len(grid) != 9 {
		grid = s.newSolvableSudoku()
		sd["data"] = grid
		sd["times"] = sudokuDefaultTimes
		sd["score"] = 0
		sd["claimed"] = false
	}
	return sd, grid
}

func (s *Service) GetSudokuGameInfo(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	sd, grid := s.ensureSudoku(st)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag":  true,
		"times": intFromMap(sd, "times", sudokuDefaultTimes),
		"score": intFromMap(sd, "score", 0),
		"data":  grid,
	}
}

func (s *Service) BuyTimesSudokuGame(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	char, ok := s.deductGold(ctx, charID, sudokuBuyGold)
	st := s.loadDayState(ctx, charID)
	sd, _ := s.ensureSudoku(st)
	times := intFromMap(sd, "times", sudokuDefaultTimes)
	if !ok {
		return char, map[string]interface{}{"flag": false, "times": times}
	}
	times += sudokuBuyMovesAmount
	sd["times"] = times
	s.saveState(ctx, charID, st)
	return char, map[string]interface{}{"flag": true, "times": times}
}

func (s *Service) MoveTileSudokuGame(ctx context.Context, charID int64, slotIdx int) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	sd, grid := s.ensureSudoku(st)
	times := intFromMap(sd, "times", sudokuDefaultTimes)
	if times <= 0 || slotIdx < 0 || slotIdx >= 9 {
		return map[string]interface{}{"flag": false, "times": times, "data": grid, "clickTileNum": 0}
	}
	emptyIdx := -1
	for i, v := range grid {
		if v == 8 {
			emptyIdx = i
			break
		}
	}
	if emptyIdx < 0 {
		return map[string]interface{}{"flag": false, "times": times, "data": grid, "clickTileNum": 0}
	}
	dr := (slotIdx / 3) - (emptyIdx / 3)
	dc := (slotIdx % 3) - (emptyIdx % 3)
	if dr < 0 {
		dr = -dr
	}
	if dc < 0 {
		dc = -dc
	}
	if dr+dc != 1 {
		return map[string]interface{}{"flag": false, "times": times, "data": grid, "clickTileNum": grid[slotIdx]}
	}
	clickedTile := grid[slotIdx]
	grid[emptyIdx], grid[slotIdx] = grid[slotIdx], grid[emptyIdx]
	times--
	score := intFromMap(sd, "score", 0) + 10
	if isSudokuSolved(grid) {
		score += 100
		grid = s.newSolvableSudoku()
	}
	sd["data"] = grid
	sd["times"] = times
	sd["score"] = score
	s.saveState(ctx, charID, st)
	s.upsertRank(ctx, "sudoku", charID, score)
	return map[string]interface{}{
		"flag":         true,
		"times":        times,
		"data":         grid,
		"clickTileNum": clickedTile,
	}
}

func (s *Service) GetSudokuGameAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	sd, _ := s.ensureSudoku(st)
	score := intFromMap(sd, "score", 0)
	claimedScore := intFromMap(sd, "claimedScore", 0)
	delta := score - claimedScore
	if delta <= 0 {
		return nil, map[string]interface{}{"score": score}
	}
	sd["claimedScore"] = score
	sd["claimed"] = true
	s.saveState(ctx, charID, st)
	c := s.grantRewards(ctx, charID, int64(delta)*250, int64(delta)*120, domainchar.CurrencySummerGame, delta/10)
	return c, map[string]interface{}{"score": score}
}
