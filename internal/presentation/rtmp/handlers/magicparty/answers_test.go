// What a player is told and what not: no balance without a payment, no result before the end, nothing without a character, and the faces of the
// cube and the last field exactly as they are stored.
package magicparty

import (
	"encoding/json"
	"sync"
	"testing"

	domain "mcgame-server/internal/domain/magicparty"
)

func TestOnlyWhatHappenedIsTold(t *testing.T) {
	b := newBench(t)
	b.data("addStoneToSteelyard", 1.0)
	want(t, "free action", len(b.spies[1].msgs), 0)
	b.data("addWeightMasterTimes")
	want(t, "bought", len(b.spies[1].msgs), 1)
	b.data("removeStoneFromSteelyard", 1.0, 1.0)
	want(t, "stone away", len(b.spies[1].msgs), 1)
	b.data("endWeightMasterGame")
	want(t, "end without a stone", b.spies[1].count("onAddMoney"), 0)
	b.said("bạn được 0 điểm")
	b.data("addWeightMasterTimes")
	want(t, "refused after the end", b.spies[1].count("Hôm nay bạn đã chơi xong trò này"), 1)
	want(t, "one balance in all", b.spies[1].count("onUPP"), 1)
	want(t, "not a failure", b.spies[1].count(noteFailed), 0)
	b.data("endWeightMasterGame")
	want(t, "one result in all", b.spies[1].count("Trò chơi kết thúc"), 1)
}

func TestNoCharacter(t *testing.T) {
	b := newBench(t)
	b.conns[1].SetSceneInfo(9, 0)
	for _, method := range []string{"getFarmMasterData", "getWeightMasterData", "getMagicCubeData", "endFarmMaster"} {
		want(t, method, b.ask(1, method) == nil, true)
	}
	for _, method := range []string{"updateAnniversaryRank", "updateAnniPerRank", "getAnniversaryAward"} {
		b.ask(1, method, 1.0)
	}
	want(t, "silent", len(b.spies[1].msgs)+len(b.store.rows), 0)
}

func TestFacesAndLastField(t *testing.T) {
	b := newBench(t)
	stored := func(game string, into interface{}) {
		t.Helper()
		if err := json.Unmarshal(b.store.find(today, 1, game).State, into); err != nil {
			t.Fatal(err)
		}
	}
	d, cube := b.data("getMagicCubeData"), &domain.CubeGame{}
	stored(domain.Cube, cube)
	for key, face := range map[string]domain.Face{"middle": cube.Middle, "left": cube.West, "right": cube.East, "top": cube.North, "bottom": cube.South} {
		want(t, key, text(d[key]), text(face))
	}
	b.data("getFarmMasterData")
	b.ask(1, "endFarmMaster")
	d, farm := b.data("getFarmMasterData"), &domain.FarmGame{}
	stored(domain.Farm, farm)
	want(t, "no red frame after the end", text(d["map"]), text(farm.Field))
}

func TestOneDealForTwoClicks(t *testing.T) {
	b := newBench(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	next, seen := 0, map[string]bool{}
	b.dice = func(n int) int { mu.Lock(); defer mu.Unlock(); next++; return next % n }
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, _ := b.ask(1, "getWeightMasterData").(map[string]interface{})
			mu.Lock()
			defer mu.Unlock()
			seen[text(d["targetWeight"])] = true
		}()
	}
	wg.Wait()
	want(t, "targets", len(seen), 1)
}
