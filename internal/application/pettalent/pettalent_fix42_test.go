// FIX_42 regressions: stone socket upgrades and gates, stone level cap, reroll dupe, fuse rules and direction talisman.
package pettalent

import (
	"context"
	"errors"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
)

func fix42State(svc *Service, tal map[string]interface{}, bag map[string]interface{}) *fakeFeatureRepo {
	repo := svc.featureRepo.(*fakeFeatureRepo)
	repo.charStates[1] = []*domainfeature.CharacterFeatureState{{
		CharacterID: 1, FeatureKey: featureKey,
		State: map[string]interface{}{"tal": tal, "b": bag},
	}}
	return repo
}

func fix42Stack(tid, n int) map[string]interface{} {
	return map[string]interface{}{"t": tid, "n": n}
}

func fix42GameData() *fakeGameData {
	recs := []*models.PetTalentTemplate{
		slotRec(6, 10001, 5, 0), slotRec(12, 10002, 5, 0), slotRec(18, 10003, 5, 0), slotRec(24, 10004, 5, 0),
		slotRec(30, 10005, 5, 0), slotRec(56, 10010, 1, 729), slotRec(62, 10011, 1, 756),
	}
	recs = append(recs, gradePool(44, map[int]int{265: 1, 270: 2, 275: 6})...)
	page2 := stoneFamily(400, 1, 88)
	for _, r := range page2 {
		r.Sid = 20011
	}
	return newFakeGameData(append(recs, page2...)...)
}

func TestFIX42_StoneSocketUpgradeGates(t *testing.T) {
	svc, repo, _ := newSvc(&domainchar.Character{ID: 1, PvePoint: 5000}, fix42GameData())
	four := map[string]interface{}{"10001": 6, "10002": 12, "10003": 18, "10004": 24}

	fix42State(svc, map[string]interface{}{"10001": 6, "10002": 12, "10003": 18, "10005": 30}, nil)
	if _, err := svc.UpTalentSlotLv(context.Background(), 1, 10010, false); !errors.Is(err, ErrSlotLocked) {
		t.Fatalf("socket 10 only counts slots 1-4, got %v", err)
	}

	fix42State(svc, four, nil)
	delta, err := svc.UpTalentSlotLv(context.Background(), 1, 10010, false)
	if err != nil || delta["10010"] != 56 {
		t.Fatalf("socket 10 upgrade: delta=%v err=%v", delta, err)
	}
	if repo.chars[1].PvePoint != 5000-729 {
		t.Fatalf("pvePoint = %d", repo.chars[1].PvePoint)
	}
	if _, err := svc.UpTalentSlotLv(context.Background(), 1, 10011, false); !errors.Is(err, ErrSlotLocked) {
		t.Fatalf("socket 11 needs 35 levels, got %v", err)
	}
}

func TestFIX42_FillRespectsSocketLevelAndPage(t *testing.T) {
	tal := map[string]interface{}{"10001": 6, "10002": 12, "10003": 18, "10004": 24}
	bag := map[string]interface{}{"1": fix42Stack(266, 1), "2": fix42Stack(400, 1), "3": fix42Stack(265, 1)}
	svc, _, _ := newSvc(&domainchar.Character{ID: 1}, fix42GameData())
	fix42State(svc, tal, bag)
	if _, err := svc.FillTalentStone(context.Background(), 1, 3, 10010, 265); !errors.Is(err, ErrSlotLocked) {
		t.Fatalf("socket at level 0 must refuse stones, got %v", err)
	}
	tal["10010"] = 56
	fix42State(svc, tal, bag)
	if _, err := svc.FillTalentStone(context.Background(), 1, 1, 10010, 266); !errors.Is(err, ErrStoneLevelTooHigh) {
		t.Fatalf("lv2 stone in lv1 socket, got %v", err)
	}
	if _, err := svc.FillTalentStone(context.Background(), 1, 2, 10010, 400); !errors.Is(err, ErrStonePageTooHigh) {
		t.Fatalf("page 2 stone in page 1 socket, got %v", err)
	}
	if _, err := svc.FillTalentStone(context.Background(), 1, 3, 10010, 265); err != nil {
		t.Fatalf("matching stone: %v", err)
	}
	payload, err := svc.TakeOffTalentStone(context.Background(), 1, 10010, 0, 265)
	if err != nil {
		t.Fatalf("take off: %v", err)
	}
	cell, ok := payload["pan"].(map[string]interface{})["d"].(map[string]interface{})["10010"].(map[string]interface{})
	if !ok || cell["t"] != 265 {
		t.Fatalf("H5 needs pan.d[sid].t, got %v", payload)
	}
}

