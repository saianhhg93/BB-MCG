// Tests that the GM setting moves the rare boxes only.
package dungeonrun

import "testing"

func TestRareBoxRate(t *testing.T) {
	box, other := RewardDrop{Rate: 0.5, RareBox: true}, RewardDrop{Rate: 0.5}
	if box.chance() != 0.5 {
		t.Fatal("without a setting the original rate counts")
	}
	SetRareBoxRate(func() float64 { return 0.8 })
	defer SetRareBoxRate(nil)
	if box.chance() != 0.8 || other.chance() != 0.5 {
		t.Fatalf("box %v other %v", box.chance(), other.chance())
	}
}
