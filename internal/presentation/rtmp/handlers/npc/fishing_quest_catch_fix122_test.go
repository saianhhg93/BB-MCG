// FIX_122: level 7 schools yield salmon only while an unfinished quest collects it.
package npc

import (
	"context"
	"testing"

	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
)

func TestFix122_SalmonOnlyForUnfinishedQuest(t *testing.T) {
	cases := []struct {
		name    string
		level   float64
		target  int
		current int
		want    int
	}{
		{"quest needs salmon", 7, 2368, 0, 2368},
		{"already has thirty", 7, 2368, 30, 2367},
		{"other quest", 7, 2489, 0, 2367},
		{"lower school", 6, 2368, 0, 2366},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			active := []*domainquest.QuestProgress{{CharacterID: 1, QuestID: 5048, Status: domainquest.QuestStatusActive,
				Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveCollectItem, Target: tc.target, Required: 30, Current: tc.current}}}}
			handler, _, _, _ := newFix118Bench(t, "-1", active)
			if got := handler.fishingCatchTemplateID(context.Background(), 1, &models.NpcTemplate{ID: 1596, Type: 21, Lv: tc.level}); got != tc.want {
				t.Fatalf("catch = %d, want %d", got, tc.want)
			}
		})
	}
}
