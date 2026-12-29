// Monsters, fish schools and chests that events put on their own maps, added to the NPC list of the scene.
package scene

type eventSpawnSource interface {
	AddTo(list map[string]interface{}, mapID, channelID int)
}

func (h *Handler) AddEventSpawns(src eventSpawnSource) { h.eventSpawns = append(h.eventSpawns, src) }
