// FIX_66_R2 N6 regression tests: exercises loop completion rollback through the real
// CachedQuestRepository and PlayerCache.SavePlayer flush path against a strict DB mock
// enforcing unique (character_id, quest_id) and existing-row Update/Save semantics.
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/cache"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type r2StrictQuestDB struct {
	domainquest.Repository
	mu         sync.Mutex
	nextID     int64
	rows       map[int64]*domainquest.QuestProgress
	saveNewErr error
	deleteErr  map[int64]error
}

func newR2StrictQuestDB() *r2StrictQuestDB {
	return &r2StrictQuestDB{
		rows:      make(map[int64]*domainquest.QuestProgress),
		deleteErr: make(map[int64]error),
	}
}

func cloneQP(q *domainquest.QuestProgress) *domainquest.QuestProgress {
	if q == nil {
		return nil
	}
	cp := *q
	if q.Objectives != nil {
		cp.Objectives = append([]domainquest.Objective(nil), q.Objectives...)
	}
	return &cp
}

func (db *r2StrictQuestDB) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if qp.ID == 0 {
		if db.saveNewErr != nil {
			return db.saveNewErr
		}
		for _, existing := range db.rows {
			if existing.CharacterID == qp.CharacterID && existing.QuestID == qp.QuestID {
				return errors.New("duplicate key value violates unique constraint (character_id, quest_id)")
			}
		}
		db.nextID++
		qp.ID = db.nextID
		db.rows[qp.ID] = cloneQP(qp)
		return nil
	}
	if db.rows[qp.ID] == nil {
		return errors.New("row does not exist for Save with existing ID")
	}
	db.rows[qp.ID] = cloneQP(qp)
	return nil
}

func (db *r2StrictQuestDB) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.rows[qp.ID] == nil {
		return errors.New("row does not exist for Update")
	}
	db.rows[qp.ID] = cloneQP(qp)
	return nil
}

func (db *r2StrictQuestDB) Delete(_ context.Context, id int64) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if err := db.deleteErr[id]; err != nil {
		return err
	}
	delete(db.rows, id)
	return nil
}

func (db *r2StrictQuestDB) FindByID(_ context.Context, id int64) (*domainquest.QuestProgress, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return cloneQP(db.rows[id]), nil
}

func (db *r2StrictQuestDB) FindByCharacterAndQuest(_ context.Context, charID int64, questID int) (*domainquest.QuestProgress, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	for _, r := range db.rows {
		if r.CharacterID == charID && r.QuestID == questID {
			return cloneQP(r), nil
		}
	}
	return nil, nil
}

func (db *r2StrictQuestDB) FindActiveByCharacter(_ context.Context, charID int64) ([]*domainquest.QuestProgress, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	out := make([]*domainquest.QuestProgress, 0)
	for _, r := range db.rows {
		if r.CharacterID == charID && r.Status == domainquest.QuestStatusActive {
			out = append(out, cloneQP(r))
		}
	}
	return out, nil
}

func (db *r2StrictQuestDB) FindCompletedByCharacter(_ context.Context, _ int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}

func (db *r2StrictQuestDB) FindAllByCharacter(_ context.Context, charID int64) ([]*domainquest.QuestProgress, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	out := make([]*domainquest.QuestProgress, 0)
	for _, r := range db.rows {
		if r.CharacterID == charID {
			out = append(out, cloneQP(r))
		}
	}
	return out, nil
}

func (db *r2StrictQuestDB) hasQuest(charID int64, questID int) bool {
	db.mu.Lock()
	defer db.mu.Unlock()
	for _, r := range db.rows {
		if r.CharacterID == charID && r.QuestID == questID {
			return true
		}
	}
	return false
}

type r2NoopSkillRepo struct{ domainskill.Repository }

func (r2NoopSkillRepo) FindByCharacterID(context.Context, int64) ([]*domainskill.CharacterSkill, error) {
	return nil, nil
}

type r2NoopPetRepo struct{ domainpet.Repository }

func (r2NoopPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}

