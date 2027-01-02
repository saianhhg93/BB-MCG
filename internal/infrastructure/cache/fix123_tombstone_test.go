// FIX_123 tests covering tombstones across all four cached repos, missing-row eviction (N2),
// quest re-accept serialization with saves (N3), write-behind invariants, and concurrent access.
package cache

import (
	"context"
	"errors"
	"sync"
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/domain/skill"
	pkgerrors "mcgame-server/pkg/errors"
)

func assertItemRejected(t *testing.T, repo *CachedItemRepository, phase string, id int64) {
	t.Helper()
	ctx := context.Background()
	if got, err := repo.FindByID(ctx, id); got != nil || !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("%s FindByID=%+v err=%v", phase, got, err)
	}
	if err := repo.Update(ctx, &item.Item{ID: id, CharacterID: 1, StackCount: 2}); !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("%s Update err=%v", phase, err)
	}
	if err := repo.UpdateStack(ctx, id, 2); !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("%s UpdateStack err=%v", phase, err)
	}
	if err := repo.MoveItem(ctx, id, item.SlotTypeBag, 5); !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("%s MoveItem err=%v", phase, err)
	}
	if err := repo.Delete(ctx, id); !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("%s Delete err=%v", phase, err)
	}
}

func TestFIX123_ItemTombstoneBeforeDuringAfterSaveAndOfflineRead(t *testing.T) {
	c, _, ir, _, _, _ := newFIX123CacheEnv(t)
	ctx := context.Background()
	repo := NewCachedItemRepository(c, ir)

	offline, err := repo.FindByID(ctx, 99)
	if err != nil || offline == nil || offline.CharacterID != 999 {
		t.Fatalf("offline item read broken: got=%+v err=%v", offline, err)
	}

	if err := repo.Delete(ctx, 10); err != nil {
		t.Fatal(err)
	}
	ir.mu.Lock()
	_, stillInDB := ir.rows[10]
	ir.mu.Unlock()
	if !stillInDB {
		t.Fatal("write-behind violated: DB row deleted immediately while online")
	}

	assertItemRejected(t, repo, "before-save", 10)

	seenMidSave := false
	ir.deleteHook = func(id int64) {
		seenMidSave = true
		assertItemRejected(t, repo, "during-save", id)
	}
	if err := c.SavePlayer(ctx, 1); err != nil {
		t.Fatalf("SavePlayer err=%v", err)
	}
	if !seenMidSave {
		t.Fatal("expected deleteHook to run")
	}
	assertItemRejected(t, repo, "after-save", 10)
	if c.GetPlayer(1).HasItemTombstone(10) {
		t.Fatal("expected tombstone cleared once DB confirmed delete")
	}
}

func TestFIX123_SkillTombstoneAndNoResurrection(t *testing.T) {
	c, _, _, sr, _, _ := newFIX123CacheEnv(t)
	ctx := context.Background()
	repo := NewCachedSkillRepository(c, sr)
	if err := repo.Delete(ctx, 20); err != nil {
		t.Fatal(err)
	}
	slot := 1
	cd := "2030-01-01T00:00:00Z"
	if got, err := repo.FindByID(ctx, 20); got != nil || !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("FindByID deleted skill: got=%+v err=%v", got, err)
	}
	if err := repo.Update(ctx, &skill.CharacterSkill{ID: 20, CharacterID: 1, SkillID: 2245, Level: 2}); !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("Update deleted skill err=%v", err)
	}
	if err := repo.UpdateSlot(ctx, 20, &slot); !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("UpdateSlot deleted skill err=%v", err)
	}
	if err := repo.UpdateCooldown(ctx, 20, &cd); !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("UpdateCooldown deleted skill err=%v", err)
	}
	if err := repo.Delete(ctx, 20); !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("Delete deleted skill err=%v", err)
	}
	if err := c.SavePlayer(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if c.GetPlayer(1).HasSkillTombstone(20) {
		t.Fatal("expected skill tombstone cleared after save")
	}
}

