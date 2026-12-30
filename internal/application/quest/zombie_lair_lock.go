// FIX_102 Part B (K3): year-round service-layer lock for the 4 Zombie Lair quests (5468, 5469, 5471, 5472).
package quest

const MsgZombieLairQuestLocked = "Vui lòng thực hiện tại Kẻ Gác Cổng Địa Ngục hoặc Tiểu Cương Thi trong sự kiện Vu Lan."

var lockedZombieLairQuests = map[int]bool{
	5468: true,
	5469: true,
	5471: true,
	5472: true,
}

func IsLockedZombieLairQuest(questID int) bool {
	return lockedZombieLairQuests[questID]
}
