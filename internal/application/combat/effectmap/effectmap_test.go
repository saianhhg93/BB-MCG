// FIX_74 B tests for effectmap: full 3,456 active skill TSV coverage, catalog role/loop validation,
// key spot checks (Phi Vu, Tan Tiep Thu Ho, normal attack), and malformed JSON fallback safety.
package effectmap

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"
)

type catalogEntry struct {
	File   string `json:"file"`
	Role   string `json:"role"`
	Frames int    `json:"frames"`
	Loop   bool   `json:"loop"`
}

func TestFIX74_AllActiveSkillsMatchRulesWithoutFallback(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "FIX74_active_skills.tsv"))
	if err != nil {
		t.Fatalf("open TSV: %v", err)
	}
	defer f.Close()

	counts := map[Source]int{}
	total := 0
	scanner := bufio.NewScanner(f)
	if !scanner.Scan() {
		t.Fatal("empty TSV")
	}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 6 {
			t.Fatalf("bad TSV row %q", line)
		}
		tp, err := strconv.Atoi(cols[2])
		if err != nil {
			t.Fatalf("bad type in %q: %v", line, err)
		}
		el, err := strconv.Atoi(cols[3])
		if err != nil {
			t.Fatalf("bad element in %q: %v", line, err)
		}
		tt, err := strconv.Atoi(cols[4])
		if err != nil {
			t.Fatalf("bad target_type in %q: %v", line, err)
		}
		tn, err := strconv.Atoi(cols[5])
		if err != nil {
			t.Fatalf("bad target_num in %q: %v", line, err)
		}
		total++
		_, src := ResolveWithSource(Input{
			CodeName:   cols[1],
			Type:       tp,
			Element:    el,
			TargetType: tt,
			TargetNum:  tn,
		})
		counts[src]++
		if src == SourceFallback {
			t.Errorf("skill row %s fell back to rule 4", line)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan TSV: %v", err)
	}
	if total != 3456 {
		t.Fatalf("total = %d, want 3456", total)
	}
	if counts[SourceCodeName] != 2140 || counts[SourceElement] != 7 || counts[SourceType] != 1309 || counts[SourceFallback] != 0 {
		t.Fatalf("counts = %v, want code_name=2140 element=7 type=1309 fallback=0", counts)
	}
}

func TestFIX74_EveryEffectMatchesCatalogAndRoles(t *testing.T) {
	catRaw, err := os.ReadFile(filepath.Join("testdata", "FIX75_effect_catalog.json"))
	if err != nil {
		t.Fatalf("read catalog: %v", err)
	}
	var catalog map[string]catalogEntry
	if err := json.Unmarshal(catRaw, &catalog); err != nil {
		t.Fatalf("decode catalog: %v", err)
	}
	if len(catalog) != 81 {
		t.Fatalf("catalog size = %d, want 81", len(catalog))
	}

	forbidden := map[int]bool{
		2080130000463: true,
		2080130000464: true,
		2080130000465: true,
	}

	check := func(label string, eff Effects) {
		checkCode := func(field string, code int, wantRole string, allowLoop bool) {
			if code == 0 {
				return
			}
			if forbidden[code] {
				t.Errorf("%s.%s uses forbidden code %d", label, field, code)
				return
			}
			entry, ok := catalog[strconv.Itoa(code)]
			if !ok {
				t.Errorf("%s.%s uses unknown code %d", label, field, code)
				return
			}
			if entry.Role != wantRole {
				t.Errorf("%s.%s code %d has role %q, want %q", label, field, code, entry.Role, wantRole)
			}
			if entry.Loop && !allowLoop {
				t.Errorf("%s.%s uses looping code %d (only bullets may loop)", label, field, code)
			}
		}
		checkCode("front", eff.Front, "unit", false)
		checkCode("hit", eff.Hit, "unit", false)
		checkCode("bullet", eff.Bullet, "bullet", true)
		checkCode("global", eff.Global, "stage", false)
		if eff.Global > 0 && eff.GlobalMS <= 0 {
			t.Errorf("%s has global %d without global_ms > 0", label, eff.Global)
		}
	}

	var table tableFile
	if err := json.Unmarshal(embeddedTable, &table); err != nil {
		t.Fatalf("decode embedded table: %v", err)
	}
	for cn, entry := range table.Skills {
		if len(entry.Elements) > 0 {
			for el, eff := range entry.Elements {
				check("skills."+cn+".elements."+el, eff)
			}
			continue
		}
		check("skills."+cn, Effects{
			Front:    entry.Front,
			Hit:      entry.Hit,
			Bullet:   entry.Bullet,
			Global:   entry.Global,
			GlobalMS: entry.GlobalMS,
		})
	}
	for el, entry := range table.Elements {
		check("elements."+el+".single", entry.Single)
		check("elements."+el+".area", entry.Area)
	}
	for tp, byKey := range table.Types {
		for key, eff := range byKey {
			check("types."+tp+"."+key, eff)
		}
	}
	for id, code := range table.Ticks.Buffs {
		check("ticks.buffs."+id, Effects{Hit: code})
	}
	for st, code := range table.Ticks.Status {
		check("ticks.status."+st, Effects{Hit: code})
	}
	check("ticks.default", Effects{Hit: table.Ticks.Default})
	check("catch.success", Effects{Hit: table.Catch.Success})
	check("catch.fail", Effects{Hit: table.Catch.Fail})

	knownCN := map[string]bool{}
	tsvRaw, err := os.ReadFile(filepath.Join("testdata", "FIX74_active_skills.tsv"))
	if err != nil {
		t.Fatalf("read TSV: %v", err)
	}
	for _, line := range strings.Split(string(tsvRaw), "\n")[1:] {
		cols := strings.Split(strings.TrimSpace(line), "\t")
		if len(cols) == 6 {
			knownCN[cols[1]] = true
		}
	}
	for cn := range table.Skills {
		if !knownCN[cn] {
			t.Errorf("skills.%s not found in FIX74_active_skills.tsv", cn)
		}
	}
}

