// FIX_44 boxes are maintained by their own seed and must stay locked for the generator.
package main

import (
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestFix44BoxesAreLocked(t *testing.T) {
	for _, id := range []int64{845, 996, 997, 1068, 1069, 1106, 1107, 1108, 1109, 1110} {
		box := &models.ItemTemplateTemplate{ID: id, Name: "Túi Quà", Description: "Mở nhận Đá Sao Xanh", Type: 550, UseType: 1}
		if d := newClassifier(smallWorld(box)).decide(box); d.preserved == "" {
			t.Fatalf("box %d can be overwritten", id)
		}
	}
	other := &models.ItemTemplateTemplate{ID: 900, Name: "Túi Quà", Description: "Mở nhận Đá Sao Xanh", Type: 550, UseType: 1}
	if d := newClassifier(smallWorld(other)).decide(other); d.preserved != "" {
		t.Fatalf("box 900 is locked: %s", d.preserved)
	}
}