func TestFIX123_PetTombstoneAndTransferRoundTrip(t *testing.T) {
	c, _, _, _, pr, _ := newFIX123CacheEnv(t)
	ctx := context.Background()
	if _, err := c.LoadPlayer(ctx, 2); err != nil {
		t.Fatal(err)
	}
	repo := NewCachedPetRepository(c, pr)

	moved, err := repo.TransferOwner(ctx, 30, 1, 2)
	if err != nil || !moved {
		t.Fatalf("Transfer 1->2 failed: moved=%v err=%v", moved, err)
	}
	moved, err = repo.TransferOwner(ctx, 30, 2, 1)
	if err != nil || !moved {
		t.Fatalf("Transfer 2->1 failed: moved=%v err=%v", moved, err)
	}
	if got, err := repo.FindByID(ctx, 30); err != nil || got == nil || got.CharacterID != 1 {
		t.Fatalf("returned pet missing or wrong owner: got=%+v err=%v", got, err)
	}

	if err := repo.Delete(ctx, 30); err != nil {
		t.Fatal(err)
	}
	beforeTransfers := pr.transfers
	if ok, err := repo.TransferOwner(ctx, 30, 1, 2); err != nil || ok {
		t.Fatalf("deleted pet TransferOwner must return false: ok=%v err=%v", ok, err)
	}
	if pr.transfers != beforeTransfers {
		t.Fatal("deleted pet TransferOwner touched delegate DB")
	}
	if got, err := repo.FindByID(ctx, 30); got != nil || !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("FindByID deleted pet: got=%+v err=%v", got, err)
	}
	if err := repo.Save(ctx, &pet.Pet{ID: 30, CharacterID: 1, Name: "Ghost"}); !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("Save deleted pet err=%v", err)
	}
	if err := repo.UpdateFollowState(ctx, 30, true); !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("UpdateFollowState deleted pet err=%v", err)
	}
	if err := repo.Delete(ctx, 30); !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("Delete deleted pet err=%v", err)
	}
	if err := c.SavePlayer(ctx, 1); err != nil {
		t.Fatal(err)
	}
}

func TestFIX123_QuestTombstoneAndReacceptDuringSave(t *testing.T) {
	c, _, _, _, _, qr := newFIX123CacheEnv(t)
	ctx := context.Background()
	repo := NewCachedQuestRepository(c, qr)

	if err := repo.Delete(ctx, 40); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.FindByID(ctx, 40); got != nil || !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("FindByID deleted quest: got=%+v err=%v", got, err)
	}
	if got, err := repo.FindByCharacterAndQuest(ctx, 1, 7411); got != nil || !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("FindByCharacterAndQuest deleted quest: got=%+v err=%v", got, err)
	}
	if err := repo.Update(ctx, &quest.QuestProgress{ID: 40, CharacterID: 1, QuestID: 7411, Status: quest.QuestStatusActive}); !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("Update deleted quest err=%v", err)
	}
	if err := repo.Delete(ctx, 40); !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("Delete deleted quest err=%v", err)
	}

	hookStarted := make(chan struct{})
	releaseHook := make(chan struct{})
	qr.deleteHook = func(id int64) {
		close(hookStarted)
		<-releaseHook
	}
	saveDone := make(chan error, 1)
	go func() {
		saveDone <- c.SavePlayer(ctx, 1)
	}()
	<-hookStarted

	reacceptDone := make(chan error, 1)
	reaccepted := &quest.QuestProgress{CharacterID: 1, QuestID: 7411, Status: quest.QuestStatusActive}
	go func() {
		reacceptDone <- repo.Save(ctx, reaccepted)
	}()
	close(releaseHook)

	if err := <-saveDone; err != nil {
		t.Fatalf("SavePlayer err=%v", err)
	}
	if err := <-reacceptDone; err != nil {
		t.Fatalf("reaccept Save err=%v", err)
	}
	if err := c.SavePlayer(ctx, 1); err != nil {
		t.Fatalf("follow-up SavePlayer err=%v", err)
	}
	gotCache, err := repo.FindByCharacterAndQuest(ctx, 1, 7411)
	if err != nil || gotCache == nil || gotCache.Status != quest.QuestStatusActive {
		t.Fatalf("reaccepted quest missing in cache: got=%+v err=%v", gotCache, err)
	}
	gotDB, err := qr.FindByCharacterAndQuest(ctx, 1, 7411)
	if err != nil || gotDB == nil || gotDB.Status != quest.QuestStatusActive {
		t.Fatalf("reaccepted quest vanished from DB after save: got=%+v err=%v", gotDB, err)
	}
}

