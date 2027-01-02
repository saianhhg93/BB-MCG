// FIX_118 Track C (R3) tests for admin removing medal stacks over 999 in one call.
package adminhttp

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/zap"

	appmedal "mcgame-server/internal/application/medal"
	"mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
)

func TestPlayerAction_Red_RemoveMedalOver999AndExceedingStack(t *testing.T) {
	mgr := loadAdminTestMedals(t)
	repo := &medalAdminFeatureRepo{states: map[int64][]*domainfeature.CharacterFeatureState{}}
	medalSvc := appmedal.NewService(repo, mgr, zap.NewNop())
	char := &character.Character{ID: 43, AccountID: uuid.New(), Name: "MedalStack1998", Level: 150}

	tr := &medalAdminTransport{}
	conn := rtmp.NewConnection(2, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("rtmp")
	conn.SetCharacter("43")
	sessions := &medalAdminSessionProvider{conns: map[string]*rtmp.Connection{"43": conn}}

	srv := &Server{
		logger:            zap.NewNop(),
		sessionProvider:   sessions,
		characterProvider: &fakeGrantCharProvider{char: char},
		statFeatureStore:  repo,
		statRefresher:     medalAdminStatRefresher{},
		medalManager:      medalSvc,
	}

	for i := 0; i < 2; i++ {
		rec, resp := doAdminMedalAction(t, srv, `{"action":"add_medal","targetId":43,"payload":{"medalId":155,"count":999}}`)
		if rec.Code != http.StatusOK || !resp.OK {
			t.Fatalf("add_medal 999 #%d: status=%d resp=%+v", i+1, rec.Code, resp)
		}
	}
	tr.reset()

	recTooMany, respTooMany := doAdminMedalAction(t, srv, `{"action":"remove_medal","targetId":43,"payload":{"slot":1,"medalId":155,"count":1999}}`)
	if recTooMany.Code == http.StatusOK || respTooMany.OK {
		t.Fatalf("remove_medal count 1999 > 1998 must be refused, got status=%d resp=%+v", recTooMany.Code, respTooMany)
	}

	recRemAll, respRemAll := doAdminMedalAction(t, srv, `{"action":"remove_medal","targetId":43,"payload":{"slot":1,"medalId":155,"count":1998}}`)
	if recRemAll.Code != http.StatusOK || !respRemAll.OK {
		t.Fatalf("remove_medal count 1998: status=%d body=%s", recRemAll.Code, recRemAll.Body.String())
	}
	mv := tr.find("onMoveMedal")
	if len(mv) != 1 || mv[0].args[0].(map[string]interface{})["del"] != 1 {
		t.Fatalf("remove_medal 1998 onMoveMedal = %+v, want del=1", mv)
	}

	recGet, _ := doAdminMedalAction(t, srv, `{"action":"get_medals","targetId":43}`)
	var getEnv struct {
		OK   bool                   `json:"ok"`
		Data appmedal.AdminSnapshot `json:"data"`
	}
	_ = json.Unmarshal(recGet.Body.Bytes(), &getEnv)
	if len(getEnv.Data.Bag) != 0 {
		t.Fatalf("after removing 1998, bag = %+v, want empty", getEnv.Data.Bag)
	}
}
