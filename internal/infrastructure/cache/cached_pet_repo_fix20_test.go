// Regression tests for FIX_20.3 Pet cache isolation, offline ClearFollowing DB write, and concurrent access.
package cache

import (
	"context"
	"sync"
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/pet"
)

func TestCachedPetRepository_GetPetReturnsDeepCloneAndOfflineClearFollowingCallsDB(t *testing.T) {
	cache, charRepo, _, _, petRepo, _ := newTestPlayerCache(t)
	ctx := context.Background()

	charRepo.characters[99] = &character.Character{ID: 99, Name: "Offline"}
	petRepo.pets[10] = &pet.Pet{ID: 10, CharacterID: 99, IsFollowing: true, Property: map[string]interface{}{"skill1": 100}}

	repo := NewCachedPetRepository(cache, petRepo)
	if err := repo.ClearFollowing(ctx, 99); err != nil {
		t.Fatalf("ClearFollowing offline error: %v", err)
	}
	if petRepo.pets[10].IsFollowing {
		t.Fatalf("expected offline ClearFollowing to update delegate DB, still following")
	}

	charRepo.characters[1] = &character.Character{ID: 1, Name: "Online"}
	data, err := cache.LoadPlayer(ctx, 1)
	if err != nil {
		t.Fatalf("LoadPlayer failed: %v", err)
	}
	data.SetPet(&pet.Pet{
		ID:          20,
		CharacterID: 1,
		Property:    map[string]interface{}{"skill1": 500},
	})

	got := data.GetPet(20)
	got.Property["skill1"] = 9999
	gotAgain := data.GetPet(20)
	if gotAgain.Property["skill1"] != 500 {
		t.Fatalf("expected cloned Property isolated from caller mutation, got %v", gotAgain.Property["skill1"])
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_ = repo.UpdateFollowState(ctx, 20, idx%2 == 0)
				_ = data.GetPets()
			}
		}(i)
	}
	wg.Wait()
}
