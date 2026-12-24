// Copy of an item that shares no pointer or map with the original, for snapshots and rollbacks.
package item

import "maps"

func (i *Item) Clone() *Item {
	if i == nil {
		return nil
	}
	cp := *i
	cp.Properties = maps.Clone(i.Properties)
	if i.Durability != nil {
		v := *i.Durability
		cp.Durability = &v
	}
	if i.MaxDurability != nil {
		v := *i.MaxDurability
		cp.MaxDurability = &v
	}
	return &cp
}
