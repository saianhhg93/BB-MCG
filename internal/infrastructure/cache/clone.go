// Deep-clone helpers for cached skill and quest entities so snapshots and callers never share mutable pointers.
package cache

import (
	"time"

	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/domain/skill"
)

func cloneTimePtr(src *time.Time) *time.Time {
	if src == nil {
		return nil
	}
	cp := *src
	return &cp
}

func cloneCharacterSkill(sk *skill.CharacterSkill) *skill.CharacterSkill {
	if sk == nil {
		return nil
	}
	cp := *sk
	if sk.SlotPosition != nil {
		slot := *sk.SlotPosition
		cp.SlotPosition = &slot
	}
	cp.CooldownEnd = cloneTimePtr(sk.CooldownEnd)
	return &cp
}

func cloneQuestProgress(q *quest.QuestProgress) *quest.QuestProgress {
	if q == nil {
		return nil
	}
	cp := *q
	if q.Objectives != nil {
		objs := make([]quest.Objective, len(q.Objectives))
		copy(objs, q.Objectives)
		cp.Objectives = objs
	}
	cp.CompletedAt = cloneTimePtr(q.CompletedAt)
	cp.ExpiresAt = cloneTimePtr(q.ExpiresAt)
	cp.LastReset = cloneTimePtr(q.LastReset)
	return &cp
}