type r2CacheItemRepo struct{ *r1SeqItemRepo }

func (r r2CacheItemRepo) FindByCharacterID(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	return nil, nil
}

func setupR2CachedLoop(t *testing.T, ft int, singleChild bool) (context.Context, *Service, *cache.PlayerCache, *r2StrictQuestDB, *r1LoopRepo, *atCharRepo, *r1SeqItemRepo, int64) {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	ql, _ := json.Marshal(models.QuestLoopTemplate{ID: 4, Num: 10, Nid: 272})
	qt1, _ := json.Marshal(models.QuestTemplate{ID: 7411, Name: "L1", Type: 7, SubType: "7-4", At: 1, Gender: 2, AwardExpRe: 500})
	quests := []json.RawMessage{qt1}
	if !singleChild {
		qt2, _ := json.Marshal(models.QuestTemplate{ID: 7412, Name: "L2", Type: 7, SubType: "7-4", At: 1, Gender: 2, AwardExpRe: 500})
		quests = append(quests, qt2)
	}
	it4837, _ := json.Marshal(models.ItemTemplateTemplate{ID: 4837, Name: "Bao Ruong", StackMax: 1})
	_ = gd.GetCache().LoadTable(models.TableQuestLoop, []json.RawMessage{ql})
	_ = gd.GetCache().LoadTable(models.TableQuest, quests)
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{it4837})

	c := domainchar.NewCharacter(uuid.New(), "R2Loop", 1, 0)
	c.ID, c.Level, c.Experience, c.BagSlotNum = 1, 50, 100, 10
	cRepo := &atCharRepo{c: c}
	itemRepo := &r1SeqItemRepo{items: map[int64]*domainitem.Item{}}
	db := newR2StrictQuestDB()
	qp := domainquest.NewQuestProgress(1, 7411, []domainquest.Objective{})
	if err := db.Save(context.Background(), qp); err != nil {
		t.Fatalf("seed quest: %v", err)
	}
	lRepo := &r1LoopRepo{states: []*domainquest.LoopState{{CharacterID: 1, LoopID: 4, Ft: ft, Active: true, ActiveQuestID: 7411}}}
	pc := cache.NewPlayerCache(cRepo, r2CacheItemRepo{itemRepo}, r2NoopSkillRepo{}, r2NoopPetRepo{}, db, nil, zap.NewNop())
	ctx := context.Background()
	if _, err := pc.LoadPlayer(ctx, 1); err != nil {
		t.Fatalf("LoadPlayer: %v", err)
	}
	cachedQ := cache.NewCachedQuestRepository(pc, db)
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(cRepo)
	svc := NewService(cachedQ, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(cRepo)
	svc.SetItemService(itemSvc)
	svc.SetLoopRepository(lRepo)
	return ctx, svc, pc, db, lRepo, cRepo, itemRepo, qp.ID
}

func TestFIX66R2_N6_CachedQuestRollbackPersistsAcrossFlush(t *testing.T) {
	cases := []struct {
		name  string
		ft    int
		setup func(*r2StrictQuestDB, *r1LoopRepo)
	}{
		{"upsert_error", 4, func(_ *r2StrictQuestDB, l *r1LoopRepo) { l.upsertErr = errors.New("upsert failed") }},
		{"grant_child_error", 4, func(db *r2StrictQuestDB, _ *r1LoopRepo) { db.saveNewErr = errors.New("insert child failed") }},
		{"deactivate_error", 9, func(_ *r2StrictQuestDB, l *r1LoopRepo) { l.deactivateErr = errors.New("deactivate failed") }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, svc, pc, db, lRepo, cRepo, itemRepo, _ := setupR2CachedLoop(t, tc.ft, false)
			tc.setup(db, lRepo)
			if _, _, err := svc.CompleteQuest(ctx, 1, 7411); err == nil {
				t.Fatalf("%s: expected error", tc.name)
			}
			if err := pc.SavePlayer(ctx, 1); err != nil {
				t.Fatalf("%s: SavePlayer err=%v", tc.name, err)
			}
			if !db.hasQuest(1, 7411) {
				t.Fatalf("%s: old quest 7411 vanished from DB after PlayerCache flush", tc.name)
			}
			if len(itemRepo.items) != 0 {
				t.Fatalf("%s: expected 0 milestone items after rollback, got %d", tc.name, len(itemRepo.items))
			}
			if cRepo.c.Experience != 100 {
				t.Fatalf("%s: EXP = %d, want 100", tc.name, cRepo.c.Experience)
			}
			if !lRepo.states[0].Active || lRepo.states[0].Ft != tc.ft {
				t.Fatalf("%s: loop state not restored: %#v", tc.name, lRepo.states[0])
			}
		})
	}
}

