// FIX_86 Part A: year-round service-layer lock for the 12 Tet quests (1686-1693, 1762-1765).
package quest

const MsgTetQuestLocked = "Phần quà này nhận tại Sứ Giả Năm Mới trong dịp Tết."

var lockedTetQuests = map[int]bool{
	1686: true,
	1687: true,
	1688: true,
	1689: true,
	1690: true,
	1691: true,
	1692: true,
	1693: true,
	1762: true,
	1763: true,
	1764: true,
	1765: true,
}

func IsLockedTetQuest(questID int) bool {
	return lockedTetQuests[questID]
}

func checkAcceptBlockedQuest(questID int) error {
	if IsLockedTetQuest(questID) {
		return &QuestRuleError{Message: MsgTetQuestLocked}
	}
	if IsLockedZombieLairQuest(questID) {
		return &QuestRuleError{Message: MsgZombieLairQuestLocked}
	}
	if closedAreaTicketQuests[questID] {
		return &QuestRuleError{Message: MsgAreaNotOpen}
	}
	if questID == testClosedQuestID {
		return &QuestRuleError{Message: MsgFeatureNotOpen}
	}
	return nil
}
