// FIX_118 Part B tests: family uniqueness, inverted-ID upgrades across all class 1-6 families, and Am Hon / Tang Than isolation.
package skill

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infracache "mcgame-server/internal/infrastructure/cache"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func newFIX118FamilyService(t *testing.T, char *domainchar.Character, skills ...string) (*Service, *lifeSkillTestRepo) {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	raw := make([]json.RawMessage, 0, len(skills))
	for _, s := range skills {
		raw = append(raw, json.RawMessage(s))
	}
	if err := mgr.GetCache().LoadTable("TBL_SKILL", raw); err != nil {
		t.Fatalf("LoadTable(TBL_SKILL): %v", err)
	}
	repo := newLifeSkillTestRepo()
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetCharacterRepository(&lifeSkillTestCharacterRepo{char: char})
	return svc, repo
}

func TestFIX118_SkillBookLv1WhenLv5OwnedDoesNotDuplicate(t *testing.T) {
	char := &domainchar.Character{ID: 1, ClassID: 6, Level: 80}
	svc, repo := newFIX118FamilyService(t, char,
		`{"id":2245,"name":"Ám Hồn","code_name":"SKILL116031","level":1,"req_level":40,"req_class":"|6|","use_env":0,"kind":1}`,
		`{"id":2249,"name":"Ám Hồn","code_name":"SKILL116031","level":5,"req_level":60,"req_class":"|6|","use_env":0,"kind":1}`,
	)
	if err := repo.Create(context.Background(), &domainskill.CharacterSkill{
		CharacterID: 1,
		SkillID:     2249,
		Level:       5,
	}); err != nil {
		t.Fatal(err)
	}

	_, err := svc.LearnSkill(context.Background(), 1, 2245)
	if !pkgerrors.Is(err, pkgerrors.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists for Lv1 when Lv5 owned, got %v", err)
	}
	rows, err := repo.FindByCharacterID(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].SkillID != 2249 || rows[0].Level != 5 {
		t.Fatalf("expected single Lv5 row, got %+v", rows)
	}
}

func TestFIX118_AmHonAndTangThanDoNotInterfere(t *testing.T) {
	ctx := context.Background()
	char := &domainchar.Character{ID: 1, ClassID: 6, Level: 120}
	svc, repo := newFIX118FamilyService(t, char,
		`{"id":2245,"name":"Ám Hồn","code_name":"SKILL116031","level":1,"req_level":40,"req_class":"|6|","use_env":0,"kind":1}`,
		`{"id":2246,"name":"Ám Hồn","code_name":"SKILL116031","level":2,"req_level":45,"req_class":"|6|","use_env":0,"kind":1}`,
		`{"id":2247,"name":"Ám Hồn","code_name":"SKILL116031","level":3,"req_level":50,"req_class":"|6|","use_env":0,"kind":1}`,
		`{"id":3139,"name":"Táng Thần","code_name":"SKILL116091","level":1,"req_level":45,"req_class":"|6|","use_env":0,"kind":1}`,
		`{"id":3138,"name":"Táng Thần","code_name":"SKILL116091","level":2,"req_level":50,"req_class":"|6|","use_env":0,"kind":1}`,
		`{"id":3140,"name":"Táng Thần","code_name":"SKILL116091","level":3,"req_level":55,"req_class":"|6|","use_env":0,"kind":1}`,
	)

	if _, err := svc.LearnSkill(ctx, 1, 2245); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.LearnSkill(ctx, 1, 3139); err != nil {
		t.Fatal(err)
	}
	pos1, pos2 := 1, 2
	if err := svc.ApplySkillPosition(ctx, 1, 2245, &pos1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ApplySkillPosition(ctx, 1, 3139, &pos2); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		id  int
		pos int
	}{{2246, 1}, {3138, 2}, {2247, 1}, {3140, 2}} {
		sk, err := svc.UpgradeSkill(ctx, 1, step.id)
		if err != nil {
			t.Fatalf("UpgradeSkill(%d) err = %v", step.id, err)
		}
		p := step.pos
		if err := svc.ApplySkillPosition(ctx, 1, sk.SkillID, &p); err != nil {
			t.Fatalf("ApplySkillPosition(%d) err = %v", sk.SkillID, err)
		}
	}
	rows, err := repo.FindByCharacterID(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %+v", rows)
	}
	byID := map[int]int{}
	for _, r := range rows {
		byID[r.SkillID] = r.Level
	}
	if byID[2247] != 3 || byID[3140] != 3 {
		t.Fatalf("expected Ám Hồn Lv3 (2247) and Táng Thần Lv3 (3140), got %+v", byID)
	}
}

