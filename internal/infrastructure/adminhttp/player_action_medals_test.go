// Unit tests for admin get_medals, add_medal, remove_medal actions (online/offline, validation, stale slot, engrave deactivation).
package adminhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/zap"

	appmedal "mcgame-server/internal/application/medal"
	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
)

type medalAdminCapturedCmd struct {
	method string
	args   []interface{}
}

type medalAdminTransport struct {
	mu   sync.Mutex
	cmds []medalAdminCapturedCmd
}

func (t *medalAdminTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, medalAdminCapturedCmd{method: method, args: args})
	return nil
}
func (t *medalAdminTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *medalAdminTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *medalAdminTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *medalAdminTransport) Kind() string                                          { return "rtmp" }
func (t *medalAdminTransport) Close() error                                          { return nil }

func (t *medalAdminTransport) find(method string) []medalAdminCapturedCmd {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []medalAdminCapturedCmd
	for _, c := range t.cmds {
		if c.method == method {
			out = append(out, c)
		}
	}
	return out
}

func (t *medalAdminTransport) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = nil
}

type medalAdminSessionProvider struct {
	conns map[string]*rtmp.Connection
}

func (p *medalAdminSessionProvider) GetOnlineSessionSnapshots() []rtmp.OnlineSessionSnapshot {
	return nil
}
func (p *medalAdminSessionProvider) GetConnectionByCharacterID(id string) *rtmp.Connection {
	return p.conns[id]
}
func (p *medalAdminSessionProvider) BroadcastToAll(string, interface{}) {}

type medalAdminFeatureRepo struct {
	mu     sync.Mutex
	states map[int64][]*domainfeature.CharacterFeatureState
}

func (r *medalAdminFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.states[charID], nil
}
func (r *medalAdminFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := r.states[st.CharacterID]
	for i, existing := range list {
		if existing.FeatureKey == st.FeatureKey {
			list[i] = st
			r.states[st.CharacterID] = list
			return nil
		}
	}
	r.states[st.CharacterID] = append(list, st)
	return nil
}
func (r *medalAdminFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *medalAdminFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *medalAdminFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *medalAdminFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *medalAdminFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type medalAdminStatRefresher struct{}

func (medalAdminStatRefresher) ApplyCharacterElementState(context.Context, *character.Character)  {}
func (medalAdminStatRefresher) ApplyCharacterMakerSetState(context.Context, *character.Character) {}
func (medalAdminStatRefresher) AggregateEquipmentStats(context.Context, int64) character.EquipmentStatBonuses {
	return character.NewEquipmentStatBonuses()
}

type medalAdminPetReader struct {
	pet *domainpet.Pet
}

func (r medalAdminPetReader) GetActivePet(context.Context, int64) (*domainpet.Pet, error) {
	return r.pet, nil
}

func loadAdminTestMedals(t *testing.T) *gamedata.Manager {
	t.Helper()
	path := filepath.Join("..", "..", "..", "docs", "database", "game_data", "TBL_MEDAL.json")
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
		t.Fatalf("unmarshal TBL_MEDAL.json: %v", err)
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
		raw, _ := json.Marshal(models.MedalTemplate{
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
		})
		rows = append(rows, raw)
	}
	mgr := gamedata.NewManager(nil, zap.NewNop())
	if err := mgr.GetCache().LoadTable(models.TableMedal, rows); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	return mgr
}

func doAdminMedalAction(t *testing.T, srv *Server, body string) (*httptest.ResponseRecorder, adminActionResponse) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/admin/players/action", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	srv.handlePlayerAction(rec, req)
	var resp adminActionResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	return rec, resp
}

