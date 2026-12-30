// FIX_43 checks over the whole committed seed: no self reward, no loop, protected groups untouched.
package item

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"
)

func TestFix43Seed_HasNoSelfRewardAndNoCycle(t *testing.T) {
	next := make(map[int][]int)
	seen := make(map[int64]bool)
	for _, row := range giftseed.Rows(t, giftseed.AutoMatch) {
		if seen[row.ID] {
			t.Fatalf("duplicate row id %d", row.ID)
		}
		seen[row.ID] = true
		if row.Type == 29 {
			next[int(row.ItemID)] = append(next[int(row.ItemID)], int(row.AwardID))
		}
	}
	state := make(map[int]int)
	var visit func(id int) bool
	visit = func(id int) bool {
		if state[id] == 1 {
			return false
		}
		if state[id] == 2 {
			return true
		}
		state[id] = 1
		for _, to := range next[id] {
			if !visit(to) {
				return false
			}
		}
		state[id] = 2
		return true
	}
	for id := range next {
		if !visit(id) {
			t.Fatalf("box %d takes part in a loop", id)
		}
	}
}

func TestFix43Seed_LeavesProtectedBoxesAlone(t *testing.T) {
	owned := make(map[int]bool)
	for _, row := range giftseed.Rows(t, giftseed.AutoMatch) {
		owned[int(row.ItemID)] = true
	}
	if len(owned) < 2000 {
		t.Fatalf("only %d boxes parsed from the seed", len(owned))
	}
	protected := []int{
		3393, 3394, 3395, 3396, 3397, 3398, 3609, 3817, 3818, 4010, 4030, 6609, 6610, 6611, 7242,
		5842, 5843, 5844, 5845, 5846, 5847, 5848, 5849, 5850, 5885, 5886, 5889, 5890,
		3000, 3846, 3377, 4597, 6050, 3239, 749, 788, 791, 792,
		100, 128, 719, 724, 783, 1140, 5353, 5381, 5818,
	}
	for _, id := range protected {
		if owned[id] {
			t.Fatalf("box or item %d must not be rewritten", id)
		}
	}
}

func TestFix43Seed_IsRegistered(t *testing.T) {
	if !strings.Contains(giftseed.Read(t, "auto_apply_seeds.txt"), "apply "+giftseed.AutoMatch) {
		t.Fatal("the FIX_43 seed is not registered")
	}
	docs := filepath.Join("..", "..", "..", "docs", "reports")
	if _, err := os.Stat(docs); os.IsNotExist(err) {
		t.Skip("the audit reports are only on the development machine")
	}
	if _, err := os.Stat(filepath.Join(docs, "FIX_43_GIFT_BOX_AUDIT.md")); err != nil {
		t.Fatalf("audit report: %v", err)
	}
}

func TestFix43_OrdinaryItemsAreNotPaidOrChoicePackages(t *testing.T) {
	svc := NewService(newItemServiceTestRepo(), nil)
	for _, tpl := range []*models.ItemTemplateTemplate{
		{ID: 100, Type: 501, Name: "Bình máu", Description: "Hồi phục 100 HP"},
		{ID: 1323, Type: 505, Name: "Sách kỹ năng"},
		{ID: 724, Type: 500, Name: "Tiên Hoa"},
	} {
		if PackageOpenCost(tpl) != 0 || IsPackageTemplate(tpl) || svc.IsChoicePackage(tpl) {
			t.Fatalf("%s must not be handled as a package", tpl.Name)
		}
	}
}
