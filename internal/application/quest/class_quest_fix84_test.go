// FIX_84 Part A tests: offer persistence, daily limit, category-first rolling, Q7 exclusion, and state error safety.
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type classQuestMemFeatureRepo struct {
	states  map[int64]map[string]*domainfeature.CharacterFeatureState
	listErr error
	saveErr error
}

func newClassQuestMemFeatureRepo() *classQuestMemFeatureRepo {
	return &classQuestMemFeatureRepo{states: make(map[int64]map[string]*domainfeature.CharacterFeatureState)}
}

func (r *classQuestMemFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *classQuestMemFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *classQuestMemFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states[charID] {
		cp := make(map[string]interface{}, len(st.State))
		for k, v := range st.State {
			cp[k] = v
		}
		out = append(out, &domainfeature.CharacterFeatureState{
			CharacterID: st.CharacterID,
			FeatureKey:  st.FeatureKey,
			State:       cp,
		})
	}
	return out, nil
}
func (r *classQuestMemFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	if r.states[st.CharacterID] == nil {
		r.states[st.CharacterID] = make(map[string]*domainfeature.CharacterFeatureState)
	}
	cp := make(map[string]interface{}, len(st.State))
	for k, v := range st.State {
		cp[k] = v
	}
	r.states[st.CharacterID][st.FeatureKey] = &domainfeature.CharacterFeatureState{
		CharacterID: st.CharacterID,
		FeatureKey:  st.FeatureKey,
		State:       cp,
	}
	return nil
}
func (r *classQuestMemFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *classQuestMemFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *classQuestMemFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *classQuestMemFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func newClassQuestSixClanGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	gm := gamedata.NewManager(nil, zap.NewNop())
	masters := []models.NpcTemplate{
		{ID: 310, Name: "Đạo Sư Bàn Địa", Type: 11, ClassID: 1, PosMapID: 12},
		{ID: 312, Name: "Đạo Sư Liêu Vân", Type: 11, ClassID: 2, PosMapID: 13},
		{ID: 311, Name: "Đạo Sư Linh Vũ", Type: 11, ClassID: 3, PosMapID: 11},
		{ID: 489, Name: "Đạo Sư Thiên Khung", Type: 11, ClassID: 4, PosMapID: 32},
		{ID: 427, Name: "Đạo Sư Huyền Lâm", Type: 11, ClassID: 5, PosMapID: 39},
		{ID: 639, Name: "Đạo Sư Lưu Hỏa", Type: 11, ClassID: 6, PosMapID: 25},
		{ID: 231, Name: "NPC Thăm Hỏi", Type: 1, PosMapID: 3},
	}
	var nRaws []json.RawMessage
	for _, n := range masters {
		b, _ := json.Marshal(n)
		nRaws = append(nRaws, b)
	}
	if err := gm.GetCache().LoadTable(models.TableNpc, nRaws); err != nil {
		t.Fatalf("load npc: %v", err)
	}
	qList := []models.QuestTemplate{
		{ID: 6001, Name: "Thăm Hỏi", Type: 3, StartNPC: -1, FinishNPC: 231, MinLevel: 20, MaxLevel: 49, Gender: 2, ReqClass: "all", MoneyType: 1},
		{ID: 6051, Name: "Thu Thập Đặc Sản", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1},
		{ID: 6101, Name: "Tìm Vật Tư", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 30, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1},
		{ID: 6139, Name: "Hải Sản Xào", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 30, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1},
		{ID: 6401, Name: "Bắt Pet", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2},
		{ID: 6550, Name: "Bắt Pet 200", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 200, MaxLevel: 200, Gender: 2, ReqClass: "all", MoneyType: 2},
		{ID: 6701, Name: "Tuần Tra Gia Tộc", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2},
		{ID: 6801, Name: "Truy Bắt Phản Đồ", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 80, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2},
	}
	for id := 6174; id <= 6184; id++ {
		qList = append(qList, models.QuestTemplate{ID: int64(id), Name: "Excluded", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 30, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1})
	}
	var qRaws []json.RawMessage
	for _, q := range qList {
		b, _ := json.Marshal(q)
		qRaws = append(qRaws, b)
	}
	if err := gm.GetCache().LoadTable(models.TableQuest, qRaws); err != nil {
		t.Fatalf("load quest: %v", err)
	}
	return gm
}

