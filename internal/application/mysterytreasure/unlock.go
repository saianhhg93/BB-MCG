// Bí Điển (6306-6437) codex unlock logic: unlocks one missing 3-star Bí Bảo of the matching kind and level
// without adding it to mysBag, consuming craft turns, or adding craft skill points.
package mysterytreasure

import (
	"context"
	"errors"
	"math/rand"
	"sort"
	"strconv"

	"mcgame-server/internal/gamedata/models"
)

const (
	BiDienMinID     = 6306
	BiDienMaxID     = 6437
	BiDienPaidMinID = 6372
	biDienSeriesLen = 66
)

var biDienSeriesKinds = [11]int{1, 2, 4, 3, 5, 6, 7, 8, 9, 10, 11}

var ErrAllThreeStarUnlocked = errors.New("mysterytreasure: all 3-star treasures unlocked")

type UnlockResult struct {
	MysID      int
	MysName    string
	Kind       int
	Level      int
	KindOpened bool
	MysBook    map[string]interface{}
}

func IsBiDien(tid int) bool {
	return tid >= BiDienMinID && tid <= BiDienMaxID
}

func IsPaidBiDien(tid int) bool {
	return tid >= BiDienPaidMinID && tid <= BiDienMaxID
}

func BiDienKindLevel(tid int) (int, int, bool) {
	if !IsBiDien(tid) {
		return 0, 0, false
	}
	offset := (tid - BiDienMinID) % biDienSeriesLen
	series := offset / 6
	level := offset%6 + 1
	return biDienSeriesKinds[series], level, true
}

func (s *Service) SetRandIntn(fn func(int) int) {
	s.randIntn = fn
}

func (s *Service) pickIndex(n int) int {
	if n <= 1 {
		return 0
	}
	if s.randIntn != nil {
		idx := s.randIntn(n)
		if idx < 0 {
			return 0
		}
		if idx >= n {
			return n - 1
		}
		return idx
	}
	return rand.Intn(n)
}

func (s *Service) missingThreeStar(st *MysteryTreasureState, kind, level int) []*models.MystreTemplate {
	if s.gameData == nil {
		return nil
	}
	rows := s.gameData.MysListMystreByKindLevel(kind, level)
	kindKey := strconv.Itoa(kind)
	unlocked := st.MysBook[kindKey]
	missing := make([]*models.MystreTemplate, 0, len(rows))
	for _, r := range rows {
		if r == nil || int(r.Star) != 3 {
			continue
		}
		mysID := int(r.GetID())
		if unlocked != nil {
			if _, seen := unlocked[strconv.Itoa(mysID)]; seen {
				continue
			}
		}
		missing = append(missing, r)
	}
	sort.Slice(missing, func(i, j int) bool { return missing[i].GetID() < missing[j].GetID() })
	return missing
}

func (s *Service) CanUnlockThreeStar(ctx context.Context, charID int64, kind, level int) error {
	if s.gameData == nil {
		return ErrGameData
	}
	st, err := s.Load(ctx, charID)
	if err != nil {
		return err
	}
	if len(s.missingThreeStar(st, kind, level)) == 0 {
		return ErrAllThreeStarUnlocked
	}
	return nil
}

func (s *Service) UnlockRandomThreeStar(ctx context.Context, charID int64, kind, level int) (*UnlockResult, error) {
	if s.gameData == nil {
		return nil, ErrGameData
	}
	st, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}
	missing := s.missingThreeStar(st, kind, level)
	if len(missing) == 0 {
		return nil, ErrAllThreeStarUnlocked
	}
	chosen := missing[s.pickIndex(len(missing))]
	mysID := int(chosen.GetID())
	kindKey := strconv.Itoa(kind)
	mysKey := strconv.Itoa(mysID)
	if st.MysBook[kindKey] == nil {
		st.MysBook[kindKey] = map[string]int{}
	}
	st.MysBook[kindKey][mysKey] = mysID

	kindOpened := false
	if _, open := st.ActiveObj[kindKey]; !open {
		st.ActiveObj[kindKey] = kind
		kindOpened = true
	}

	if err := s.Save(ctx, charID, st); err != nil {
		return nil, err
	}

	return &UnlockResult{
		MysID:      mysID,
		MysName:    chosen.Name,
		Kind:       kind,
		Level:      level,
		KindOpened: kindOpened,
		MysBook:    MysBookToWire(st.MysBook),
	}, nil
}

func (s *Service) RollbackUnlockThreeStar(ctx context.Context, charID int64, kind, mysID int, kindOpened bool) error {
	st, err := s.Load(ctx, charID)
	if err != nil {
		return err
	}
	kindKey := strconv.Itoa(kind)
	mysKey := strconv.Itoa(mysID)
	if st.MysBook[kindKey] != nil {
		delete(st.MysBook[kindKey], mysKey)
		if len(st.MysBook[kindKey]) == 0 {
			delete(st.MysBook, kindKey)
		}
	}
	if kindOpened {
		delete(st.ActiveObj, kindKey)
	}
	return s.Save(ctx, charID, st)
}
