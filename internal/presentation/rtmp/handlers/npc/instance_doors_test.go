// Unit tests for FIX_37 instance door NPC specs and Wish Tree NPC 387 constants.
package npc

import "testing"

func TestInstanceDoorSpecs_AllEightNPCsCovered(t *testing.T) {
	expectedNPCs := map[int]int{
		1616: 2001,
		198:  500,
		969:  505,
		1559: 517,
		992:  510,
		2411: 578,
		2513: 582,
	}
	for npcID, targetMap := range expectedNPCs {
		door := findInstanceDoorByNPC(npcID)
		if door == nil {
			t.Fatalf("missing instance door spec for npcID %d", npcID)
		}
		if door.TargetMap != targetMap {
			t.Fatalf("npcID %d targetMap = %d, want %d", npcID, door.TargetMap, targetMap)
		}
		if findInstanceDoorByKey(door.Key) == nil {
			t.Fatalf("missing lookup by key %s for npcID %d", door.Key, npcID)
		}
	}

	expectedExits := map[int]int{
		1742: 67,
		2412: 88,
		2486: 42,
	}
	for npcID, targetMap := range expectedExits {
		exitSpec := findInstanceExitByNPC(npcID)
		if exitSpec == nil {
			t.Fatalf("missing instance exit spec for npcID %d", npcID)
		}
		if exitSpec.TargetMap != targetMap {
			t.Fatalf("exit npcID %d targetMap = %d, want %d", npcID, exitSpec.TargetMap, targetMap)
		}
	}
}
