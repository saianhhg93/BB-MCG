// Quests whose required items are only shown to the NPC and stay in the bag on turn-in.
// 1950 asks for five elder relics and pays the sixth; 1941 asks for all six. Each relic is a one-time quest
// reward with no drop, and quests 31578-31583 collect them one by one after rebirth, so neither may take them.
package quest

var showOnlyItemQuestIDs = map[int]bool{
	1941: true,
	1950: true,
}
