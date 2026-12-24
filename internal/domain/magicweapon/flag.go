// Open-sourced by BaoLT

package magicweapon

import "encoding/json"

type SuccinctSlot struct {
	PropType int     `json:"propType"`
	PropVal  float64 `json:"propVal"`
}

type SubFlag struct {
	Succ0 *SuccinctSlot `json:"succ0,omitempty"`
	Succ1 *SuccinctSlot `json:"succ1,omitempty"`
	Succ2 *SuccinctSlot `json:"succ2,omitempty"`
}

func (f *SubFlag) Get(index int) *SuccinctSlot {
	switch index {
	case 0:
		return f.Succ0
	case 1:
		return f.Succ1
	case 2:
		return f.Succ2
	}
	return nil
}

func (f *SubFlag) Set(index int, slot *SuccinctSlot) {
	switch index {
	case 0:
		f.Succ0 = slot
	case 1:
		f.Succ1 = slot
	case 2:
		f.Succ2 = slot
	}
}

func ParseSubFlag(raw string) *SubFlag {
	if raw == "" {
		return &SubFlag{}
	}
	var f SubFlag
	if err := json.Unmarshal([]byte(raw), &f); err != nil {
		return &SubFlag{}
	}
	return &f
}

func (f *SubFlag) Encode() (string, error) {
	if f == nil {
		return "", nil
	}
	b, err := json.Marshal(f)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

type MainFlag struct {
	StageAdd int `json:"stageAdd"`
}

func ParseMainFlag(raw string) *MainFlag {
	var f MainFlag
	if raw == "" || json.Unmarshal([]byte(raw), &f) != nil {
		return &MainFlag{}
	}
	return &f
}

func (f *MainFlag) Encode() (string, error) {
	if f == nil {
		return "", nil
	}
	b, err := json.Marshal(f)
	return string(b), err
}

func (f *SubFlag) MaxedSlots() int {
	count := 0
	for i := 0; i < SuccinctSlots; i++ {
		slot := f.Get(i)
		if slot == nil {
			continue
		}
		if r, ok := ActivatePropRange(slot.PropType); ok && r.Maxed(slot.PropVal) {
			count++
		}
	}
	return count
}