func TestClassQuest_OfferKept(t *testing.T) {
	gm := newClassQuestSixClanGameData(t)
	char := &domainchar.Character{ID: 1, Level: 100, ClassID: 4, Gender: 0, MapID: 32}
	charRepo := &questTestCharacterRepo{char: char}
	questRepo := newQuestTestQuestRepo()
	featRepo := newClassQuestMemFeatureRepo()
	svc := NewService(questRepo, zap.NewNop())
	svc.SetGameDataManager(gm)
	svc.SetCharacterRepository(charRepo)
	svc.SetFeatureStateRepository(featRepo)
	r := rand.New(rand.NewSource(42))
	svc.SetRNGFunc(r.Intn)

	first, err := svc.OfferClassQuest(context.Background(), char.ID)
	if err != nil || first.Flag != 1 || first.QuestID <= 0 {
		t.Fatalf("first offer failed: %+v err=%v", first, err)
	}
	if data, ok := first.QuestRow["data"].(map[string]interface{}); ok {
		if first.QuestID != 6001 && data["finishNpc"] != float64(-1) {
			t.Fatalf("expected finishNpc=-1 in client DTO (Q5), got %#v", data["finishNpc"])
		}
	}
	for i := 0; i < 4; i++ {
		again, err := svc.OfferClassQuest(context.Background(), char.ID)
		if err != nil || again.Flag != 1 || again.QuestID != first.QuestID {
			t.Fatalf("offer %d changed from %d to %+v (err=%v)", i+2, first.QuestID, again, err)
		}
	}
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(context.Background(), char.ID, first.QuestID, nil); err != nil {
		t.Fatalf("accept offered quest %d failed: %v", first.QuestID, err)
	}
	after, err := svc.OfferClassQuest(context.Background(), char.ID)
	if err != nil || after.Flag != 2 {
		t.Fatalf("expected flag 2 while holding active class quest, got %+v err=%v", after, err)
	}
}

func TestClassQuest_DailyLimit(t *testing.T) {
	gm := newClassQuestSixClanGameData(t)
	char := &domainchar.Character{ID: 2, Level: 100, ClassID: 1, Gender: 0, MapID: 12}
	charRepo := &questTestCharacterRepo{char: char}
	questRepo := newQuestTestQuestRepo()
	featRepo := newClassQuestMemFeatureRepo()
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	svc := NewService(questRepo, zap.NewNop())
	svc.SetGameDataManager(gm)
	svc.SetCharacterRepository(charRepo)
	svc.SetFeatureStateRepository(featRepo)
	svc.SetNowFunc(func() time.Time { return now })

	for i := 0; i < ClassQuestDailyLimit; i++ {
		offer, err := svc.OfferClassQuest(context.Background(), char.ID)
		if err != nil || offer.Flag != 1 {
			t.Fatalf("turn %d offer failed: %+v err=%v", i+1, offer, err)
		}
		if _, _, _, err := svc.AcceptQuestWithFeeInfo(context.Background(), char.ID, offer.QuestID, nil); err != nil {
			t.Fatalf("turn %d accept failed: %v", i+1, err)
		}
		if err := svc.AbandonQuest(context.Background(), char.ID, offer.QuestID); err != nil {
			t.Fatalf("turn %d abandon failed: %v", i+1, err)
		}
	}

	eleventh, err := svc.OfferClassQuest(context.Background(), char.ID)
	if err != nil || eleventh.Flag != 3 || !eleventh.OutOfTurns {
		t.Fatalf("11th turn expected flag 3 OutOfTurns=true, got %+v err=%v", eleventh, err)
	}

	now = now.Add(24 * time.Hour)
	nextDay, err := svc.OfferClassQuest(context.Background(), char.ID)
	if err != nil || nextDay.Flag != 1 {
		t.Fatalf("next day expected flag 1, got %+v err=%v", nextDay, err)
	}
}

