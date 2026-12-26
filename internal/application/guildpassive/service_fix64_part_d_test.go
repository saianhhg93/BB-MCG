// FIX_64(D) tests: all 36 DB guild stat skill rows produce exact bonuses, highest level per family wins,
// bonuses persist after leaving a guild (Q1), and levels 7..10 plus 4 locked families return zero.
package guildpassive

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fakeSkillSource struct {
	ids []int
}

func (f fakeSkillSource) GetAllSkills(_ context.Context, charID int64) ([]*domainskill.CharacterSkill, error) {
	out := make([]*domainskill.CharacterSkill, 0, len(f.ids))
	for _, id := range f.ids {
		sk := domainskill.NewCharacterSkill(charID, id)
		out = append(out, sk)
	}
	return out, nil
}

func loadGuildStatFixture(t *testing.T) *gamedata.Manager {
	t.Helper()
	raw, err := os.ReadFile("testdata/guild_stat_skills_36.json")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	var parsed map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("unmarshal testdata: %v", err)
	}
	tables := make(map[string][]string, len(parsed))
	for name, rows := range parsed {
		strs := make([]string, len(rows))
		for i, r := range rows {
			strs[i] = string(r)
		}
		tables[name] = strs
	}
	return memrepo.GameData(t, tables)
}

func TestFIX64D_All36DBRowsProduceExactBonuses(t *testing.T) {
	ctx := context.Background()
	gd := loadGuildStatFixture(t)
	cases := []struct {
		id   int
		prop int
		want int
	}{
		{3935, domainchar.PropAttack, 100},
		{3940, domainchar.PropAttack, 150},
		{3941, domainchar.PropAttack, 250},
		{3942, domainchar.PropAttack, 350},
		{3943, domainchar.PropAttack, 500},
		{3944, domainchar.PropAttack, 750},
		{3936, domainchar.PropMagicAttack, 100},
		{3950, domainchar.PropMagicAttack, 150},
		{3951, domainchar.PropMagicAttack, 250},
		{3952, domainchar.PropMagicAttack, 350},
		{3953, domainchar.PropMagicAttack, 500},
		{3954, domainchar.PropMagicAttack, 750},
		{3937, domainchar.PropDefense, 250},
		{3959, domainchar.PropDefense, 375},
		{3960, domainchar.PropDefense, 625},
		{3961, domainchar.PropDefense, 875},
		{3962, domainchar.PropDefense, 1250},
		{3963, domainchar.PropDefense, 1875},
		{3939, domainchar.PropMagicDef, 250},
		{3968, domainchar.PropMagicDef, 375},
		{3969, domainchar.PropMagicDef, 625},
		{3970, domainchar.PropMagicDef, 875},
		{3971, domainchar.PropMagicDef, 1250},
		{3972, domainchar.PropMagicDef, 1875},
		{5318, domainchar.PropMaxHP, 150},
		{5317, domainchar.PropMaxHP, 300},
		{5316, domainchar.PropMaxHP, 500},
		{5315, domainchar.PropMaxHP, 750},
		{5314, domainchar.PropMaxHP, 1050},
		{5313, domainchar.PropMaxHP, 1400},
		{5328, domainchar.PropMaxMP, 75},
		{5327, domainchar.PropMaxMP, 150},
		{5326, domainchar.PropMaxMP, 250},
		{5325, domainchar.PropMaxMP, 375},
		{5324, domainchar.PropMaxMP, 525},
		{5323, domainchar.PropMaxMP, 700},
	}

	for _, tc := range cases {
		svc := NewService(fakeSkillSource{ids: []int{tc.id}}, gd, zap.NewNop())
		got := svc.AggregateCharacterStatBonuses(ctx, 1)
		if got.Flat[tc.prop] != tc.want {
			t.Fatalf("skill %d prop %d = %d, want %d", tc.id, tc.prop, got.Flat[tc.prop], tc.want)
		}
		if len(got.Flat) != 1 || len(got.Percent) != 0 || len(got.Float) != 0 {
			t.Fatalf("skill %d unexpected extra bonuses: %+v", tc.id, got)
		}
	}
}

func TestFIX64D_HighestLevelWinsAndPersistsWithoutGuild(t *testing.T) {
	ctx := context.Background()
	gd := loadGuildStatFixture(t)
	svc := NewService(fakeSkillSource{ids: []int{3935, 3940, 5318, 5313}}, gd, zap.NewNop())
	got := svc.AggregateCharacterStatBonuses(ctx, 1)
	if got.Flat[domainchar.PropAttack] != 150 {
		t.Fatalf("attack = %d, want 150 (not 250)", got.Flat[domainchar.PropAttack])
	}
	if got.Flat[domainchar.PropMaxHP] != 1400 {
		t.Fatalf("maxHP = %d, want 1400 (not 1550)", got.Flat[domainchar.PropMaxHP])
	}
}

func TestFIX64D_Level7To10AndLockedFamiliesGiveZero(t *testing.T) {
	ctx := context.Background()
	gd := loadGuildStatFixture(t)
	excluded := []int{3945, 3955, 3964, 3973, 5312, 5322, 5246, 5256, 5266, 5276}
	svc := NewService(fakeSkillSource{ids: excluded}, gd, zap.NewNop())
	got := svc.AggregateCharacterStatBonuses(ctx, 1)
	if len(got.Flat) != 0 || len(got.Percent) != 0 || len(got.Float) != 0 {
		t.Fatalf("excluded skills must give zero bonuses, got %+v", got)
	}
}
