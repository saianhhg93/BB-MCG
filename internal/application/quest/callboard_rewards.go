// FIX_77 Part B3: extra CallBoard bounty rewards — 1 bound Lệnh Bài Treo Thưởng (1407)
// and 2 independently rolled bound crafting materials using ColorCode = level - 1.
package quest

import (
	"mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
)

const CallBoardTokenItemID = 1407

var callBoardMaterialPool = [10]int{7, 18, 21, 22, 23, 24, 25, 26, 27, 28}

type materialLevelProb struct {
	level int
	pct   int
}

var callBoardMaterialLevels = [5][]materialLevelProb{
	{{1, 100}},
	{{1, 60}, {2, 40}},
	{{2, 60}, {3, 35}, {4, 5}},
	{{3, 60}, {4, 35}, {5, 5}},
	{{4, 80}, {5, 20}},
}

func rollCallBoardMaterialLevel(color int, rollFn func(int) int) int {
	if color < 0 || color > 4 {
		color = 0
	}
	r := rollFn(100)
	acc := 0
	for _, entry := range callBoardMaterialLevels[color] {
		acc += entry.pct
		if r < acc {
			return entry.level
		}
	}
	last := callBoardMaterialLevels[color]
	return last[len(last)-1].level
}

func rollCallBoardExtraGrants(color int, rollFn func(int) int) []item.BagGrant {
	grants := make([]item.BagGrant, 0, 3)
	grants = append(grants, item.BagGrant{
		TemplateID: CallBoardTokenItemID,
		ItemType:   domainitem.ItemTypeConsumable,
		Count:      1,
		IsBound:    true,
	})
	for i := 0; i < 2; i++ {
		tid := callBoardMaterialPool[rollFn(len(callBoardMaterialPool))]
		lv := rollCallBoardMaterialLevel(color, rollFn)
		grants = append(grants, item.BagGrant{
			TemplateID: tid,
			ItemType:   domainitem.ItemTypeMaterial,
			Count:      1,
			IsBound:    true,
			ColorCode:  lv - 1,
		})
	}
	return grants
}