func TestClassQuest_CategoryFirst(t *testing.T) {
	gm := newClassQuestSixClanGameData(t)
	char := &domainchar.Character{ID: 3, Level: 100, ClassID: 2, Gender: 0, MapID: 13}
	charRepo := &questTestCharacterRepo{char: char}
	questRepo := newQuestTestQuestRepo()
	featRepo := newClassQuestMemFeatureRepo()
	svc := NewService(questRepo, zap.NewNop())
	svc.SetGameDataManager(gm)
	svc.SetCharacterRepository(charRepo)
	svc.SetFeatureStateRepository(featRepo)
	r := rand.New(rand.NewSource(12345))
	svc.SetRNGFunc(r.Intn)

	counts := make(map[ClassQuestCategory]int)
	for i := 0; i < 500; i++ {
		featRepo.states = make(map[int64]map[string]*domainfeature.CharacterFeatureState)
		offer, err := svc.OfferClassQuest(context.Background(), char.ID)
		if err != nil || offer.Flag != 1 {
			t.Fatalf("iter %d offer failed: %+v err=%v", i, offer, err)
		}
		if IsClassQuestExcluded(offer.QuestID) {
			t.Fatalf("rolled excluded Q7 quest %d", offer.QuestID)
		}
		cat, ok := ClassQuestCategoryOf(offer.QuestID)
		if !ok {
			t.Fatalf("unknown category for quest %d", offer.QuestID)
		}
		counts[cat]++
	}
	for _, cat := range []ClassQuestCategory{ClassQuestCatHerb, ClassQuestCatSupply, ClassQuestCatPet, ClassQuestCatPatrol, ClassQuestCatTraitor} {
		if counts[cat] < 60 || counts[cat] > 140 {
			t.Fatalf("category %d distribution skewed out of [60,140]: %v", cat, counts)
		}
	}
}

func TestClassQuest_StateErrorKeepsState(t *testing.T) {
	gm := newClassQuestSixClanGameData(t)
	char := &domainchar.Character{ID: 4, Level: 100, ClassID: 3, Gender: 0, MapID: 11}
	charRepo := &questTestCharacterRepo{char: char}
	questRepo := newQuestTestQuestRepo()
	featRepo := newClassQuestMemFeatureRepo()
	svc := NewService(questRepo, zap.NewNop())
	svc.SetGameDataManager(gm)
	svc.SetCharacterRepository(charRepo)
	svc.SetFeatureStateRepository(featRepo)

	_ = featRepo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: char.ID,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"day": "2026-12-27", "n": 5, "d": 3, "offer": 6051},
	})
	featRepo.listErr = errors.New("db down")
	if _, err := svc.OfferClassQuest(context.Background(), char.ID); err == nil {
		t.Fatalf("expected OfferClassQuest to fail on read error")
	}
	featRepo.listErr = nil
	row := featRepo.states[char.ID][domainfeature.FeatureClassQuest]
	if row == nil || row.State["n"] != 5 || row.State["d"] != 3 {
		t.Fatalf("state was modified after read error: %+v", row)
	}

	featRepo.states[char.ID][domainfeature.FeatureClassQuest] = &domainfeature.CharacterFeatureState{
		CharacterID: char.ID,
		FeatureKey:  domainfeature.FeatureClassQuest,
		State:       map[string]interface{}{"n": "not-an-int"},
	}
	if _, err := svc.OfferClassQuest(context.Background(), char.ID); err == nil {
		t.Fatalf("expected OfferClassQuest to reject malformed JSON state")
	}
}
