// FIX_88 Part D tests: Awakening pity adds literal 5% per miss (S31/S32),
// base rate 30% with worst roll fails 14 times and succeeds on 15th resetting awakenAdd to 0,
// and legacy non-multiple-of-5 pity (3) becomes 8 on miss.
package awaken

import (
	"context"
	"encoding/json"
	"testing"

	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestFix88D_MissAddsLiteralFiveAndTen(t *testing.T) {
	char := testChar()
	item := &fakeItemPort{count: 100, consumeOK: true}
	prog := &fakeProgress{}
	svc, featRepo := newGachaService(t, char, item, prog, fixedRoller{v: 0.99})

	r1, err := svc.Awaken(context.Background(), 1, false)
	if err != nil {
		t.Fatalf("1st Awaken: %v", err)
	}
	if r1["success"] != false || r1["awakenAdd"] != 5 {
		t.Fatalf("1st miss got success=%v awakenAdd=%v, want false / 5", r1["success"], r1["awakenAdd"])
	}
	if got := stateFromMap(featRepo.charStates[1][0].State).AwakenAdd; got != 5 {
		t.Fatalf("persisted awakenAdd after 1st miss = %d, want 5", got)
	}

	r2, err := svc.Awaken(context.Background(), 1, false)
	if err != nil {
		t.Fatalf("2nd Awaken: %v", err)
	}
	if r2["success"] != false || r2["awakenAdd"] != 10 {
		t.Fatalf("2nd miss got success=%v awakenAdd=%v, want false / 10", r2["success"], r2["awakenAdd"])
	}
	if got := stateFromMap(featRepo.charStates[1][0].State).AwakenAdd; got != 10 {
		t.Fatalf("persisted awakenAdd after 2nd miss = %d, want 10", got)
	}
}

func TestFix88D_BaseRate30WorstRollFails14TimesHitsOn15th(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	raw := []json.RawMessage{
		json.RawMessage(`{"id":2,"item_num":1,"money":100,"points":5,"rate":30,"req_level":85}`),
	}
	if err := mgr.GetCache().LoadTable(models.TableAwakening, raw); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	char := testChar()
	item := &fakeItemPort{count: 100, consumeOK: true}
	prog := &fakeProgress{}
	featRepo := &fakeFeatureRepo{charStates: map[int64][]*domainfeature.CharacterFeatureState{}}
	svc := NewService(featRepo, mgr, zap.NewNop())
	svc.SetCharacterRepository(&fakeCharRepo{char: char})
	svc.SetItemPort(item)
	svc.SetProgressionWriter(prog)
	svc.setRoller(fixedRoller{v: 0.9999999})

	for i := 1; i <= 14; i++ {
		reply, err := svc.Awaken(context.Background(), 1, false)
		if err != nil {
			t.Fatalf("attempt %d: %v", i, err)
		}
		if reply["success"] != false || reply["awakenAdd"] != 5*i {
			t.Fatalf("attempt %d got success=%v awakenAdd=%v, want false / %d", i, reply["success"], reply["awakenAdd"], 5*i)
		}
	}

	reply, err := svc.Awaken(context.Background(), 1, false)
	if err != nil {
		t.Fatalf("15th attempt: %v", err)
	}
	if reply["success"] != true || reply["awakenLevel"] != 2 || reply["awakenAdd"] != 0 {
		t.Fatalf("15th attempt got %+v, want success=true awakenLevel=2 awakenAdd=0", reply)
	}
	if got := stateFromMap(featRepo.charStates[1][0].State).AwakenAdd; got != 0 {
		t.Fatalf("persisted awakenAdd after 15th hit = %d, want 0", got)
	}
}

func TestFix88D_LegacyNonMultipleOfFivePityAddsFive(t *testing.T) {
	char := testChar()
	item := &fakeItemPort{count: 100, consumeOK: true}
	prog := &fakeProgress{}
	svc, featRepo := newGachaService(t, char, item, prog, fixedRoller{v: 0.99})

	st := defaultState()
	st.AwakenAdd = 3
	if err := svc.saveState(context.Background(), 1, st); err != nil {
		t.Fatalf("seed legacy pity: %v", err)
	}

	reply, err := svc.Awaken(context.Background(), 1, false)
	if err != nil {
		t.Fatalf("Awaken: %v", err)
	}
	if reply["success"] != false || reply["awakenAdd"] != 8 {
		t.Fatalf("got success=%v awakenAdd=%v, want false / 8", reply["success"], reply["awakenAdd"])
	}
	if got := stateFromMap(featRepo.charStates[1][0].State).AwakenAdd; got != 8 {
		t.Fatalf("persisted awakenAdd = %d, want 8", got)
	}
}
