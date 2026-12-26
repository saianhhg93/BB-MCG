// FIX_64(A) guild loop (loop_id=2) reward table approved in Q2: 4000*k guild EXP, 2500*k guild funds, 200*k personal contrib.
package quest

const (
	guildLoopMaxRounds       = 15
	guildLoopExpPerRound     = 4000
	guildLoopFundsPerRound   = 2500
	guildLoopContribPerRound = 200
)

type GuildLoopReward struct {
	GuildExp        int64
	GuildFunds      int64
	PersonalContrib int64
}

type GuildLoopRewardResult struct {
	GuildID          int64
	GuildExp         int64
	GuildFunds       int64
	PersonalContrib  int64
	CharName         string
	MemberIDs        []int64
	NewNormalContrib int
	NewDonateContrib int
}

func LookupGuildLoopReward(round int) GuildLoopReward {
	if round < 1 || round > guildLoopMaxRounds {
		return GuildLoopReward{}
	}
	k := int64(round)
	return GuildLoopReward{
		GuildExp:        guildLoopExpPerRound * k,
		GuildFunds:      guildLoopFundsPerRound * k,
		PersonalContrib: guildLoopContribPerRound * k,
	}
}
