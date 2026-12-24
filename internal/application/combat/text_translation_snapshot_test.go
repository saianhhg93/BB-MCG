// Snapshots computed combat outputs for every skill and buff before and after applying FIX_52 text translations.
package combat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

type fix52CombatDump struct {
	Skills []gamedatamodels.SkillTemplate `json:"skills"`
	Buffs  []gamedatamodels.BuffTemplate  `json:"buffs"`
}

type fix52TranslationRow struct {
	Table      string `json:"table"`
	ID         int    `json:"id"`
	Field      string `json:"field"`
	NewDB      string `json:"new_db"`
	ClientOnly bool   `json:"client_only"`
}

type fix52SkillSnapshot struct {
	ID           int                           `json:"id"`
	SkillType    int                           `json:"skill_type"`
	TargetType   int                           `json:"target_type"`
	AttackCount  int                           `json:"attack_count"`
	FrontEffID   int                           `json:"front_eff_id"`
	AttackEffID  int                           `json:"attack_eff_id"`
	SkillEffID   int                           `json:"skill_eff_id"`
	BulletID     int                           `json:"bullet_id"`
	BaseDamage   int                           `json:"base_damage"`
	Multiplier   float64                       `json:"multiplier"`
	MPCost       int                           `json:"mp_cost"`
	SPCost       int                           `json:"sp_cost"`
	Cooldown     int                           `json:"cooldown"`
	Range        int                           `json:"range"`
	ReqLevel     int                           `json:"req_level"`
	Kind         int                           `json:"kind"`
	CombatTarget domaincombat.TargetType       `json:"combat_target"`
	AreaType     domaincombat.AreaType         `json:"area_type"`
	AreaSize     int                           `json:"area_size"`
	BuffID       int                           `json:"buff_id"`
	BuffIconID   int                           `json:"buff_icon_id"`
	BuffEffect   domaincombat.StatusEffectType `json:"buff_effect"`
	BuffRate     float64                       `json:"buff_rate"`
	BuffDuration int                           `json:"buff_duration"`
	Pet          *domaincombat.PetSkillProfile `json:"pet,omitempty"`
	TurnProc     *domaincombat.TurnProc        `json:"turn_proc,omitempty"`
}

type fix52BuffSnapshot struct {
	ID    int                    `json:"id"`
	Level int                    `json:"level"`
	Spec  *domaincombat.BuffSpec `json:"spec"`
}

type fix52CombatSnapshot struct {
	Skills []fix52SkillSnapshot `json:"skills"`
	Buffs  []fix52BuffSnapshot  `json:"buffs"`
}

func clearBuffName(spec *domaincombat.BuffSpec) {
	if spec != nil {
		spec.Name = ""
	}
}

func buildFix52Snapshot(t *testing.T, skills []gamedatamodels.SkillTemplate, buffs []gamedatamodels.BuffTemplate) fix52CombatSnapshot {
	t.Helper()
	mgr := gamedata.NewManager(nil, nil)
	rawSkills := make([]json.RawMessage, len(skills))
	for i := range skills {
		b, err := json.Marshal(skills[i])
		if err != nil {
			t.Fatal(err)
		}
		rawSkills[i] = b
	}
	rawBuffs := make([]json.RawMessage, len(buffs))
	for i := range buffs {
		b, err := json.Marshal(buffs[i])
		if err != nil {
			t.Fatal(err)
		}
		rawBuffs[i] = b
	}
	if err := mgr.GetCache().LoadTable("TBL_SKILL", rawSkills); err != nil {
		t.Fatal(err)
	}
	if err := mgr.GetCache().LoadTable("TBL_BUFF", rawBuffs); err != nil {
		t.Fatal(err)
	}
	adapter := NewGamedataSkillAdapter(mgr)
	snap := fix52CombatSnapshot{
		Skills: make([]fix52SkillSnapshot, 0, len(skills)),
		Buffs:  make([]fix52BuffSnapshot, 0, len(buffs)*2),
	}
	for i := range skills {
		id := int(skills[i].ID)
		info := adapter.GetSkillInfo(id)
		if info == nil || info.Template == nil {
			continue
		}
		if info.Pet != nil {
			for _, b := range info.Pet.Buffs {
				clearBuffName(b)
			}
		}
		if info.TurnProc != nil {
			clearBuffName(info.TurnProc.Buff)
		}
		snap.Skills = append(snap.Skills, fix52SkillSnapshot{
			ID:           id,
			SkillType:    int(info.Template.SkillType),
			TargetType:   int(info.Template.TargetType),
			AttackCount:  info.Template.AttackCount,
			FrontEffID:   info.Template.FrontEffID,
			AttackEffID:  info.Template.AttackEffID,
			SkillEffID:   info.Template.SkillEffID,
			BulletID:     info.Template.BulletID,
			BaseDamage:   info.Template.BaseDamage,
			Multiplier:   info.Template.Multiplier,
			MPCost:       info.Template.MPCost,
			SPCost:       info.Template.SPCost,
			Cooldown:     info.Template.Cooldown,
			Range:        info.Template.Range,
			ReqLevel:     info.Template.RequiredLevel,
			Kind:         info.Kind,
			CombatTarget: info.CombatTarget,
			AreaType:     info.AreaType,
			AreaSize:     info.AreaSize,
			BuffID:       info.BuffID,
			BuffIconID:   info.BuffIconID,
			BuffEffect:   info.BuffEffect,
			BuffRate:     info.BuffRate,
			BuffDuration: info.BuffDuration,
			Pet:          info.Pet,
			TurnProc:     info.TurnProc,
		})
	}
	sort.Slice(snap.Skills, func(i, j int) bool { return snap.Skills[i].ID < snap.Skills[j].ID })
	for i := range buffs {
		for _, lvl := range []int{1, 3} {
			rowCopy := buffs[i]
			spec := buildBuffSpec(&rowCopy, lvl)
			clearBuffName(spec)
			snap.Buffs = append(snap.Buffs, fix52BuffSnapshot{
				ID:    int(buffs[i].ID),
				Level: lvl,
				Spec:  spec,
			})
		}
	}
	sort.Slice(snap.Buffs, func(i, j int) bool {
		if snap.Buffs[i].ID != snap.Buffs[j].ID {
			return snap.Buffs[i].ID < snap.Buffs[j].ID
		}
		return snap.Buffs[i].Level < snap.Buffs[j].Level
	})
	return snap
}

