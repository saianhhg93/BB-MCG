// Fish schools and magic chests of Thi Câu Cá in the NPC list of the contest map.
package scene

type fishingSpawnSource interface {
	AddTo(list map[string]interface{}, mapID, channelID int)
}

func (h *Handler) SetFishingSpawns(src fishingSpawnSource) { h.fishingSpawns = src }
