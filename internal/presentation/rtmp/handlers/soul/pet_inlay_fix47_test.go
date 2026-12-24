// FIX_47 contract test: a gem moved into a pet sends the slot change and the pet's new stats; a closed slot sends the
// reason instead. The calls have no responder on either client, so the pushes are all a player gets.
package soul

import (
	"context"
	"strings"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
)

type fix47Pets struct {
	pet   *domainpet.Pet
	saved int
}

func (p *fix47Pets) FindByID(context.Context, int64) (*domainpet.Pet, error) { return p.pet, nil }

func (p *fix47Pets) GetPetDetail(context.Context, int64, int64) (*domainpet.Pet, error) {
	return p.pet, nil
}

func (p *fix47Pets) Save(context.Context, *domainpet.Pet) error {
	p.saved++
	return nil
}

func TestFix47_InlayPushesSlotAndStats(t *testing.T) {
	for name, target := range map[string][]interface{}{
		"Flash": {float64(1), float64(105), float64(77)},
		"H5":    {"1", "105", "77"},
	} {
		for level, opened := range map[int]bool{79: false, 80: true, 160: true} {
			h, svc, calls := newTestHandler(t, &domainchar.Character{ID: 1})
			pets := &fix47Pets{pet: &domainpet.Pet{ID: 77, CharacterID: 1, Level: level, Property: map[string]interface{}{}}}
			svc.SetPetLookup(pets)
			h.SetPetService(pets)
			if err := svc.AddSoulToSlot(context.Background(), 1, 1, 41, 0); err != nil {
				t.Fatal(err)
			}
			if _, err := h.MoveSoul(ctxFor("1"), target); err != nil {
				t.Fatal(err)
			}
			slot, moved := findCall(*calls, "onUpdateSoulSlot")
			_, stats := findCall(*calls, "onRefreshPetProp")
			if moved != opened || stats != opened || (pets.saved == 1) != opened {
				t.Fatalf("%s level %d: calls %+v, %d saves", name, level, *calls, pets.saved)
			}
			if opened {
				if payload := slot.args[0].(map[string]any); payload["f"] != 1 || payload["type"] != 4 || payload["newSid"] != 105 {
					t.Fatalf("%s level %d: %v", name, level, payload)
				}
				continue
			}
			if note, ok := findCall(*calls, "onSystemMidMsgOrNote"); !ok || !strings.Contains(note.args[0].(string), "chưa mở") {
				t.Fatalf("%s level %d: no reason given, calls %+v", name, level, *calls)
			}
		}
	}
}
