// FIX_118 Track C2/C3 handler tests for onSystemMidMsgOrNote error notices and pet onRefreshPetProp push.
package medal

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	appmedal "mcgame-server/internal/application/medal"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type c3CharReader struct {
	level int
}

func (r c3CharReader) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return &domainchar.Character{ID: 901, Level: r.level}, nil
}

type c3ActivePetStub struct {
	pet *domainpet.Pet
}

func (s c3ActivePetStub) GetActivePet(context.Context, int64) (*domainpet.Pet, error) {
	return s.pet, nil
}

type failingFeatureRepo struct {
	medalFeatureRepo
	listErr error
}

func (f *failingFeatureRepo) ListCharacterFeatureStates(ctx context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.medalFeatureRepo.ListCharacterFeatureStates(ctx, charID)
}

func loadRealMedalMgrForHandler(t *testing.T) *gamedata.Manager {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "..", "docs", "database", "game_data", "TBL_MEDAL.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read TBL_MEDAL.json: %v", err)
	}
	var dump struct {
		Records []struct {
			ID       string `json:"id"`
			BasicTid string `json:"basicTid"`
			Clevel   string `json:"clevel"`
			Desc     string `json:"desc"`
			Exp      string `json:"exp"`
			IconCode string `json:"iconCode"`
			JoinTid  string `json:"joinTid"`
			Level    string `json:"level"`
			Name     string `json:"name"`
			Preflag  string `json:"preflag"`
			PropType string `json:"propType"`
			PropVal  string `json:"propVal"`
			Q        string `json:"q"`
			Sid      string `json:"sid"`
			UpExp    string `json:"upExp"`
		} `json:"records"`
	}
	if err := json.Unmarshal(data, &dump); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	parseF := func(s string) float64 {
		if s == "" {
			return 0
		}
		v, _ := strconv.ParseFloat(s, 64)
		return v
	}
	rows := make([]json.RawMessage, 0, len(dump.Records))
	for _, r := range dump.Records {
		id, _ := strconv.ParseInt(r.ID, 10, 64)
		tpl := models.MedalTemplate{
			ID:       id,
			BasicTid: parseF(r.BasicTid),
			Clevel:   parseF(r.Clevel),
			Desc:     r.Desc,
			Exp:      parseF(r.Exp),
			IconCode: parseF(r.IconCode),
			JoinTid:  r.JoinTid,
			Level:    parseF(r.Level),
			Name:     r.Name,
			Preflag:  parseF(r.Preflag),
			PropType: parseF(r.PropType),
			PropVal:  parseF(r.PropVal),
			Q:        parseF(r.Q),
			Sid:      parseF(r.Sid),
			UpExp:    parseF(r.UpExp),
		}
		raw, _ := json.Marshal(tpl)
		rows = append(rows, raw)
	}
	mgr := gamedata.NewManager(nil, zap.NewNop())
	if err := mgr.GetCache().LoadTable(models.TableMedal, rows); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	return mgr
}

func makeC3Handler(t *testing.T, level int, exp int, bag map[string]interface{}, listErr error) (*Handler, *rtmp.RPCContext, *medalCaptureTransport, *failingFeatureRepo) {
	t.Helper()
	mgr := loadRealMedalMgrForHandler(t)
	repo := &failingFeatureRepo{
		medalFeatureRepo: medalFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{
			domainfeature.FeatureMedal: {
				CharacterID: 901,
				FeatureKey:  domainfeature.FeatureMedal,
				State: map[string]interface{}{
					"exp": exp,
					"bag": bag,
				},
			},
		}},
		listErr: listErr,
	}
	svc := appmedal.NewService(repo, mgr, zap.NewNop())
	svc.SetCharacterReader(c3CharReader{level: level})
	h := NewHandler(svc, zap.NewNop())
	tr := &medalCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("rtmp")
	conn.SetCharacter("901")
	ctx := &rtmp.RPCContext{ConnID: 1, CharacterID: "901", Context: context.Background(), Connection: conn}
	return h, ctx, tr, repo
}