func TestFIX74_SpotChecksAndMalformedJSONFallback(t *testing.T) {
	seenPairs := map[string]bool{}
	for el := 1; el <= 6; el++ {
		eff := Resolve(Input{CodeName: "SKILL114001", Type: 2, Element: el, TargetType: 4, TargetNum: 1})
		if eff.Bullet == 0 || eff.Hit == 0 {
			t.Fatalf("Phi Vu element %d missing bullet/hit: %+v", el, eff)
		}
		pair := strconv.Itoa(eff.Bullet) + ":" + strconv.Itoa(eff.Hit)
		if seenPairs[pair] {
			t.Fatalf("Phi Vu element %d duplicated pair %s", el, pair)
		}
		seenPairs[pair] = true
	}

	single := Resolve(Input{CodeName: "SKILL1000506", Type: 6, TargetType: 8, TargetNum: 1})
	if single.Global != 0 || single.GlobalMS != 0 {
		t.Fatalf("Tan Tiep Thu Ho with TargetNum=1 must strip global: %+v", single)
	}
	area := Resolve(Input{CodeName: "SKILL1000506", Type: 6, TargetType: 8, TargetNum: 10})
	if area.Global == 0 || area.GlobalMS <= 0 {
		t.Fatalf("Tan Tiep Thu Ho with TargetNum=10 must keep global: %+v", area)
	}

	normal := Resolve(Input{CodeName: "SKILL200043", Type: 1, TargetType: 4, TargetNum: 1})
	if normal.Hit != domaincombat.DefaultImpactEffectID {
		t.Fatalf("normal attack hit = %d, want %d", normal.Hit, domaincombat.DefaultImpactEffectID)
	}

	if _, err := New([]byte("{not json")); err == nil {
		t.Fatal("expected error for malformed JSON")
	}
	var empty *Resolver
	eff, src := empty.ResolveWithSource(Input{Type: 3, TargetType: 4, TargetNum: 1})
	if src != SourceFallback || eff.Hit != domaincombat.DefaultImpactEffectID {
		t.Fatalf("nil resolver damage fallback = (%+v, %s)", eff, src)
	}
	eff2, src2 := empty.ResolveWithSource(Input{Type: 5, TargetType: 8, TargetNum: 1})
	if src2 != SourceFallback || eff2 != (Effects{}) {
		t.Fatalf("nil resolver heal fallback = (%+v, %s)", eff2, src2)
	}
}
