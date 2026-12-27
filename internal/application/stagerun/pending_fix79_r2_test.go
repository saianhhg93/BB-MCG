// FIX_79_R2 S2 tests ensuring FlushPending coalesces multi-bundle ledger changes by item ID.
package stagerun

import (
	"context"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
)

func TestFIX79R2_S2_FlushPendingMergesTwoSameTemplateBundles(t *testing.T) {
	ctx := context.Background()
	repo := newMemFeatureRepo()
	itemRepo := newMemItemRepo(20)
	itemSvc := makeItemSvc(itemRepo)
	store := NewStateStore(repo)

	_, err := store.Update(ctx, 101, domainfeature.FeatureNineFloor, func(st map[string]interface{}) (bool, error) {
		QueuePending(st, "nf_1", []RewardGrant{{TemplateID: 3627, Qty: 10}})
		QueuePending(st, "nf_2", []RewardGrant{{TemplateID: 3627, Qty: 10}})
		return true, nil
	})
	if err != nil {
		t.Fatalf("queue failed: %v", err)
	}

	res, err := FlushPending(ctx, store, itemSvc, 101, domainfeature.FeatureNineFloor)
	if err != nil {
		t.Fatalf("FlushPending error: %v", err)
	}
	if res.GrantedCount != 2 || res.Remaining != 0 {
		t.Fatalf("got GrantedCount=%d Remaining=%d, want 2 and 0", res.GrantedCount, res.Remaining)
	}
	if len(res.Changes.Added) != 1 {
		t.Fatalf("expected 1 Added item, got %d (%+v)", len(res.Changes.Added), res.Changes.Added)
	}
	if res.Changes.Added[0].TemplateID != 3627 || res.Changes.Added[0].StackCount != 20 {
		t.Fatalf("Added[0] = tid=%d stack=%d, want tid=3627 stack=20", res.Changes.Added[0].TemplateID, res.Changes.Added[0].StackCount)
	}
	if len(res.Changes.Stacks) != 0 {
		t.Fatalf("expected 0 Stacks changes, got %d (%+v)", len(res.Changes.Stacks), res.Changes.Stacks)
	}
	items, err := itemRepo.FindByCharacterID(ctx, 101)
	if err != nil || len(items) != 1 || items[0].TemplateID != 3627 || items[0].StackCount != 20 {
		t.Fatalf("DB items mismatch: err=%v items=%+v", err, items)
	}
}

func TestFIX79R2_S2_FlushPendingDeduplicatesExistingStackAcrossTwoBundles(t *testing.T) {
	ctx := context.Background()
	repo := newMemFeatureRepo()
	itemRepo := newMemItemRepo(20)
	itemSvc := makeItemSvc(itemRepo)
	store := NewStateStore(repo)

	err := itemRepo.Create(ctx, &domainitem.Item{
		CharacterID: 102,
		TemplateID:  3627,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  5,
	})
	if err != nil {
		t.Fatalf("seed item failed: %v", err)
	}

	_, err = store.Update(ctx, 102, domainfeature.FeatureNineFloor, func(st map[string]interface{}) (bool, error) {
		QueuePending(st, "nf_1", []RewardGrant{{TemplateID: 3627, Qty: 10}})
		QueuePending(st, "nf_2", []RewardGrant{{TemplateID: 3627, Qty: 10}})
		return true, nil
	})
	if err != nil {
		t.Fatalf("queue failed: %v", err)
	}

	res, err := FlushPending(ctx, store, itemSvc, 102, domainfeature.FeatureNineFloor)
	if err != nil {
		t.Fatalf("FlushPending error: %v", err)
	}
	if len(res.Changes.Added) != 0 {
		t.Fatalf("expected 0 Added items, got %d (%+v)", len(res.Changes.Added), res.Changes.Added)
	}
	if len(res.Changes.Stacks) != 1 {
		t.Fatalf("expected 1 Stacks change, got %d (%+v)", len(res.Changes.Stacks), res.Changes.Stacks)
	}
	ch := res.Changes.Stacks[0]
	if ch.Deleted || ch.Item == nil || ch.Item.TemplateID != 3627 || ch.Item.StackCount != 25 {
		t.Fatalf("Stacks[0] = %+v, want tid=3627 stack=25 deleted=false", ch)
	}
}
