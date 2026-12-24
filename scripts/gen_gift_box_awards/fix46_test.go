// FIX_46 boxes are maintained by their own seed and must stay locked for the generator.
package main

import (
	"testing"

	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"
)

func TestFix46BoxesAreLocked(t *testing.T) {
	owned := make(map[int]bool)
	for _, row := range giftseed.Rows(t, giftseed.SpecificBox) {
		owned[int(row.ItemID)] = true
	}
	if len(owned) != len(fix46Boxes) {
		t.Fatalf("seed owns %d boxes, the generator locks %d", len(owned), len(fix46Boxes))
	}
	for id := range owned {
		box := &models.ItemTemplateTemplate{ID: int64(id), Name: "Túi Quà", Description: "Mở nhận Đá Sao Xanh", Type: 550, UseType: 1}
		if d := newClassifier(smallWorld(box)).decide(box); d.preserved == "" {
			t.Fatalf("box %d can be overwritten", id)
		}
	}
}