func TestFix52CombatInvariance(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	dumpPath := filepath.Join(root, "temp", "fix52", "combat_tables.json")
	dumpRaw, err := os.ReadFile(dumpPath)
	if err != nil {
		t.Skipf("combat snapshot dump not present: %v", err)
	}
	transPath := filepath.Join(root, "scripts", "patch_item_text", "fix52_translations.json")
	transRaw, err := os.ReadFile(transPath)
	if err != nil {
		t.Skipf("fix52 translations file not present: %v", err)
	}
	var dump fix52CombatDump
	if err := json.Unmarshal(dumpRaw, &dump); err != nil {
		t.Fatalf("decode combat dump: %v", err)
	}
	var trans []fix52TranslationRow
	if err := json.Unmarshal(transRaw, &trans); err != nil {
		t.Fatalf("decode translations: %v", err)
	}

	before := buildFix52Snapshot(t, dump.Skills, dump.Buffs)
	beforeBytes, err := json.MarshalIndent(before, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "temp", "fix52", "combat_before.json"), beforeBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	skillsAfter := append([]gamedatamodels.SkillTemplate(nil), dump.Skills...)
	buffsAfter := append([]gamedatamodels.BuffTemplate(nil), dump.Buffs...)
	skillIdx := make(map[int]int, len(skillsAfter))
	for i := range skillsAfter {
		skillIdx[int(skillsAfter[i].ID)] = i
	}
	buffIdx := make(map[int]int, len(buffsAfter))
	for i := range buffsAfter {
		buffIdx[int(buffsAfter[i].ID)] = i
	}
	for _, row := range trans {
		if row.ClientOnly {
			continue
		}
		switch row.Table {
		case "skill":
			if idx, ok := skillIdx[row.ID]; ok {
				switch row.Field {
				case "description":
					skillsAfter[idx].Description = row.NewDB
				case "info":
					skillsAfter[idx].Info = row.NewDB
				}
			}
		case "buff":
			if idx, ok := buffIdx[row.ID]; ok {
				switch row.Field {
				case "name":
					buffsAfter[idx].Name = row.NewDB
				case "description":
					buffsAfter[idx].Description = row.NewDB
				}
			}
		}
	}

	after := buildFix52Snapshot(t, skillsAfter, buffsAfter)
	afterBytes, err := json.MarshalIndent(after, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "temp", "fix52", "combat_after.json"), afterBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	skillDiffs := 0
	for i := range before.Skills {
		if !reflect.DeepEqual(before.Skills[i], after.Skills[i]) {
			skillDiffs++
			jb, _ := json.Marshal(before.Skills[i])
			ja, _ := json.Marshal(after.Skills[i])
			t.Errorf("SKILL DIFF id=%d\n  BEFORE=%s\n  AFTER =%s", before.Skills[i].ID, jb, ja)
		}
	}
	buffDiffs := 0
	for i := range before.Buffs {
		if !reflect.DeepEqual(before.Buffs[i], after.Buffs[i]) {
			buffDiffs++
			jb, _ := json.Marshal(before.Buffs[i])
			ja, _ := json.Marshal(after.Buffs[i])
			t.Errorf("BUFF DIFF id=%d lvl=%d\n  BEFORE=%s\n  AFTER =%s", before.Buffs[i].ID, before.Buffs[i].Level, jb, ja)
		}
	}
	if skillDiffs == 0 && buffDiffs == 0 {
		t.Logf("COMBAT_INVARIANCE_OK skills=%d buffs=%d diffs=0", len(before.Skills), len(before.Buffs))
	}
}
