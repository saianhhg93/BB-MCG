// FIX_115 Part A tests: Bí Điển 6306-6437 kind/level mapping, 3-star filtering, unlock, completion refusal, and rollback.
package mysterytreasure

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix115MystreGD struct {
	rows []*models.MystreTemplate
}

func (g *fix115MystreGD) MysGetRecipe(int) *models.MystreRecipeTemplate { return nil }
func (g *fix115MystreGD) MysListMystreByKindLevel(kind, level int) []*models.MystreTemplate {
	var out []*models.MystreTemplate
	for _, r := range g.rows {
		if int(r.Kind) == kind && int(r.Level) == level {
			out = append(out, r)
		}
	}
	return out
}

func TestFix115_BiDienMappingAll132IDs(t *testing.T) {
	seriesKinds := [11]int{1, 2, 4, 3, 5, 6, 7, 8, 9, 10, 11}
	count := 0
	for tid := 6306; tid <= 6437; tid++ {
		count++
		if !IsBiDien(tid) {
			t.Fatalf("tid %d should be recognized as Bi Dien", tid)
		}
		if gotPaid, wantPaid := IsPaidBiDien(tid), tid >= 6372; gotPaid != wantPaid {
			t.Fatalf("tid %d paid=%v want=%v", tid, gotPaid, wantPaid)
		}
		offset := (tid - 6306) % 66
		wantKind := seriesKinds[offset/6]
		wantLevel := offset%6 + 1
		gotKind, gotLevel, ok := BiDienKindLevel(tid)
		if !ok || gotKind != wantKind || gotLevel != wantLevel {
			t.Fatalf("tid %d: got (%d,%d,%v) want (%d,%d,true)", tid, gotKind, gotLevel, ok, wantKind, wantLevel)
		}
	}
	if count != 132 {
		t.Fatalf("expected 132 IDs, got %d", count)
	}
	if k, l, ok := BiDienKindLevel(6318); !ok || k != 4 || l != 1 {
		t.Fatalf("6318 must map to Pháp Sức (kind 4, lv 1), got (%d,%d,%v)", k, l, ok)
	}
	if k, l, ok := BiDienKindLevel(6324); !ok || k != 3 || l != 1 {
		t.Fatalf("6324 must map to Cổ Tịch (kind 3, lv 1), got (%d,%d,%v)", k, l, ok)
	}
}

func TestFix115_UnlockFiltersThreeStarAndHandlesCompletionAndRollback(t *testing.T) {
	ctx := context.Background()
	gd := &fix115MystreGD{
		rows: []*models.MystreTemplate{
			{ID: 101, Kind: 1, Level: 1, Star: 1, Name: "Sao 1"},
			{ID: 102, Kind: 1, Level: 1, Star: 2, Name: "Sao 2"},
			{ID: 103, Kind: 1, Level: 1, Star: 3, Name: "Thần Binh A"},
			{ID: 104, Kind: 1, Level: 1, Star: 3, Name: "Thần Binh B"},
			{ID: 105, Kind: 1, Level: 1, Star: 4, Name: "Sao 4"},
		},
	}
	svc := NewService(memrepo.NewFeatures(), zap.NewNop())
	svc.SetGameData(gd)
	svc.SetRandIntn(func(int) int { return 0 })

	res1, err := svc.UnlockRandomThreeStar(ctx, 1, 1, 1)
	if err != nil {
		t.Fatalf("first unlock err: %v", err)
	}
	if res1.MysID != 103 || res1.MysName != "Thần Binh A" || !res1.KindOpened {
		t.Fatalf("unexpected res1: %+v", res1)
	}
	st, _ := svc.Load(ctx, 1)
	if len(st.Bag) != 0 || st.SkiPt != 0 || st.MakeLimit.N != 0 {
		t.Fatalf("unlock must not touch bag/skipt/makelimit: %+v", st)
	}
	if st.MysBook["1"]["103"] != 103 || st.ActiveObj["1"] != 1 {
		t.Fatalf("unlock did not write MysBook/ActiveObj: %+v", st)
	}

	res2, err := svc.UnlockRandomThreeStar(ctx, 1, 1, 1)
	if err != nil {
		t.Fatalf("second unlock err: %v", err)
	}
	if res2.MysID != 104 || res2.KindOpened {
		t.Fatalf("last remaining must be 104 with KindOpened=false: %+v", res2)
	}

	if err := svc.CanUnlockThreeStar(ctx, 1, 1, 1); !errors.Is(err, ErrAllThreeStarUnlocked) {
		t.Fatalf("expected ErrAllThreeStarUnlocked, got %v", err)
	}
	if _, err := svc.UnlockRandomThreeStar(ctx, 1, 1, 1); !errors.Is(err, ErrAllThreeStarUnlocked) {
		t.Fatalf("expected ErrAllThreeStarUnlocked on unlock, got %v", err)
	}

	if err := svc.RollbackUnlockThreeStar(ctx, 1, res2.Kind, res2.MysID, res2.KindOpened); err != nil {
		t.Fatalf("rollback res2 err: %v", err)
	}
	st, _ = svc.Load(ctx, 1)
	if _, exists := st.MysBook["1"]["104"]; exists {
		t.Fatalf("expected 104 rolled back, got %+v", st.MysBook)
	}
	if _, exists := st.ActiveObj["1"]; !exists {
		t.Fatalf("ActiveObj[1] must remain after rolling back non-first unlock")
	}
	if err := svc.RollbackUnlockThreeStar(ctx, 1, res1.Kind, res1.MysID, res1.KindOpened); err != nil {
		t.Fatalf("rollback res1 err: %v", err)
	}
	st, _ = svc.Load(ctx, 1)
	if _, exists := st.MysBook["1"]; exists {
		t.Fatalf("expected empty kind map removed, got %+v", st.MysBook)
	}
	if _, exists := st.ActiveObj["1"]; exists {
		t.Fatalf("expected ActiveObj[1] removed after rolling back first unlock")
	}
	_ = fmt.Sprintf("ok")
}
