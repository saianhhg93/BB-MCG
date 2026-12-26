// FIX_77 Part A4: data-driven milestone reward table for loop quests (types 2, 4, 5, 6, 7, 9, 16).
// Random drops are rolled once prior to ledger.Room so capacity checks match granted items.
package quest

import (
	"mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
)

type loopMilestoneEntry struct {
	ItemID      int
	Count       int
	RatePct     int
	EveryRound  bool
	Rounds      []int
	PoolStart   int
	PoolEnd     int
	IsMedal     bool
	MinLevel    int
	ItemType    domainitem.ItemType
	DefaultName string
}

var loopMilestoneTable = map[int][]loopMilestoneEntry{
	2: {
		{ItemID: 4837, Count: 1, RatePct: 100, Rounds: []int{5, 10, 15}, ItemType: domainitem.ItemTypeMaterial, DefaultName: "Bảo Rương Thần Bí"},
	},
	4: {
		{ItemID: 4837, Count: 1, RatePct: 100, Rounds: []int{5, 10}, ItemType: domainitem.ItemTypeMaterial, DefaultName: "Bảo Rương Thần Bí"},
		{ItemID: 41, Count: 1, RatePct: 10, EveryRound: true, ItemType: domainitem.ItemTypeConsumable, DefaultName: "Bản Đồ Kho Báu"},
		{ItemID: 42, Count: 1, RatePct: 2, EveryRound: true, ItemType: domainitem.ItemTypeConsumable, DefaultName: "Bản Đồ Kho Báu Cao Cấp"},
		{IsMedal: true, Count: 1, RatePct: 100, Rounds: []int{10}, MinLevel: 80, DefaultName: "Ấn Chương Bất Khuất"},
	},
	5: {
		{ItemID: 4837, Count: 1, RatePct: 100, Rounds: []int{10, 20}, ItemType: domainitem.ItemTypeMaterial, DefaultName: "Bảo Rương Thần Bí"},
	},
	6: {
		{ItemID: 4837, Count: 1, RatePct: 100, Rounds: []int{10, 20}, ItemType: domainitem.ItemTypeMaterial, DefaultName: "Bảo Rương Thần Bí"},
	},
	7: {
		{ItemID: 2336, Count: 1, RatePct: 50, Rounds: []int{10}, ItemType: domainitem.ItemTypeConsumable, DefaultName: "Kết Tinh Thần Tu"},
	},
	9: {
		{ItemID: 6997, Count: 1, RatePct: 100, Rounds: []int{50}, ItemType: domainitem.ItemTypeConsumable, DefaultName: "Hộp Nguyên Liệu Cấp 5"},
		{ItemID: 1662, Count: 1, RatePct: 100, Rounds: []int{100}, ItemType: domainitem.ItemTypeMaterial, DefaultName: "Linh Hồn Thạch Đặc Cấp"},
		{ItemID: 408, Count: 1, RatePct: 100, Rounds: []int{150}, ItemType: domainitem.ItemTypeConsumable, DefaultName: "Nội Đơn Huyền Thú"},
		{ItemID: 2582, Count: 1, RatePct: 100, Rounds: []int{200}, ItemType: domainitem.ItemTypeConsumable, DefaultName: "Báo Chi Tấn Tiệp Cao Cấp"},
		{PoolStart: 3162, PoolEnd: 3177, Count: 1, RatePct: 100, Rounds: []int{200}, ItemType: domainitem.ItemTypeConsumable, DefaultName: "Công Thức Dung Hợp Lông Vũ"},
	},
	16: {
		{ItemID: 4837, Count: 1, RatePct: 100, Rounds: []int{5, 10}, ItemType: domainitem.ItemTypeMaterial, DefaultName: "Bảo Rương Thần Bí"},
		{ItemID: 2331, Count: 1, RatePct: 20, Rounds: []int{10}, ItemType: domainitem.ItemTypeMaterial, DefaultName: "Thâm Hồng Tinh"},
		{ItemID: 2356, Count: 1, RatePct: 20, Rounds: []int{10}, ItemType: domainitem.ItemTypeMaterial, DefaultName: "Hoán Thần Thạch"},
		{ItemID: 7249, Count: 1, RatePct: 20, Rounds: []int{10}, ItemType: domainitem.ItemTypeMaterial, DefaultName: "Xu Kết Tinh Trí Thạch"},
		{IsMedal: true, Count: 1, RatePct: 100, Rounds: []int{10}, MinLevel: 80, DefaultName: "Ấn Chương Bất Khuất"},
	},
}

func entryMatchesRound(e loopMilestoneEntry, round int) bool {
	if e.EveryRound {
		return true
	}
	for _, r := range e.Rounds {
		if r == round {
			return true
		}
	}
	return false
}

func resolveIndomitableMedalID(gd *gamedata.Manager, level int) int {
	if gd == nil || level < 80 {
		return 0
	}
	bestID := 0
	bestLevel := -1
	for id := 339; id <= 349; id++ {
		m := gd.GetMedal(id)
		if m == nil {
			continue
		}
		reqLv := int(m.Clevel)
		if reqLv <= level && reqLv > bestLevel {
			bestLevel = reqLv
			bestID = id
		}
	}
	return bestID
}

func rollLoopMilestoneDrops(loopID, round, level int, gd *gamedata.Manager, rollFn func(int) int) ([]item.BagGrant, int) {
	entries := loopMilestoneTable[loopID]
	if len(entries) == 0 || round <= 0 {
		return nil, 0
	}
	var grants []item.BagGrant
	medalID := 0
	for _, e := range entries {
		if !entryMatchesRound(e, round) {
			continue
		}
		if e.MinLevel > 0 && level < e.MinLevel {
			continue
		}
		if e.RatePct < 100 && rollFn(100) >= e.RatePct {
			continue
		}
		if e.IsMedal {
			if id := resolveIndomitableMedalID(gd, level); id > 0 {
				medalID = id
			}
			continue
		}
		tid := e.ItemID
		if e.PoolStart > 0 && e.PoolEnd >= e.PoolStart {
			span := e.PoolEnd - e.PoolStart + 1
			tid = e.PoolStart + rollFn(span)
		}
		if tid <= 0 || e.Count <= 0 {
			continue
		}
		itType := e.ItemType
		if itType == 0 {
			itType = domainitem.ItemTypeMaterial
		}
		grants = append(grants, item.BagGrant{
			TemplateID: tid,
			ItemType:   itType,
			Count:      e.Count,
			IsBound:    true,
		})
	}
	return grants, medalID
}
