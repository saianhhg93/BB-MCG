// Catalog of skill books (item type 505) that can be set as skill gems, matched to the skill each one teaches.
package skillgem

import (
	"sort"
	"strconv"
	"strings"

	"mcgame-server/internal/gamedata/models"
)

const skillBookItemType = 505

var bookSkillIDOverrides = map[int]int{
	1415: 3422,
}

type BookEntry struct {
	Tid   int `json:"tid"`
	Sid   int `json:"sid"`
	Level int `json:"level"`
	Cls   int `json:"cls"`
	Shop  int `json:"shop"`
}

func parseReqClass(raw string) int {
	trimmed := strings.Trim(strings.TrimSpace(raw), "|")
	if trimmed == "" {
		return 0
	}
	parts := strings.Split(trimmed, "|")
	for _, p := range parts {
		if v, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && v >= 1 && v <= 6 {
			return v
		}
	}
	return 0
}

func stripBookPrefix(name string) string {
	trimmed := strings.TrimSpace(name)
	for _, prefix := range []string{
		"Sách Skill Gems - ",
		"Sách Skill Gems- ",
		"Sách skill gems - ",
		"Sách skill gems- ",
		"Sách Skill Gems -",
		"Sách Skill Gems-",
		"Sách Kỹ Năng - ",
		"Sách Kỹ Năng- ",
		"Sách kỹ năng - ",
		"Sách kỹ năng- ",
		"Sách Kỹ Năng -",
		"Sách Kỹ Năng-",
	} {
		if strings.HasPrefix(trimmed, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, prefix))
		}
	}
	return trimmed
}

func (s *Service) buildBooks() ([]BookEntry, map[int]BookEntry) {
	books := make([]BookEntry, 0)
	byTid := make(map[int]BookEntry)
	if s.gameData == nil {
		return books, byTid
	}
	allSkills := s.gameData.GetAllSkills()
	skillByID := make(map[int]*models.SkillTemplate, len(allSkills))
	skillByName := make(map[string]*models.SkillTemplate, len(allSkills))
	for _, sk := range allSkills {
		if sk == nil {
			continue
		}
		skillByID[int(sk.ID)] = sk
		key := strings.ToLower(strings.TrimSpace(sk.Name))
		if existing, exists := skillByName[key]; !exists || int(sk.Level) < int(existing.Level) || (int(sk.Level) == int(existing.Level) && sk.ID < existing.ID) {
			skillByName[key] = sk
		}
	}
	for _, tpl := range s.gameData.GetAllItemTemplates() {
		if tpl == nil || int(tpl.Type) != skillBookItemType {
			continue
		}
		var matched *models.SkillTemplate
		if overrideID, ok := bookSkillIDOverrides[int(tpl.ID)]; ok {
			matched = skillByID[overrideID]
		}
		if matched == nil && tpl.SkillID > 0 {
			matched = skillByID[int(tpl.SkillID)]
		}
		if matched == nil {
			cleanName := strings.ToLower(stripBookPrefix(tpl.Name))
			matched = skillByName[cleanName]
		}
		sid := int(tpl.SkillID)
		lvl := int(tpl.Level)
		if lvl <= 0 {
			lvl = 1
		}
		cls := parseReqClass(tpl.ReqClass)
		if matched != nil {
			sid = int(matched.ID)
			if matched.Level > 0 {
				lvl = int(matched.Level)
			}
			if parsedCls := parseReqClass(matched.ReqClass); parsedCls > 0 {
				cls = parsedCls
			}
		}
		entry := BookEntry{
			Tid:   int(tpl.ID),
			Sid:   sid,
			Level: lvl,
			Cls:   cls,
			Shop:  0,
		}
		books = append(books, entry)
		byTid[entry.Tid] = entry
	}
	sort.Slice(books, func(i, j int) bool {
		return books[i].Tid < books[j].Tid
	})
	return books, byTid
}