func parseSkillSeedRows(t *testing.T) []map[string]string {
	t.Helper()
	path := filepath.Join("..", "..", "..", "supabase", "seeds", "data_tbl_skill.sql")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	text := string(raw)
	var cols []string
	var out []map[string]string
	offset := 0
	for {
		insertRel := strings.Index(text[offset:], "INSERT INTO")
		if insertRel < 0 {
			break
		}
		insertIdx := offset + insertRel
		openCol := strings.Index(text[insertIdx:], "(")
		closeCol := strings.Index(text[insertIdx+openCol:], ")")
		if len(cols) == 0 {
			for _, c := range strings.Split(text[insertIdx+openCol+1:insertIdx+openCol+closeCol], ",") {
				cols = append(cols, strings.Trim(strings.TrimSpace(c), `"`))
			}
		}
		valRel := strings.Index(text[insertIdx+openCol+closeCol:], "VALUES")
		if valRel < 0 {
			break
		}
		bodyStart := insertIdx + openCol + closeCol + valRel + len("VALUES")
		body := text[bodyStart:]
		inStr := false
		depth := 0
		var cur strings.Builder
		var fields []string
		consumed := len(body)
		for i := 0; i < len(body); i++ {
			ch := body[i]
			if inStr {
				if ch == '\'' {
					if i+1 < len(body) && body[i+1] == '\'' {
						cur.WriteByte('\'')
						i++
						continue
					}
					inStr = false
				} else {
					cur.WriteByte(ch)
				}
				continue
			}
			if ch == '\'' {
				inStr = true
				continue
			}
			if ch == '(' {
				if depth == 0 {
					fields = nil
					cur.Reset()
				} else {
					cur.WriteByte(ch)
				}
				depth++
				continue
			}
			if ch == ')' {
				depth--
				if depth == 0 {
					fields = append(fields, strings.TrimSpace(cur.String()))
					cur.Reset()
					m := make(map[string]string, len(cols))
					for idx, col := range cols {
						if idx < len(fields) {
							m[col] = fields[idx]
						}
					}
					out = append(out, m)
				} else {
					cur.WriteByte(ch)
				}
				continue
			}
			if ch == ',' && depth == 1 {
				fields = append(fields, strings.TrimSpace(cur.String()))
				cur.Reset()
				continue
			}
			if ch == ';' && depth == 0 {
				consumed = i + 1
				break
			}
			if depth > 0 {
				cur.WriteByte(ch)
			}
		}
		offset = bodyStart + consumed
	}
	return out
}

