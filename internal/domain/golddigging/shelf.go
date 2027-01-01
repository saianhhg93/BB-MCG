// The shelf of one player: four different goods drawn by weight, each sold once. Prices always come from the current list.
package golddigging

const (
	Seats         = 4
	FreeRefreshes = 3
	RefreshAll    = 20
	RefreshOne    = 6
	bundlePercent = 90
)

type Good struct {
	ItemID int
	Name   string
	Amount int
	Price  int
	Weight float64
}

type Slot struct {
	ItemID int  `json:"id"`
	Bought bool `json:"bought"`
}

type Shelf struct {
	Day      string
	FreeUsed int
	Slots    []Slot
}

func (s *Shelf) Clone() *Shelf {
	copied := *s
	copied.Slots = append([]Slot(nil), s.Slots...)
	return &copied
}

func (s *Shelf) Roll(day string) {
	if s.Day != day {
		s.Day, s.FreeUsed = day, 0
	}
}

func (s *Shelf) Holds(goods map[int]Good) bool {
	if len(s.Slots) != Seats {
		return false
	}
	for _, slot := range s.Slots {
		if _, sold := goods[slot.ItemID]; !sold {
			return false
		}
	}
	return true
}

func (s *Shelf) Untouched() bool {
	for _, slot := range s.Slots {
		if slot.Bought {
			return false
		}
	}
	return true
}

func (s *Shelf) SoldOut() bool {
	for _, slot := range s.Slots {
		if !slot.Bought {
			return false
		}
	}
	return true
}

func BundlePrice(total int) int {
	return (total*bundlePercent + 99) / 100
}

func Fill(goods []Good, roll func() float64) []Slot {
	slots, taken := make([]Slot, 0, Seats), make(map[int]bool, Seats)
	for len(slots) < Seats {
		id, ok := Draw(goods, taken, roll)
		if !ok {
			return nil
		}
		taken[id] = true
		slots = append(slots, Slot{ItemID: id})
	}
	return slots
}

func Draw(goods []Good, taken map[int]bool, roll func() float64) (int, bool) {
	total, last := 0.0, 0
	for _, good := range goods {
		if !taken[good.ItemID] {
			total += good.Weight
			last = good.ItemID
		}
	}
	if last == 0 {
		return 0, false
	}
	left := roll() * total
	for _, good := range goods {
		if taken[good.ItemID] {
			continue
		}
		if left -= good.Weight; left < 0 {
			return good.ItemID, true
		}
	}
	return last, true
}
