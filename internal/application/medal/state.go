// Medal (Ấn Chương) persisted panel state aliases backed by internal/domain/medal.
package medal

import domainmedal "mcgame-server/internal/domain/medal"

const (
	expStateKey       = domainmedal.ExpStateKey
	bagStateKey       = domainmedal.BagStateKey
	petBuffStateKey   = domainmedal.PetBuffStateKey
	charBuffStateKey  = domainmedal.CharBuffStateKey
	checkFlagStateKey = domainmedal.CheckFlagStateKey

	bagMaxID      = domainmedal.BagMaxID
	bagDisplayCap = domainmedal.BagDisplayCap

	petEquipMin = domainmedal.PetEquipMin
	petEquipMax = domainmedal.PetEquipMax
	petEngrave  = domainmedal.PetEngraveSlot

	charEquipMin = domainmedal.CharEquipMin
	charEquipMax = domainmedal.CharEquipMax
	charEngrave  = domainmedal.CharEngraveSlot

	moveTypeChar = domainmedal.MoveTypeChar
	moveTypePet  = domainmedal.MoveTypePet
)

type BagEntry = domainmedal.BagEntry
type State = domainmedal.State

func defaultState() *State {
	return domainmedal.DefaultState()
}

func stateFromMap(raw map[string]interface{}) *State {
	return domainmedal.StateFromMap(raw)
}

func isPetEquip(sid int) bool  { return domainmedal.IsPetEquipSlot(sid) }
func isCharEquip(sid int) bool { return domainmedal.IsCharEquipSlot(sid) }
func isEquipSlot(sid int) bool { return domainmedal.IsEquipSlot(sid) }
func isInventory(sid int) bool { return domainmedal.IsInventorySlot(sid) }