func TestFIX118_AllClass1To6FamiliesUpgradeLv1To10FromSeed(t *testing.T) {
	rows := parseSkillSeedRows(t)
	var jsonRows []json.RawMessage
	type famKey struct {
		classID  int
		codeName string
	}
	families := map[famKey][]*models.SkillTemplate{}
	for _, m := range rows {
		id, _ := strconv.Atoi(m["id"])
		lvl, _ := strconv.Atoi(m["level"])
		useEnv, _ := strconv.Atoi(m["use_env"])
		kind, _ := strconv.Atoi(m["kind"])
		reqClass := strings.TrimSpace(m["req_class"])
		codeName := strings.TrimSpace(m["code_name"])
		if codeName == "" || useEnv != 0 || lvl <= 0 || lvl > 10 {
			continue
		}
		if reqClass == "|100|" || reqClass == "" || reqClass == "|1|2|3|4|5|6|" {
			continue
		}
		classID := 0
		for c := 1; c <= 6; c++ {
			if reqClass == "|"+strconv.Itoa(c)+"|" {
				classID = c
				break
			}
		}
		if classID == 0 {
			continue
		}
		tpl := &models.SkillTemplate{
			ID:       int64(id),
			Name:     m["name"],
			CodeName: codeName,
			Level:    float64(lvl),
			ReqLevel: 1,
			ReqClass: reqClass,
			UseEnv:   float64(useEnv),
			Kind:     float64(kind),
		}
		b, _ := json.Marshal(tpl)
		jsonRows = append(jsonRows, b)
		key := famKey{classID: classID, codeName: codeName}
		families[key] = append(families[key], tpl)
	}

	mgr := gamedata.NewManager(nil, zap.NewNop())
	if err := mgr.GetCache().LoadTable(models.TableSkill, jsonRows); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}

	tested := 0
	for key, list := range families {
		byLevel := map[int]*models.SkillTemplate{}
		for _, tpl := range list {
			lv := int(tpl.Level)
			if byLevel[lv] == nil {
				byLevel[lv] = tpl
			}
		}
		if len(byLevel) != 10 {
			continue
		}
		contiguous := true
		for lv := 1; lv <= 10; lv++ {
			if byLevel[lv] == nil {
				contiguous = false
				break
			}
		}
		if !contiguous {
			continue
		}
		levels := make([]int, 0, 10)
		for lv := 1; lv <= 10; lv++ {
			levels = append(levels, lv)
		}
		sort.Ints(levels)

		ctx := context.Background()
		char := &domainchar.Character{ID: 1, ClassID: key.classID, Level: 200, ClassRank: 9, RebirthLvl: 1}
		baseRepo := newLifeSkillTestRepo()
		cache := infracache.NewPlayerCache(nil, nil, baseRepo, nil, nil, nil, zap.NewNop())
		cachedRepo := infracache.NewCachedSkillRepository(cache, baseRepo)
		svc := NewService(cachedRepo, zap.NewNop())
		svc.SetGameDataManager(mgr)
		svc.SetCharacterRepository(&lifeSkillTestCharacterRepo{char: char})

		if _, err := svc.LearnSkill(ctx, 1, byLevel[1].GetID()); err != nil {
			t.Fatalf("family %v LearnSkill(Lv1=%d) err = %v", key, byLevel[1].GetID(), err)
		}
		for lv := 2; lv <= 10; lv++ {
			if _, err := svc.UpgradeSkill(ctx, 1, byLevel[lv].GetID()); err != nil {
				t.Fatalf("family %v UpgradeSkill(Lv%d=%d) err = %v", key, lv, byLevel[lv].GetID(), err)
			}
		}
		if err := cache.SaveAndEvict(ctx, 1); err != nil {
			t.Fatalf("family %v SaveAndEvict err = %v", key, err)
		}
		reloaded, err := cachedRepo.FindByCharacterID(ctx, 1)
		if err != nil {
			t.Fatalf("family %v reload err = %v", key, err)
		}
		if len(reloaded) != 1 || reloaded[0].Level != 10 || reloaded[0].SkillID != byLevel[10].GetID() {
			t.Fatalf("family %v after relog got %+v, want single Lv10 id=%d", key, reloaded, byLevel[10].GetID())
		}
		tested++
	}
	if tested == 0 {
		t.Fatal("expected at least one class 1-6 Lv1..10 family in seed")
	}
	t.Logf("verified %d class 1-6 skill families Lv1->Lv10", tested)
}
