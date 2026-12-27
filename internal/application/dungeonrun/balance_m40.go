// M40 balance table: stats of FIX_81 battles as percentages of creature 2192 at the dungeon level. Tune numbers here only.
package dungeonrun

type BattleRank int

const (
	RankFromData BattleRank = iota
	RankElite
	RankMidBoss
	RankFinalBoss
)

const (
	M40ModelCreatureID = 2192

	M40EliteHP, M40EliteAtk, M40EliteDef = 3, 6, 8
	M40MidHP, M40MidAtk, M40MidDef       = 4, 7, 8
	M40FinalHP, M40FinalAtk, M40FinalDef = 5, 8, 8

	M40FollowerHPPct  = 30
	M40FollowerAtkPct = 50
	M40EliteFollowers = 2
	M40BossFollowers  = 4

	FullPercent = 100
)

var M40Ranks = map[BattleRank]StatScale{
	RankElite:     {HP: M40EliteHP, Atk: M40EliteAtk, Def: M40EliteDef},
	RankMidBoss:   {HP: M40MidHP, Atk: M40MidAtk, Def: M40MidDef},
	RankFinalBoss: {HP: M40FinalHP, Atk: M40FinalAtk, Def: M40FinalDef},
}

type Difficulty struct {
	Name      string
	StatPct   int
	RewardPct int
}

func (s DungeonSpec) DifficultyAt(level int) Difficulty {
	if level < 1 || level > len(s.Difficulties) {
		return Difficulty{StatPct: FullPercent, RewardPct: FullPercent}
	}
	return s.Difficulties[level-1]
}
