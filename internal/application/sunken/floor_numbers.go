// Numbers of the 24 floors and the Sea King that the client text leaves open. Tune floor mechanics here only.
package sunken

import "time"

const (
	CoralChests    = 12
	CoralKeys      = 3
	RavineGroups   = 4
	RavineStepPct  = 10
	MazeRooms      = 3
	MazeDoors      = 3
	GuardWindow    = 5 * time.Minute
	WreckSailors   = 3
	KelpBushes     = 10
	KelpMisses     = 5
	MineFights     = 3
	MineRound      = 4
	SquidArms      = 4
	SquidRegrow    = 5 * time.Minute
	LatchCount     = 3
	LatchWindow    = 15 * time.Second
	SeahorseSpots  = 12
	SeahorseTouch  = 5
	SeahorseTime   = 3 * time.Minute
	PearlSpots     = 14
	PearlNeed      = 10
	PearlTime      = 5 * time.Minute
	PearlEelPct    = 20
	TideFights     = 3
	TideHealPct    = 5
	TwinFights     = 2
	TwinRevivePct  = 50
	TwinHPPct      = 60
	TwinAtkPct     = 75
	JellyFights    = 3
	WheelCount     = 5
	WheelAmbush    = 8
	ShellCount     = 5
	ShellRounds    = 3
	ShellFirst     = 3
	CurrentCalm    = 1
	CurrentSwift   = 2
	CurrentWhirl   = 3
	CalmFights     = 2
	SwiftRounds    = 10
	SwiftBeans     = 10
	WhirlPassPct   = 50
	WhirlPowerPct  = 50
	WaveSpots      = 6
	WaveEvery      = 2 * time.Minute
	WaveFlood      = 3
	WaveNeed       = 4
	FortTowers     = 4
	TowerPowerPct  = 20
	CrabFights     = 3
	CrabDefensePct = 100
	CrabReflectPct = 20
	MirrorFights   = 2
	BossPhasePct   = 50
)

var PressureWindows = [][2]int{{3, 6}, {5, 8}, {7, 10}}

var PressureHPPct = []int{30, 45, 60}

var BossPhaseSkills = [][]int{{0, 3728}, {3727, 0}}