func TestFix118C3_Red_ErrorNoticesExactMessagesAndNoStateChange(t *testing.T) {
	t.Run("wrong slot sends MEDAL_P[33]", func(t *testing.T) {
		bag := map[string]interface{}{"1": map[string]interface{}{"i": 1, "t": 1, "n": 1}}
		h, ctx, tr, _ := makeC3Handler(t, 150, 0, bag, nil)
		_, _ = h.MoveMedal(ctx, []interface{}{float64(1), float64(1001)})
		notes := tr.commandsByMethod("onSystemMidMsgOrNote")
		if len(notes) != 1 || notes[0].args[0] != "Vị trí không đúng" {
			t.Fatalf("wrong slot notice = %+v, want 1x 'Vị trí không đúng'", notes)
		}
	})

	t.Run("low level on equip sends MEDAL_P[34]", func(t *testing.T) {
		bag := map[string]interface{}{"1": map[string]interface{}{"i": 1, "t": 156, "n": 1}}
		h, ctx, tr, _ := makeC3Handler(t, 80, 0, bag, nil)
		_, _ = h.MoveMedal(ctx, []interface{}{float64(1), float64(1001)})
		notes := tr.commandsByMethod("onSystemMidMsgOrNote")
		if len(notes) != 1 || notes[0].args[0] != "Cấp độ không đủ" {
			t.Fatalf("equip low level notice = %+v, want 1x 'Cấp độ không đủ'", notes)
		}
	})

	t.Run("low level on upgrade sends MEDAL_P[54]", func(t *testing.T) {
		bag := map[string]interface{}{"1": map[string]interface{}{"i": 1, "t": 155, "n": 1}}
		h, ctx, tr, _ := makeC3Handler(t, 80, 10000, bag, nil)
		_, _ = h.UpMedal(ctx, []interface{}{float64(1)})
		notes := tr.commandsByMethod("onSystemMidMsgOrNote")
		if len(notes) != 1 || notes[0].args[0] != "Cấp độ nhân vật không đủ" {
			t.Fatalf("upgrade low level notice = %+v, want 1x 'Cấp độ nhân vật không đủ'", notes)
		}
	})

	t.Run("insufficient exp sends MEDAL_P[38]", func(t *testing.T) {
		bag := map[string]interface{}{"1": map[string]interface{}{"i": 1, "t": 155, "n": 1}}
		h, ctx, tr, _ := makeC3Handler(t, 150, 0, bag, nil)
		_, _ = h.UpMedal(ctx, []interface{}{float64(1)})
		notes := tr.commandsByMethod("onSystemMidMsgOrNote")
		if len(notes) != 1 || notes[0].args[0] != "Không đủ kinh nghiệm thăng cấp" {
			t.Fatalf("insufficient exp notice = %+v, want 1x 'Không đủ kinh nghiệm thăng cấp'", notes)
		}
	})

	t.Run("max level sends MEDAL_P[35]", func(t *testing.T) {
		bag := map[string]interface{}{"1": map[string]interface{}{"i": 1, "t": 11, "n": 1}}
		h, ctx, tr, _ := makeC3Handler(t, 150, 999999, bag, nil)
		_, _ = h.UpMedal(ctx, []interface{}{float64(1)})
		notes := tr.commandsByMethod("onSystemMidMsgOrNote")
		if len(notes) != 1 || notes[0].args[0] != "Đã đạt cấp cao nhất" {
			t.Fatalf("max level notice = %+v, want 1x 'Đã đạt cấp cao nhất'", notes)
		}
	})

	t.Run("bag full sends Túi Ấn Chương đã đầy", func(t *testing.T) {
		bag := map[string]interface{}{"1001": map[string]interface{}{"i": 1001, "t": 155, "n": 1}}
		for s := 1; s <= 600; s++ {
			bag[strconv.Itoa(s)] = map[string]interface{}{"i": s, "t": 12, "n": 1}
		}
		h, ctx, tr, _ := makeC3Handler(t, 150, 0, bag, nil)
		_, _ = h.MoveMedal(ctx, []interface{}{float64(1001), float64(1)})
		notes := tr.commandsByMethod("onSystemMidMsgOrNote")
		if len(notes) != 1 || notes[0].args[0] != "Túi Ấn Chương đã đầy" {
			t.Fatalf("bag full notice = %+v, want 1x 'Túi Ấn Chương đã đầy'", notes)
		}
	})

	t.Run("internal error does not leak technical details", func(t *testing.T) {
		bag := map[string]interface{}{"1": map[string]interface{}{"i": 1, "t": 155, "n": 1}}
		h, ctx, tr, _ := makeC3Handler(t, 150, 0, bag, errors.New("pq: relation player.character_feature_states deadlock"))
		_, _ = h.MoveMedal(ctx, []interface{}{float64(1), float64(1001)})
		for _, c := range tr.cmds {
			for _, arg := range c.args {
				if s, ok := arg.(string); ok && strings.Contains(s, "pq:") {
					t.Fatalf("internal DB error leaked to client: %q", s)
				}
			}
		}
	})
}

func TestFix118C2_PetMedalOpsPushOnRefreshPetProp(t *testing.T) {
	bag := map[string]interface{}{"1": map[string]interface{}{"i": 1, "t": 155, "n": 1}}
	h, ctx, tr, _ := makeC3Handler(t, 150, 10000, bag, nil)
	pet := &domainpet.Pet{
		ID:       77,
		Level:    100,
		Life:     10000,
		Property: map[string]interface{}{"state": int(domainpet.PetStateBattle)},
	}
	pet.RecalculateStats()
	h.SetPetService(c3ActivePetStub{pet: pet})

	_, _ = h.MoveMedal(ctx, []interface{}{float64(1), float64(1001)})
	if len(tr.commandsByMethod("onRefreshPetProp")) != 1 {
		t.Fatalf("equip pet medal expected 1 onRefreshPetProp, got %+v", tr.cmds)
	}
	tr.reset()

	_, _ = h.UpMedal(ctx, []interface{}{float64(1001)})
	if len(tr.commandsByMethod("onRefreshPetProp")) != 1 || len(tr.commandsByMethod("onMoveMedal")) != 1 {
		t.Fatalf("upgrade pet equip medal expected onRefreshPetProp + onMoveMedal, got %+v", tr.cmds)
	}
	tr.reset()

	_, _ = h.MoveMedal(ctx, []interface{}{float64(1001), float64(1)})
	if len(tr.commandsByMethod("onRefreshPetProp")) != 1 {
		t.Fatalf("unequip pet medal expected 1 onRefreshPetProp, got %+v", tr.cmds)
	}
}