func TestFIX66R2_N6_FinalDeleteErrorAndSingleQuestLoop(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	ql, _ := json.Marshal(models.QuestLoopTemplate{ID: 4, Num: 10, Nid: 272})
	qt1, _ := json.Marshal(models.QuestTemplate{ID: 7411, Name: "L1", Type: 7, SubType: "7-4", At: 1, Gender: 2, AwardExpRe: 500})
	qt2, _ := json.Marshal(models.QuestTemplate{ID: 7412, Name: "L2", Type: 7, SubType: "7-4", At: 1, Gender: 2, AwardExpRe: 500})
	_ = gd.GetCache().LoadTable(models.TableQuestLoop, []json.RawMessage{ql})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{qt1, qt2})

	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "R2Del", 1, 0)
	c.ID, c.Level, c.Experience, c.BagSlotNum = 1, 50, 100, 10
	cRepo := &atCharRepo{c: c}
	itemRepo := &r1SeqItemRepo{items: map[int64]*domainitem.Item{}}
	db := newR2StrictQuestDB()
	qp := domainquest.NewQuestProgress(1, 7411, []domainquest.Objective{})
	_ = db.Save(ctx, qp)
	db.deleteErr[qp.ID] = errors.New("final delete failed")
	lRepo := &r1LoopRepo{states: []*domainquest.LoopState{{CharacterID: 1, LoopID: 4, Ft: 4, Active: true, ActiveQuestID: 7411}}}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(cRepo)
	svc := NewService(db, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(cRepo)
	svc.SetItemService(itemSvc)
	svc.SetLoopRepository(lRepo)

	if _, _, err := svc.CompleteQuest(ctx, 1, 7411); err == nil {
		t.Fatal("final delete error must fail CompleteQuest")
	}
	if !db.hasQuest(1, 7411) || db.hasQuest(1, 7412) {
		t.Fatalf("expected old quest 7411 kept and child 7412 rolled back, rows=%v", db.rows)
	}
	if !lRepo.states[0].Active || lRepo.states[0].Ft != 4 || lRepo.states[0].ActiveQuestID != 7411 {
		t.Fatalf("loop state must be restored, got %#v", lRepo.states[0])
	}
	if cRepo.c.Experience != 100 {
		t.Fatalf("EXP = %d, want 100", cRepo.c.Experience)
	}

	ctx2, svc2, pc2, db2, lRepo2, _, _, oldID := setupR2CachedLoop(t, 4, true)
	if _, _, err := svc2.CompleteQuest(ctx2, 1, 7411); err != nil {
		t.Fatalf("single-quest loop failed: %v", err)
	}
	if err := pc2.SavePlayer(ctx2, 1); err != nil {
		t.Fatalf("SavePlayer single-quest loop err=%v", err)
	}
	if !db2.hasQuest(1, 7411) || lRepo2.states[0].Ft != 5 || lRepo2.states[0].ActiveQuestID != 7411 {
		t.Fatalf("single-quest loop state wrong: rows=%v loop=%#v", db2.rows, lRepo2.states[0])
	}
	row, _ := db2.FindByID(ctx2, oldID)
	if row == nil || row.QuestID != 7411 {
		t.Fatalf("expected same quest row ID %d reused, got %#v", oldID, row)
	}
}