func TestPlayerAction_MedalsOnlineOfflineValidationAndEngraveDeactivation(t *testing.T) {
	mgr := loadAdminTestMedals(t)
	repo := &medalAdminFeatureRepo{states: map[int64][]*domainfeature.CharacterFeatureState{}}
	medalSvc := appmedal.NewService(repo, mgr, zap.NewNop())
	char := &character.Character{ID: 42, AccountID: uuid.New(), Name: "MedalAdminTest", Level: 150}

	tr := &medalAdminTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("rtmp")
	conn.SetCharacter("42")

	sessions := &medalAdminSessionProvider{conns: map[string]*rtmp.Connection{"42": conn}}
	activePet := &domainpet.Pet{ID: 88, CharacterID: 42, Level: 100, Life: 10000, Property: map[string]interface{}{"state": 1}}
	activePet.RecalculateStats()

	srv := &Server{
		logger:            zap.NewNop(),
		sessionProvider:   sessions,
		characterProvider: &fakeGrantCharProvider{char: char},
		statFeatureStore:  repo,
		statRefresher:     medalAdminStatRefresher{},
		medalManager:      medalSvc,
		activePetReader:   medalAdminPetReader{pet: activePet},
	}

	recFS, _ := doAdminMedalAction(t, srv, `{"action":"set_feature_state","targetId":42,"payload":{"featureKey":"medal","state":{}}}`)
	if recFS.Code != http.StatusBadRequest {
		t.Fatalf("set_feature_state(medal) must remain disallowed: got %d", recFS.Code)
	}

	recBadID, _ := doAdminMedalAction(t, srv, `{"action":"add_medal","targetId":42,"payload":{"medalId":176,"count":1}}`)
	if recBadID.Code != http.StatusBadRequest {
		t.Fatalf("add_medal engrave id 176: want 400, got %d (%s)", recBadID.Code, recBadID.Body.String())
	}
	recBadPlace, _ := doAdminMedalAction(t, srv, `{"action":"add_medal","targetId":42,"payload":{"medalId":256,"count":1}}`)
	if recBadPlace.Code != http.StatusBadRequest {
		t.Fatalf("add_medal placeholder id 256: want 400, got %d", recBadPlace.Code)
	}
	recBadCount, _ := doAdminMedalAction(t, srv, `{"action":"add_medal","targetId":42,"payload":{"medalId":155,"count":1000}}`)
	if recBadCount.Code != http.StatusBadRequest {
		t.Fatalf("add_medal count 1000: want 400, got %d", recBadCount.Code)
	}

	recAddOnline, respAddOnline := doAdminMedalAction(t, srv, `{"action":"add_medal","targetId":42,"payload":{"medalId":155,"count":3}}`)
	if recAddOnline.Code != http.StatusOK || !respAddOnline.OK || respAddOnline.DeliveryMode != "live_session" {
		t.Fatalf("add_medal online: status=%d resp=%+v", recAddOnline.Code, respAddOnline)
	}
	upd := tr.find("updateMedalInBag")
	if len(upd) != 1 {
		t.Fatalf("expected 1 updateMedalInBag push, got %+v", tr.cmds)
	}
	updPayload, _ := upd[0].args[0].(map[string]interface{})
	if updPayload["i"] != 1 || updPayload["t"] != 155 || updPayload["n"] != 3 {
		t.Fatalf("updateMedalInBag payload = %+v, want {i:1 t:155 n:3}", updPayload)
	}
	tr.reset()

	recConflict, _ := doAdminMedalAction(t, srv, `{"action":"remove_medal","targetId":42,"payload":{"slot":1,"medalId":156,"count":1}}`)
	if recConflict.Code != http.StatusConflict {
		t.Fatalf("remove_medal with mismatched medalId: want 409, got %d", recConflict.Code)
	}

	recRemPart, respRemPart := doAdminMedalAction(t, srv, `{"action":"remove_medal","targetId":42,"payload":{"slot":1,"medalId":155,"count":1}}`)
	if recRemPart.Code != http.StatusOK || !respRemPart.OK {
		t.Fatalf("remove_medal partial: status=%d body=%s", recRemPart.Code, recRemPart.Body.String())
	}
	mv := tr.find("onMoveMedal")
	if len(mv) != 1 {
		t.Fatalf("partial remove expected 1 onMoveMedal, got %+v", tr.cmds)
	}
	mvPayload := mv[0].args[0].(map[string]interface{})
	baMap := mvPayload["ba"].(map[string]interface{})
	if _, hasDel := mvPayload["del"]; hasDel || baMap["1"].(map[string]interface{})["n"] != 2 {
		t.Fatalf("partial remove onMoveMedal payload = %+v", mvPayload)
	}
	tr.reset()

	_ = repo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: 42,
		FeatureKey:  domainfeature.FeatureMedal,
		State: map[string]interface{}{
			"exp": 500,
			"bag": map[string]interface{}{
				"1001": map[string]interface{}{"i": 1001, "t": 158, "n": 1},
				"1002": map[string]interface{}{"i": 1002, "t": 6, "n": 1},
				"1003": map[string]interface{}{"i": 1003, "t": 127, "n": 1},
				"1004": map[string]interface{}{"i": 1004, "t": 39, "n": 1},
				"1005": map[string]interface{}{"i": 1005, "t": 61, "n": 1},
			},
		},
	})

	recGet, _ := doAdminMedalAction(t, srv, `{"action":"get_medals","targetId":42}`)
	if recGet.Code != http.StatusOK {
		t.Fatalf("get_medals status=%d", recGet.Code)
	}
	var getEnv struct {
		OK   bool                   `json:"ok"`
		Data appmedal.AdminSnapshot `json:"data"`
	}
	_ = json.Unmarshal(recGet.Body.Bytes(), &getEnv)
	if getEnv.Data.PetEngrave == nil || getEnv.Data.PetEngrave.MedalID != 178 || len(getEnv.Data.PetEquipped) != 5 || getEnv.Data.MedalExp != 500 {
		t.Fatalf("get_medals snapshot = %+v", getEnv.Data)
	}

	recBreakSet, _ := doAdminMedalAction(t, srv, `{"action":"remove_medal","targetId":42,"payload":{"slot":1001,"medalId":158,"count":1}}`)
	if recBreakSet.Code != http.StatusOK {
		t.Fatalf("remove_medal equipped 1001: status=%d body=%s", recBreakSet.Code, recBreakSet.Body.String())
	}
	mv2 := tr.find("onMoveMedal")
	if len(mv2) != 1 {
		t.Fatalf("remove equipped expected 1 onMoveMedal, got %+v", tr.cmds)
	}
	mv2Payload := mv2[0].args[0].(map[string]interface{})
	if mv2Payload["type"] != 2 || mv2Payload["petJoinTid"] != 0 || mv2Payload["del"] != 1001 {
		t.Fatalf("remove equipped pet onMoveMedal payload = %+v, want type=2 petJoinTid=0 del=1001", mv2Payload)
	}
	if len(tr.find("onRefreshPetProp")) != 1 || len(tr.find("onInitViewProp")) != 1 || len(tr.find("onUPP")) != 1 {
		t.Fatalf("remove equipped pet expected onRefreshPetProp + onInitViewProp + onUPP, got %+v", tr.cmds)
	}
	tr.reset()

	delete(sessions.conns, "42")
	recOffAdd, respOffAdd := doAdminMedalAction(t, srv, `{"action":"add_medal","targetId":42,"payload":{"medalId":317,"count":2}}`)
	if recOffAdd.Code != http.StatusOK || respOffAdd.DeliveryMode != "database_only" {
		t.Fatalf("offline add_medal: status=%d resp=%+v", recOffAdd.Code, respOffAdd)
	}
	recOffRem, respOffRem := doAdminMedalAction(t, srv, `{"action":"remove_medal","targetId":42,"payload":{"slot":1,"medalId":317,"count":2}}`)
	if recOffRem.Code != http.StatusOK || respOffRem.DeliveryMode != "database_only" {
		t.Fatalf("offline remove_medal: status=%d resp=%+v", recOffRem.Code, respOffRem)
	}
	if len(tr.cmds) != 0 {
		t.Fatalf("offline operations must not push callbacks, got %+v", tr.cmds)
	}
}
