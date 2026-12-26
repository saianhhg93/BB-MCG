// Open-sourced by BaoLT

package guild

import "time"

type GuildApplication struct {
	ID             int64
	GuildID        int64
	CharacterID    int64
	CharacterName  string
	CharacterClass int
	CharacterLevel int
	CharacterExp   int64
	Message        string
	Status         int
	CreatedAt      time.Time
	ProcessedAt    *time.Time
	ProcessedBy    *int64
	Online         bool
}

type GuildWarehouseSlot struct {
	ID         int64
	GuildID    int64
	SlotIndex  int
	TemplateID int
	StackCount int
}

type BuildingSlotChange struct {
	SlotID   int64 `json:"id"`
	SID      int   `json:"sid"`
	StackNum int   `json:"stackNum"`
	Deleted  bool  `json:"deleted"`
}

type CompleteBuildingRequest struct {
	GuildID       int64
	ExtendID      int
	ExpectedTID   int
	TargetTID     int
	MoneyCost     int64
	ExpCost       int64
	GenMCost      int
	RareMCost     int
	SPMCost       int
	NewGuildLevel int
}

type CompleteBuildingResult struct {
	OK          bool
	Reason      string
	SlotChanges []BuildingSlotChange
}

func (a *GuildApplication) ToDTO() map[string]interface{} {
	status := 0
	if a.Online {
		status = 1
	}

	return map[string]interface{}{
		"id":            a.ID,
		"tableId":       a.ID,
		"gid":           a.GuildID,
		"cid":           a.CharacterID,
		"rank":          RankApplicant,
		"status":        status,
		"name":          a.CharacterName,
		"level":         a.CharacterLevel,
		"class":         a.CharacterClass,
		"memberClass":   a.CharacterClass,
		"note":          a.Note(),
		"normalContrib": 0,
		"donateContrib": 0,
	}
}

func (a *GuildApplication) Note() string {
	return a.CharacterName + "|" + itoa(a.CharacterClass) + "|" + itoa64(a.CharacterExp)
}

func (s *GuildWarehouseSlot) ToDTO() map[string]interface{} {
	sid := 500 + s.SlotIndex + 1
	return map[string]interface{}{
		"id":       s.ID,
		"sid":      sid,
		"type":     28,
		"itemId":   sid,
		"stackNum": s.StackCount,
		"tid":      s.TemplateID,
	}
}

type DevelopSkillRequest struct {
	GuildID        int64
	SkillID        int
	SkillLevel     int
	FamilySkillIDs []int
	MoneyCost      int64
	ExpCost        int64
}

type DevelopSkillResult struct {
	OK     bool
	Reason string
}
