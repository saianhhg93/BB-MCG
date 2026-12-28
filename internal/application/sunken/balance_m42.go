// M42 balance table: stats of Sunken City battles as percentages of creature 2192 at the team's highest level. Tune numbers here only.
package sunken

import "mcgame-server/internal/application/dungeonrun"

const (
	M42Stage1HP, M42Stage1Atk, M42Stage1Def = 2, 6, 8
	M42Stage2HP, M42Stage2Atk, M42Stage2Def = 3, 6, 8
	M42Stage3HP, M42Stage3Atk, M42Stage3Def = 3, 7, 8
	M42Stage4HP, M42Stage4Atk, M42Stage4Def = 4, 7, 8
	M42BossHP, M42BossAtk, M42BossDef       = 4, 8, 8

	M42StageFollowers = 3
	M42BossFollowers  = 4

	NormalRounds = 20
	BossRounds   = 15

	CurseRoundsCut = 2
	CurseLives     = 4
	CurseAtkPct    = 20
	CurseHPPct     = 25
)

var M42Stages = [StageCount]dungeonrun.StatScale{
	{HP: M42Stage1HP, Atk: M42Stage1Atk, Def: M42Stage1Def},
	{HP: M42Stage2HP, Atk: M42Stage2Atk, Def: M42Stage2Def},
	{HP: M42Stage3HP, Atk: M42Stage3Atk, Def: M42Stage3Def},
	{HP: M42Stage4HP, Atk: M42Stage4Atk, Def: M42Stage4Def},
	{HP: M42BossHP, Atk: M42BossAtk, Def: M42BossDef},
}
