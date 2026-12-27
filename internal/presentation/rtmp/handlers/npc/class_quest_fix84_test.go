// FIX_84 Part A NPC handler tests: 6 clans own master and keeping other quests accessible.
package npc

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestClassQuest_SixClansOwnMaster(t *testing.T) {
	masters := []struct {
		classID int
		npcID   int
		mapID   int
	}{
		{1, 310, 12},
		{2, 312, 13},
		{3, 311, 11},
		{4, 489, 32},
		{5, 427, 39},
		{6, 639, 25},
	}
	gd := gamedata.NewManager(nil, zap.NewNop())
	var nRaws []json.RawMessage
	for _, m := range masters {
		b, _ := json.Marshal(models.NpcTemplate{ID: int64(m.npcID), Name: "Đạo Sư", Type: 11, ClassID: float64(m.classID), PosMapID: float64(m.mapID)})
		nRaws = append(nRaws, b)
	}
	_ = gd.GetCache().LoadTable(models.TableNpc, nRaws)
	qRaw, _ := json.Marshal(models.QuestTemplate{ID: 6051, Name: "Thu Thập Đặc Sản", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all"})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{qRaw})

	for _, player := range masters {
		char := domainchar.NewCharacter(uuid.New(), "ClanHero", player.classID, 0)
		char.ID = int64(100 + player.classID)
		char.Level = 50
		char.ClassID = player.classID
		charRepo := &fix66NPCCharRepo{c: char}
		qs := appquest.NewService(&fix66NPCQuestRepo{}, zap.NewNop())
		qs.SetGameDataManager(gd)
		qs.SetCharacterRepository(charRepo)
		h := &Handler{questService: qs, gameData: gd, logger: zap.NewNop()}

		for _, target := range masters {
			tr := &fix66CaptureTransport{}
			conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
			conn.SetCharacter("1")
			conn.SetSceneInfo(target.mapID, char.ID)
			conn.SetTransport(tr)
			ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}
			if !h.tryHandleClassMasterClick(ctx, char.ID, target.npcID) {
				t.Fatalf("class %d clicking master %d not handled", player.classID, target.npcID)
			}
			call, ok := tr.find("onClassQuest")
			if !ok {
				t.Fatalf("class %d clicking master %d missing onClassQuest, calls=%+v", player.classID, target.npcID, tr.calls)
			}
			payload := call.args[0].(map[string]interface{})
			wantFlag := 3
			if target.classID == player.classID {
				wantFlag = 1
			}
			if payload["flag"] != wantFlag {
				t.Fatalf("class %d clicking master %d got flag %v, want %d", player.classID, target.npcID, payload["flag"], wantFlag)
			}
		}
	}
}

func TestClassQuest_MasterKeepsOtherQuests(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	nRaw, _ := json.Marshal(models.NpcTemplate{ID: 489, Name: "Đạo Sư Thiên Khung", Type: 11, ClassID: 4, PosMapID: 32})
	_ = gd.GetCache().LoadTable(models.TableNpc, []json.RawMessage{nRaw})
	qClass, _ := json.Marshal(models.QuestTemplate{ID: 6051, Name: "Thu Thập Đặc Sản", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all"})
	qOther, _ := json.Marshal(models.QuestTemplate{ID: 1001, Name: "Nhiệm vụ khác", Type: 1, StartNPC: 489, FinishNPC: 489, MinLevel: 1, MaxLevel: 200, Gender: 2, ReqClass: "all"})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{qClass, qOther})

	char := domainchar.NewCharacter(uuid.New(), "Hero", 4, 0)
	char.ID = 77
	char.Level = 50
	char.ClassID = 4
	char.MapID = 32
	charRepo := &fix66NPCCharRepo{c: char}
	qRepo := &fix66NPCQuestRepo{}
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(gd)
	qs.SetCharacterRepository(charRepo)
	h := &Handler{questService: qs, gameData: gd, logger: zap.NewNop()}

	tr := &fix66CaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("77")
	conn.SetSceneInfo(32, 77)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "77", Connection: conn}

	h.tryHandleClassMasterClick(ctx, 77, 489)
	if _, ok := tr.find("onList"); !ok {
		t.Fatalf("expected onList when master has both class quest and other quest, calls=%+v", tr.calls)
	}

	tr.calls = nil
	qRepo.active = []*domainquest.QuestProgress{{CharacterID: 77, QuestID: 6051, Status: domainquest.QuestStatusActive, Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveCollectItem, Required: 2, Current: 0}}}}
	h.tryHandleClassMasterClick(ctx, 77, 489)
	if _, ok := tr.find("npcFuncInit"); !ok {
		t.Fatalf("expected npcFuncInit when holding active class quest and master has other quests, calls=%+v", tr.calls)
	}

	qRepo.active = nil
	featRepo := &fix84NPCMemFeatureRepo{states: make(map[int64]map[string]*domainfeature.CharacterFeatureState)}
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: 77,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"day": gametime.DayKey(now), "n": 10, "d": 0, "offer": 0},
	})
	qs.SetFeatureStateRepository(featRepo)
	qs.SetNowFunc(func() time.Time { return now })
	tr.calls = nil
	h.tryHandleClassMasterClick(ctx, 77, 489)
	if msg, ok := tr.find("onSystemMidMsg"); !ok || msg.args[0] != appquest.MsgClassQuestDailyLimit {
		t.Fatalf("expected out-of-turns onSystemMidMsg when master has other quests, calls=%+v", tr.calls)
	}
	if _, ok := tr.find("npcFuncInit"); !ok {
		t.Fatalf("expected npcFuncInit when out-of-turns and master has other quests, calls=%+v", tr.calls)
	}
}

type fix84NPCMemFeatureRepo struct {
	states map[int64]map[string]*domainfeature.CharacterFeatureState
}

func (r *fix84NPCMemFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *fix84NPCMemFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *fix84NPCMemFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states[charID] {
		out = append(out, st)
	}
	return out, nil
}
func (r *fix84NPCMemFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states[st.CharacterID] == nil {
		r.states[st.CharacterID] = make(map[string]*domainfeature.CharacterFeatureState)
	}
	r.states[st.CharacterID][st.FeatureKey] = st
	return nil
}
func (r *fix84NPCMemFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *fix84NPCMemFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *fix84NPCMemFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *fix84NPCMemFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}
