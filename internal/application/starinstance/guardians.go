// Guardians of the twelve palaces: which existing creature each one looks like, and its stats by palace level.
package starinstance

import (
	"fmt"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/gamedata/models"
)

type CreatureSource interface {
	GetCreature(id int) *models.CreatureTemplate
}

type guardian struct {
	name       string
	creatureID int
}

var guardians = [WarMapSidMax]guardian{
	{"Bạch Dương", 458},
	{"Kim Ngưu", 455},
	{"Song Tử", 460},
	{"Cự Giải", 462},
	{"Sư Tử", 461},
	{"Xử Nữ", 454},
	{"Thiên Bình", 464},
	{"Hổ Cáp", 453},
	{"Nhân Mã", 459},
	{"Ma Kết", 463},
	{"Bảo Bình", 456},
	{"Song Ngư", 457},
}

func GuardianOf(src CreatureSource, sid, level int) appcombat.NPCTemplateData {
	g := guardians[sid-1]
	out := appcombat.NPCTemplateData{
		ID:          3000 + sid*10 + level,
		Name:        fmt.Sprintf("Thủ Hộ %s (Cấp %d)", g.name, level),
		Level:       30 + level*5,
		Life:        5000 + level*2000,
		Attack:      300 + level*80,
		MagicAttack: 300 + level*80,
		Defense:     150 + level*40,
		Speed:       120 + level*10,
		ResCode:     2001,
		BossFlag:    1,
	}
	if src == nil {
		return out
	}
	if look := src.GetCreature(g.creatureID); look != nil {
		out.ResCode, out.IconCode, out.ColorCode = int(look.ResCode), int(look.IconCode), int(look.ColorCode)
	}
	return out
}
