// FIX_27 regression tests for TripleTown/Hula onSceneEnter and XCDS getXCDSData, XCDSGetRank, XCDSEndThisRound after leftNum=0, and XCDSOpenShop.
package minigame

import (
	"context"
	"sync"
	"testing"

	appminigame "mcgame-server/internal/application/minigame"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mgFix27Cmd struct {
	method string
	args   []interface{}
}

type mgFix27Transport struct {
	mu   sync.Mutex
	cmds []mgFix27Cmd
}

func (t *mgFix27Transport) WriteCommand(_ context.Context, m string, a []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, mgFix27Cmd{method: m, args: a})
	return nil
}
func (t *mgFix27Transport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *mgFix27Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *mgFix27Transport) WriteError(context.Context, int64, error) error       { return nil }
func (t *mgFix27Transport) Kind() string                                        { return "mock" }
func (t *mgFix27Transport) Close() error                                        { return nil }
func (t *mgFix27Transport) find(m string) (mgFix27Cmd, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c.method == m {
			return c, true
		}
	}
	return mgFix27Cmd{}, false
}
func (t *mgFix27Transport) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = nil
}

type mgFix27CharRepo struct{ c *domainchar.Character }

func (r *mgFix27CharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r *mgFix27CharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}
func (r *mgFix27CharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}

type mgFix27RankRepo struct {
	rows []postgres.MinigameRankRow
}

func (r *mgFix27RankRepo) UpsertRanking(_ context.Context, _ string, _ string, charID int64, charName string, classID, score int) error {
	r.rows = []postgres.MinigameRankRow{{Rank: 1, CharacterID: charID, CharName: charName, ClassID: classID, Score: score}}
	return nil
}
func (r *mgFix27RankRepo) ListRanks(context.Context, string, string, int) ([]postgres.MinigameRankRow, error) {
	return r.rows, nil
}
func (r *mgFix27RankRepo) ClaimRankAward(context.Context, string, string, int64) (bool, int, int, error) {
	return false, 0, 0, nil
}
func (r *mgFix27RankRepo) ReleaseRankAward(context.Context, string, string, int64) error { return nil }
func (r *mgFix27RankRepo) UpsertQuizTicket(context.Context, int64, int64, string, string, string, string) (int64, error) {
	return 0, nil
}
func (r *mgFix27RankRepo) ListQuizTickets(context.Context, int64, int) ([]postgres.QuizTicketRow, error) {
	return nil, nil
}

type mgFix27FeatRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *mgFix27FeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *mgFix27FeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *mgFix27FeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *mgFix27FeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states[st.FeatureKey] = st
	return nil
}
func (r *mgFix27FeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *mgFix27FeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *mgFix27FeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *mgFix27FeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func TestTripleTownHulaOnSceneEnterAndXCDSFix27(t *testing.T) {
	for _, ws := range []bool{false, true} {
		c := domainchar.NewCharacter(uuid.New(), "XCDSPlayer", 1, 0)
		c.ID = 61
		feat := &mgFix27FeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
		ranks := &mgFix27RankRepo{}
		svc := appminigame.NewService(feat, &mgFix27CharRepo{c: c}, ranks, nil, nil, zap.NewNop())
		h := NewHandler(svc, rtmp.NewSceneManager())
		tr := &mgFix27Transport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetSceneInfo(9, c.ID)
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "61", Connection: conn}

		_, _ = h.TripleTownEnter(ctx, nil)
		if _, bad := tr.find("onChangeScene"); bad {
			t.Fatalf("ws=%v TripleTownEnter must not emit onChangeScene", ws)
		}
		if _, ok := tr.find("onSceneEnter"); !ok {
			t.Fatalf("ws=%v TripleTownEnter must emit onSceneEnter", ws)
		}

		tr.reset()
		_, _ = h.HulaEntraHole(ctx, nil)
		if _, bad := tr.find("onChangeScene"); bad {
			t.Fatalf("ws=%v HulaEntraHole must not emit onChangeScene", ws)
		}
		if _, ok := tr.find("onSceneEnter"); !ok {
			t.Fatalf("ws=%v HulaEntraHole must emit onSceneEnter", ws)
		}

		tr.reset()
		rawInit, err := h.GetXCDSData(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v GetXCDSData err=%v", ws, err)
		}
		initMap := rawInit.(map[string]interface{})
		if initMap["data"] == nil {
			t.Fatalf("ws=%v expected real XCDS board data, got %#v", ws, initMap)
		}
		if _, ok := tr.find("onXCDSGetData"); !ok {
			t.Fatalf("ws=%v expected onXCDSGetData push", ws)
		}

		for i := 0; i < 15; i++ {
			_, _ = h.XCDSMoveBox(ctx, []interface{}{float64(81), float64(82)})
		}
		endRes, _ := h.XCDSEndThisRound(ctx, nil)
		endMap := endRes.(map[string]interface{})
		if endMap["point"].(int) <= 0 {
			t.Fatalf("ws=%v expected XCDSEndThisRound to grant points after leftNum=0, got %#v", ws, endMap)
		}
		dupRes, _ := h.XCDSEndThisRound(ctx, nil)
		if dupRes.(map[string]interface{})["point"] != endMap["point"] {
			t.Fatalf("ws=%v duplicate XCDSEndThisRound should not double-grant points", ws)
		}

		rankRows, _ := h.XCDSGetRank(ctx, nil)
		if len(rankRows.([]interface{})) == 0 {
			t.Fatalf("ws=%v expected real XCDS rank rows", ws)
		}
		firstRank := rankRows.([]interface{})[0].(map[string]interface{})
		if firstRank["sn"] != "XCDSPlayer" {
			t.Fatalf("ws=%v expected sn=XCDSPlayer, got %#v", ws, firstRank)
		}

		tr.reset()
		_, _ = h.XCDSOpenShop(ctx, nil)
		shopCmd, ok := tr.find("onOpenShop")
		if !ok || shopCmd.args[0] != 127 {
			t.Fatalf("ws=%v expected onOpenShop(127), got %+v", ws, shopCmd)
		}
	}
}