func TestFIX42_ResetFromSingleStoneIsRejected(t *testing.T) {
	svc, _, _ := newSvc(&domainchar.Character{ID: 1}, fix42GameData())
	repo := fix42State(svc, nil, map[string]interface{}{"1": fix42Stack(265, 1), "2": fix42Stack(400, 1)})
	if _, err := svc.ResetTalentSlot(context.Background(), 1, "265|265", "1|1"); !errors.Is(err, ErrBagEntryMissing) {
		t.Fatalf("one stone counted twice, got %v", err)
	}
	if _, err := svc.ResetTalentSlot(context.Background(), 1, "265|400", "1|2"); !errors.Is(err, ErrStoneMismatch) {
		t.Fatalf("stones of different pages, got %v", err)
	}
	if st := stateFromMap(repo.charStates[1][0].State); st.Bag[1].N != 1 || st.Bag[2].N != 1 {
		t.Fatalf("rejected reroll changed the bag: %+v", st.Bag)
	}
}

func TestFIX42_FuseMixedLinesAndDirectionTalisman(t *testing.T) {
	bag := map[string]interface{}{"1": fix42Stack(270, 2), "2": fix42Stack(265, 2), "3": fix42Stack(275, 1)}
	for seed := int64(0); seed < 20; seed++ {
		svc, _, items := newSvc(&domainchar.Character{ID: 1}, fix42GameData())
		svc.SetRandSeed(seed)
		repo := fix42State(svc, nil, bag)
		if _, _, err := svc.UpTalentStone(context.Background(), 1, "1|1|2|2|3", "270|270|265|265|275", true); !errors.Is(err, ErrItemMissing) {
			t.Fatalf("missing talisman, got %v", err)
		}
		if st := stateFromMap(repo.charStates[1][0].State); st.Bag[1].N != 2 {
			t.Fatalf("stones consumed without talisman: %+v", st.Bag)
		}
		items.carried[directionItemID] = 3
		_, used, err := svc.UpTalentStone(context.Background(), 1, "1|1|2|2|3", "270|270|265|265|275", true)
		if err != nil || len(used) != 1 || items.consumed[directionItemID] != 1 {
			t.Fatalf("fuse with talisman: used=%v consumed=%v err=%v", used, items.consumed, err)
		}
		st := stateFromMap(repo.charStates[1][0].State)
		if len(st.Bag) != 1 {
			t.Fatalf("bag after fuse: %+v", st.Bag)
		}
		for _, e := range st.Bag {
			if e.T != 271 || e.N != 1 {
				t.Fatalf("talisman must keep the first stone's line (271), got %+v", e)
			}
		}
	}
}

func TestFIX42_FuseRejectsForgedStoneIDs(t *testing.T) {
	svc, _, _ := newSvc(&domainchar.Character{ID: 1}, fix42GameData())
	fix42State(svc, nil, map[string]interface{}{"1": fix42Stack(265, 5)})
	if _, _, err := svc.UpTalentStone(context.Background(), 1, "1|1|1|1|1", "268|268|268|268|268", false); !errors.Is(err, ErrBagEntryMissing) {
		t.Fatalf("client-supplied ids must match the bag, got %v", err)
	}
}

func TestFIX42_ConcurrentBreakPaysOnce(t *testing.T) {
	svc, repo, _ := newSvc(&domainchar.Character{ID: 1}, fix42GameData())
	fix42State(svc, nil, map[string]interface{}{"1": fix42Stack(265, 1)})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = svc.BreakTalentStone(context.Background(), 1, 1, 265, 1)
		}()
	}
	wg.Wait()
	if repo.chars[1].PvePoint != 44 {
		t.Fatalf("pvePoint = %d, want 44", repo.chars[1].PvePoint)
	}
}

func TestFIX42_PlayerMessage(t *testing.T) {
	if got := PlayerMessage(ErrInsufficientPve, "x"); got != "Không đủ điểm anh linh!" {
		t.Fatalf("message = %q", got)
	}
	if got := PlayerMessage(errors.New("db down"), "x"); got != "x" {
		t.Fatalf("internal errors must not leak, got %q", got)
	}
}

func TestFIX42_GrantStoneByPropAndRandom(t *testing.T) {
	svc, _, _ := newSvc(&domainchar.Character{ID: 1}, fix42GameData())
	repo := fix42State(svc, nil, nil)
	if _, delta, err := svc.GrantStone(context.Background(), 1, 1, 2, 6); err != nil || delta["a"].(map[string]interface{})["1"].(map[string]interface{})["tid"] != 276 {
		t.Fatalf("grant page 1 lv2 prop 6: %v err=%v", delta, err)
	}
	if _, _, err := svc.GrantStone(context.Background(), 1, 2, 1, 0); err != nil {
		t.Fatalf("random page 2 stone: %v", err)
	}
	if _, _, err := svc.GrantStone(context.Background(), 1, 2, 1, 6); !errors.Is(err, ErrTalentNotFound) {
		t.Fatalf("missing prop must not grant another stone: %v", err)
	}
	if st := stateFromMap(repo.charStates[1][0].State); len(st.Bag) != 2 || st.Bag[2].T != 400 {
		t.Fatalf("bag = %+v", st.Bag)
	}
}
