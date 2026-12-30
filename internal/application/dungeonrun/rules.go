// Declarative rule types used by DungeonSpec: gates, battles, NPC actions, NPC visibility, and the final boss reward.
package dungeonrun

const FinalRewardLevelCap = 160

type GateRule struct {
	GateID       int
	MapID        int
	ToMap        int
	QuestID      int
	BossNPCIDs   []int
	RequireChest bool
	QuestToday   bool
	Needs        []int
	RandomGroup  string
	KeyItemID    int
	KeyItemName  string
	Hint         string
	Landing      *Point
}

type StartCondition int

const (
	StartAlways StartCondition = iota
	StartIfRosterDoing
	StartIfLeaderDoingOrDone
)

type StatScale struct {
	HP  int
	Atk int
	Def int
}

type BattleRule struct {
	NPCID        int
	MapID        int
	QuestID      int
	CreatureID   int
	Treasure     bool
	RequiredWins int
	Needs        []int
	Start        StartCondition
	QuestNPC     bool
	RefightItem  int
	RefightQty   int
	GrantItemID  int
	GrantName    string
	MoneyChance  float64
	HideWhenDone bool
	Boss         StatScale
	Minions      map[int]StatScale
	OtherMinions StatScale
	Rank         BattleRank
	Followers    []int
	Label        string
	Hint         string
	Fake         bool
	AnyMember    bool
	Share        *WinShare
	Weaken       *WeakenRule
}

type WinShare struct {
	ExpPermille   int
	MoneyPermille int
}

type WeakenRule struct {
	NPCID  int
	PerWin int
	Max    int
}

type ActionKind int

const (
	ActionQuestShard ActionKind = iota
	ActionStele
	ActionMoneyChest
	ActionGather
	ActionQuiz
	ActionScatter
	ActionCollect
	ActionInfo
	ActionTalk
)

type ActionRule struct {
	Kind     ActionKind
	MapID    int
	QuestID  int
	ItemID   int
	ItemName string
	PerClaim int
	Required int
	Group    []int
	Needs    []int
	ToMaps   []int
	Done     string
	Missing  string
	Success  string
	Talk     []TalkOutcome
}

type RevealRule struct {
	MapID int
	Needs []int
}

type RewardDrop struct {
	TemplateID int
	Qty        int
	IsBound    bool
	Rate       float64
	RareBox    bool
}

type FinalReward struct {
	BossNPCID  int
	Rounds     int
	Percent    int
	OncePerDay bool
	Drops      []RewardDrop
}

func (b BattleRule) WinsNeeded() int {
	if b.RequiredWins < 1 {
		return 1
	}
	return b.RequiredWins
}

func (p *Progress) Done(npcID int) bool {
	return p != nil && (p.KilledBosses[npcID] || p.KilledTreasures[npcID] || p.Marks[npcID])
}

func (p *Progress) AllDone(npcIDs []int) bool {
	for _, id := range npcIDs {
		if !p.Done(id) {
			return false
		}
	}
	return true
}

func (p *Progress) Claimed(npcID int, charID int64) bool {
	return p != nil && p.Claims[npcID][charID]
}

func (p *Progress) ClaimedAll(npcIDs []int, charID int64) bool {
	for _, id := range npcIDs {
		if !p.Claimed(id, charID) {
			return false
		}
	}
	return true
}

func (p *Progress) Owes(npcID int, charID int64) bool {
	return p != nil && p.Owed[npcID][charID]
}

func (p *Progress) OwesAny(charID int64) bool {
	for npcID := range p.Owed {
		if p.Owes(npcID, charID) {
			return true
		}
	}
	return false
}

func setFlag(m *map[int]bool, id int) bool {
	if (*m)[id] {
		return false
	}
	if *m == nil {
		*m = make(map[int]bool)
	}
	(*m)[id] = true
	return true
}

func setMemberFlag(m *map[int]map[int64]bool, npcID int, charID int64) bool {
	if (*m)[npcID][charID] {
		return false
	}
	if *m == nil {
		*m = make(map[int]map[int64]bool)
	}
	if (*m)[npcID] == nil {
		(*m)[npcID] = make(map[int64]bool)
	}
	(*m)[npcID][charID] = true
	return true
}

func clearMemberFlag(m map[int]map[int64]bool, npcID int, charID int64) bool {
	if !m[npcID][charID] {
		return false
	}
	delete(m[npcID], charID)
	if len(m[npcID]) == 0 {
		delete(m, npcID)
	}
	return true
}
