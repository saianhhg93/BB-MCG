// Static catalog and cost/quota formulas for FIX_90 multi-dungeon auto completion.
package autodungeon

import (
	"math"

	"mcgame-server/internal/application/dungeonrun"
)

const (
	BattleDurationMs = int64(180000)
	TimeToleranceMs  = int64(3000)
	BookTemplateID   = 3630
	DailyStartLimit  = 5
)

type EntrySpec struct {
	TID         int
	DungeonKey  string
	Difficulty  int
	BattleCount int
	SilverCost  int64
	GoldCost    int
}

var catalog = map[int]EntrySpec{
	1:  {TID: 1, DungeonKey: dungeonrun.MeHuyenKey, Difficulty: 0, BattleCount: 6, SilverCost: 100000, GoldCost: 9},
	2:  {TID: 2, DungeonKey: dungeonrun.DesertTreasureKey, Difficulty: 0, BattleCount: 6, SilverCost: 100000, GoldCost: 9},
	3:  {TID: 3, DungeonKey: dungeonrun.LucTienKey, Difficulty: 0, BattleCount: 6, SilverCost: 100000, GoldCost: 9},
	4:  {TID: 4, DungeonKey: dungeonrun.LietDiemKey, Difficulty: 0, BattleCount: 7, SilverCost: 100000, GoldCost: 10},
	7:  {TID: 7, DungeonKey: dungeonrun.LangHuyetKey, Difficulty: 0, BattleCount: 7, SilverCost: 100000, GoldCost: 10},
	10: {TID: 10, DungeonKey: dungeonrun.HutMauKey, Difficulty: 1, BattleCount: 7, SilverCost: 100000, GoldCost: 10},
	11: {TID: 11, DungeonKey: dungeonrun.HutMauKey, Difficulty: 2, BattleCount: 7, SilverCost: 150000, GoldCost: 10},
	12: {TID: 12, DungeonKey: dungeonrun.HutMauKey, Difficulty: 3, BattleCount: 8, SilverCost: 200000, GoldCost: 12},
	16: {TID: 16, DungeonKey: dungeonrun.DiTichKey, Difficulty: 0, BattleCount: 8, SilverCost: 200000, GoldCost: 12},
}

func Lookup(tid int) (EntrySpec, string, bool) {
	switch tid {
	case 13, 14, 15:
		return EntrySpec{}, "Phụ bản này chưa mở.", false
	case 5, 6, 8, 9:
		return EntrySpec{}, "Phụ bản này hiện chỉ có độ Dễ.", false
	}
	entry, ok := catalog[tid]
	if !ok {
		return EntrySpec{}, "Phụ bản không hợp lệ.", false
	}
	return entry, "", true
}

func (e EntrySpec) TotalDurationMs() int64 {
	return int64(e.BattleCount) * BattleDurationMs
}

func (e EntrySpec) DungeonSpec() (dungeonrun.DungeonSpec, bool) {
	return dungeonrun.SpecByKey(e.DungeonKey)
}

func FreeQuotaForLevel(level int) int {
	if level < 100 {
		return 0
	}
	if level < 120 {
		return 1
	}
	return 2
}

func CalcRemainingGold(baseGold int, totalMs, elapsedMs int64) int {
	if baseGold < 1 {
		baseGold = 1
	}
	if totalMs <= 0 {
		return 1
	}
	if elapsedMs < 0 {
		elapsedMs = 0
	}
	remainingMs := totalMs - elapsedMs
	if remainingMs <= 0 {
		return 1
	}
	gold := int(math.Ceil(float64(baseGold) * float64(remainingMs) / float64(totalMs)))
	if gold < 1 {
		return 1
	}
	return gold
}