func TestFIX123_MissingRowsAllowEvictionWhileTransientErrorRetries(t *testing.T) {
	c, cr, ir, sr, pr, qr := newFIX123CacheEnv(t)
	ctx := context.Background()
	itemRepo := NewCachedItemRepository(c, ir)
	skillRepo := NewCachedSkillRepository(c, sr)
	petRepo := NewCachedPetRepository(c, pr)
	questRepo := NewCachedQuestRepository(c, qr)

	if err := itemRepo.Delete(ctx, 10); err != nil {
		t.Fatal(err)
	}
	if err := skillRepo.Update(ctx, &skill.CharacterSkill{ID: 20, CharacterID: 1, SkillID: 2245, Level: 2}); err != nil {
		t.Fatal(err)
	}
	if err := petRepo.Delete(ctx, 30); err != nil {
		t.Fatal(err)
	}
	if err := questRepo.Update(ctx, &quest.QuestProgress{ID: 40, CharacterID: 1, QuestID: 7411, Status: quest.QuestStatusCompleted}); err != nil {
		t.Fatal(err)
	}
	c.GetPlayer(1).SetCharacter(&character.Character{ID: 1, Name: "Missing"})

	ir.mu.Lock()
	delete(ir.rows, 10)
	ir.mu.Unlock()
	sr.mu.Lock()
	delete(sr.rows, 20)
	sr.mu.Unlock()
	pr.mu.Lock()
	delete(pr.rows, 30)
	pr.mu.Unlock()
	qr.mu.Lock()
	delete(qr.rows, 40)
	qr.mu.Unlock()
	cr.mu.Lock()
	delete(cr.characters, 1)
	cr.mu.Unlock()

	if err := c.SaveAndEvict(ctx, 1); err != nil {
		t.Fatalf("SaveAndEvict stuck on missing DB rows: %v", err)
	}
	if c.HasPlayer(1) {
		t.Fatal("expected session evicted after missing DB rows")
	}

	c2, _, ir2, _, _, _ := newFIX123CacheEnv(t)
	itemRepo2 := NewCachedItemRepository(c2, ir2)
	if err := itemRepo2.Delete(ctx, 10); err != nil {
		t.Fatal(err)
	}
	ir2.deleteErr = errors.New("connection reset")
	if err := c2.SaveAndEvict(ctx, 1); err == nil {
		t.Fatal("expected transient DB error on SaveAndEvict")
	}
	if !c2.HasPlayer(1) {
		t.Fatal("expected session retained on transient DB error")
	}
	if !c2.GetPlayer(1).HasItemTombstone(10) {
		t.Fatal("expected tombstone retained after failed delete")
	}
	if got, err := itemRepo2.FindByID(ctx, 10); got != nil || !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("tombstoned item leaked after transient delete error: got=%+v err=%v", got, err)
	}
	ir2.deleteErr = nil
	if _, err := c2.SaveAllDirty(ctx); err != nil {
		t.Fatalf("SaveAllDirty retry err=%v", err)
	}
	if c2.HasPlayer(1) {
		t.Fatal("expected pending session evicted once DB recovered")
	}
}

func TestFIX123_ConcurrentUseDeleteSaveRace(t *testing.T) {
	c, _, ir, sr, pr, qr := newFIX123CacheEnv(t)
	ctx := context.Background()
	itemRepo := NewCachedItemRepository(c, ir)
	skillRepo := NewCachedSkillRepository(c, sr)
	petRepo := NewCachedPetRepository(c, pr)
	questRepo := NewCachedQuestRepository(c, qr)

	var wg sync.WaitGroup
	wg.Add(4)
	go func() {
		defer wg.Done()
		for i := 0; i < 40; i++ {
			_, _ = itemRepo.FindByID(ctx, 10)
			_ = itemRepo.UpdateStack(ctx, 10, i+1)
			_, _ = skillRepo.FindByID(ctx, 20)
			_, _ = petRepo.FindByID(ctx, 30)
			_, _ = questRepo.FindByID(ctx, 40)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			_ = itemRepo.Delete(ctx, 10)
			_ = skillRepo.Delete(ctx, 20)
			_ = petRepo.Delete(ctx, 30)
			_ = questRepo.Delete(ctx, 40)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			_ = c.SavePlayer(ctx, 1)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 10; i++ {
			_, _ = c.SaveAllDirty(ctx)
		}
	}()
	wg.Wait()
	if err := c.SaveAndEvict(ctx, 1); err != nil {
		t.Fatalf("SaveAndEvict err=%v", err)
	}
}

func TestFIX123R1_OfflineFindByCharacterAndQuestReturnsNotFound(t *testing.T) {
	c, _, _, _, _, qr := newFIX123CacheEnv(t)
	ctx := context.Background()
	repo := NewCachedQuestRepository(c, qr)

	got, err := repo.FindByCharacterAndQuest(ctx, 999, 7411)
	if got != nil || !pkgerrors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("offline FindByCharacterAndQuest miss = (%+v, %v), want (nil, ErrNotFound)", got, err)
	}
}
