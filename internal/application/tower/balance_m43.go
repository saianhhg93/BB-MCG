// M43 balance table: guardian stats as a share of creature 2192 at the player's level, and tower rewards. Tune numbers here only.
//
// Floor N has (1 + N/20)% health, (5 + N/10)% attack and (6 + N/20)% defence. The shares are counted in hundredths of a
// percent so that every floor is a little harder than the one before.
package tower

import (
	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/predef"
)

const (
	M43BaseHP, M43BaseAtk, M43BaseDef = 100, 500, 600
	M43StepHP, M43StepAtk, M43StepDef = 5, 10, 5

	M43ExpPctPerFloor   = 5
	M43ChallengeExpMult = 2

	M23FloorsPerShare = 100
	M23MaxMultiplier  = 5
)

func guardian(floor int) (dungeonrun.StatScale, dungeonrun.Fighter) {
	return dungeonrun.StatScale{HP: 1, Atk: 1, Def: 1}, dungeonrun.Fighter{
		CreatureID: GuardianCreature(floor),
		Lead:       true,
		HPPct:      M43BaseHP + floor*M43StepHP,
		AtkPct:     M43BaseAtk + floor*M43StepAtk,
		DefPct:     M43BaseDef + floor*M43StepDef,
	}
}

func FloorExp(level int) int64 {
	table := predef.BasicGetExp
	level = max(0, min(level, len(table)-1))
	return table[level] * M43ExpPctPerFloor / 100
}

func ScaleCultivation(amount, bestFloor int) int {
	bestFloor = max(0, min(bestFloor, (M23MaxMultiplier-1)*M23FloorsPerShare))
	return amount + amount*bestFloor/M23FloorsPerShare
}
