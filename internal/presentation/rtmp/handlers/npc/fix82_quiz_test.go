// FIX_82: the council floor asks every member through the script menu of the client.
package npc_test

import (
	"strings"
	"testing"

	combatdomain "mcgame-server/internal/domain/combat"
)

func TestFix82_QuizFloorThroughTheClient(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("18,9,14,23")
	c.enterCity(1)
	for _, id := range c.ids {
		c.touch(id, 2684)
		if text, options := c.menu(id); text != "Một cộng hai?" || len(options) != 4 || strings.Contains(options[2]["func"].(string), "right") {
			t.Fatalf("question %q %v", text, options)
		}
	}
	c.pick(1, "một")
	c.end(combatdomain.SidePlayer)
	c.pick(2, "ba")
	c.pick(3, "ba")
	if c.city().Cleared {
		t.Fatal("cleared while player 1 has not answered right")
	}
	c.touch(1, 2684)
	c.pick(1, "ba")
	if !c.city().Cleared {
		t.Fatal("everyone answered right, the floor is still closed")
	}
}
