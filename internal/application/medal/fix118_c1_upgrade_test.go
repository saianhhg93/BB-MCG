// FIX_118 Track C1 (R1) tests for single-medal upgrade semantics (K5, C1.10).
package medal

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/zap"
)

func TestFix118C1_Red_UpMedalSingleFromStack10(t *testing.T) {
	mgr := loadRealMedalManager(t)
	svc := NewService(newFakeRepo(), mgr, zap.NewNop())
	svc.SetCharacterReader(stubCharReader{level: 150})
	ctx := context.Background()

	upExp := int(mgr.GetMedal(155).UpExp)

	seedNewSlot := defaultState()
	seedNewSlot.Exp = 500
	seedNewSlot.Bag[1] = BagEntry{I: 1, T: 155, N: 10}
	_ = svc.saveState(ctx, 1, seedNewSlot)

	res, err := svc.UpMedal(ctx, 1, 1)
	if err != nil {
		t.Fatalf("UpMedal stack 10 -> new slot: %v", err)
	}
	if res.MedalExp != 500-upExp {
		t.Fatalf("medalExp = %d, want %d", res.MedalExp, 500-upExp)
	}
	if res.HasDel {
		t.Fatalf("stack 10 upgrade must not set HasDel, got Del=%d", res.Del)
	}
	if len(res.BA) != 2 || res.BA[1] != (BagEntry{I: 1, T: 155, N: 9}) || res.BA[2] != (BagEntry{I: 2, T: 156, N: 1}) {
		t.Fatalf("BA = %+v, want slot1={1,155,9} and slot2={2,156,1}", res.BA)
	}
	st1, _ := svc.loadState(ctx, 1)
	if st1.Bag[1].N != 9 || st1.Bag[1].T != 155 || st1.Bag[2].N != 1 || st1.Bag[2].T != 156 {
		t.Fatalf("persisted state = %+v", st1.Bag)
	}

	seedMergeStack := defaultState()
	seedMergeStack.Exp = 500
	seedMergeStack.Bag[1] = BagEntry{I: 1, T: 155, N: 10}
	seedMergeStack.Bag[5] = BagEntry{I: 5, T: 156, N: 3}
	_ = svc.saveState(ctx, 2, seedMergeStack)

	resMerge, err := svc.UpMedal(ctx, 2, 1)
	if err != nil {
		t.Fatalf("UpMedal stack 10 -> existing stack: %v", err)
	}
	if resMerge.MedalExp != 500-upExp || resMerge.HasDel {
		t.Fatalf("stack 10 merge res = %+v, want exp=%d HasDel=false", resMerge, 500-upExp)
	}
	if len(resMerge.BA) != 2 || resMerge.BA[1] != (BagEntry{I: 1, T: 155, N: 9}) || resMerge.BA[5] != (BagEntry{I: 5, T: 156, N: 4}) {
		t.Fatalf("stack 10 merge BA = %+v, want slot1={1,155,9} and slot5={5,156,4}", resMerge.BA)
	}

	seedSingleMerge := defaultState()
	seedSingleMerge.Exp = 500
	seedSingleMerge.Bag[2] = BagEntry{I: 2, T: 155, N: 1}
	seedSingleMerge.Bag[4] = BagEntry{I: 4, T: 156, N: 2}
	_ = svc.saveState(ctx, 3, seedSingleMerge)

	resSingleMerge, err := svc.UpMedal(ctx, 3, 2)
	if err != nil {
		t.Fatalf("UpMedal N=1 -> merge: %v", err)
	}
	if resSingleMerge.MedalExp != 500-upExp || !resSingleMerge.HasDel || resSingleMerge.Del != 2 {
		t.Fatalf("N=1 merge res = %+v, want exp=%d HasDel=true Del=2", resSingleMerge, 500-upExp)
	}
	if len(resSingleMerge.BA) != 1 || resSingleMerge.BA[4] != (BagEntry{I: 4, T: 156, N: 3}) {
		t.Fatalf("N=1 merge BA = %+v, want only slot4={4,156,3}", resSingleMerge.BA)
	}
	st3, _ := svc.loadState(ctx, 3)
	if _, exists := st3.Bag[2]; exists || st3.Bag[4].N != 3 {
		t.Fatalf("persisted N=1 merge bag = %+v", st3.Bag)
	}

	seedSinglePlace := defaultState()
	seedSinglePlace.Exp = 500
	seedSinglePlace.Bag[2] = BagEntry{I: 2, T: 155, N: 1}
	_ = svc.saveState(ctx, 4, seedSinglePlace)

	resSinglePlace, err := svc.UpMedal(ctx, 4, 2)
	if err != nil {
		t.Fatalf("UpMedal N=1 -> in-place: %v", err)
	}
	if resSinglePlace.MedalExp != 500-upExp || resSinglePlace.HasDel {
		t.Fatalf("N=1 in-place res = %+v", resSinglePlace)
	}
	if len(resSinglePlace.BA) != 1 || resSinglePlace.BA[2] != (BagEntry{I: 2, T: 156, N: 1}) {
		t.Fatalf("N=1 in-place BA = %+v, want slot2={2,156,1}", resSinglePlace.BA)
	}

	seedFull := defaultState()
	seedFull.Exp = 500
	for s := 1; s <= bagMaxID; s++ {
		seedFull.Bag[s] = BagEntry{I: s, T: 12, N: 1}
	}
	seedFull.Bag[1] = BagEntry{I: 1, T: 155, N: 2}
	_ = svc.saveState(ctx, 5, seedFull)

	if _, err := svc.UpMedal(ctx, 5, 1); !errors.Is(err, ErrBagFull) {
		t.Fatalf("UpMedal stack 2 with full bag: want ErrBagFull, got %v", err)
	}
	st5, _ := svc.loadState(ctx, 5)
	if st5.Exp != 500 || st5.Bag[1] != (BagEntry{I: 1, T: 155, N: 2}) {
		t.Fatalf("full bag refusal modified state: exp=%d bag[1]=%+v", st5.Exp, st5.Bag[1])
	}

	seedFullWithStack := defaultState()
	seedFullWithStack.Exp = 500
	for s := 1; s <= bagMaxID; s++ {
		seedFullWithStack.Bag[s] = BagEntry{I: s, T: 12, N: 1}
	}
	seedFullWithStack.Bag[1] = BagEntry{I: 1, T: 155, N: 2}
	seedFullWithStack.Bag[500] = BagEntry{I: 500, T: 156, N: 1}
	_ = svc.saveState(ctx, 6, seedFullWithStack)

	resFullMerge, err := svc.UpMedal(ctx, 6, 1)
	if err != nil {
		t.Fatalf("UpMedal stack 2 with full bag + existing target stack: %v", err)
	}
	if resFullMerge.BA[1].N != 1 || resFullMerge.BA[500].N != 2 || resFullMerge.MedalExp != 500-upExp {
		t.Fatalf("full bag merge BA/exp = %+v exp=%d", resFullMerge.BA, resFullMerge.MedalExp)
	}
}
