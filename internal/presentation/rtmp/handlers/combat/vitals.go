// Changes the health of a character and of the pet that fights with it outside battle, for cells and rewards of dungeons.
package combat

import (
	"context"
	"errors"
	"strconv"

	domainpet "mcgame-server/internal/domain/pet"
)

type VitalsChange func(petID int64, hp, maxHP int) int

func (h *Handler) ChangeVitals(ctx context.Context, charID int64, change VitalsChange) error {
	return errors.Join(h.changeCharacterHP(ctx, charID, change), h.changePetHP(ctx, charID, change))
}

func (h *Handler) changeCharacterHP(ctx context.Context, charID int64, change VitalsChange) error {
	if h.itemService != nil {
		defer h.itemService.LockCharacter(charID)()
	}
	char, err := h.charService.GetByID(ctx, charID)
	if err != nil || char == nil {
		return errors.Join(errors.New("character not loaded"), err)
	}
	maxHP, _ := h.effectiveCharacterMaxVitals(ctx, char)
	hp := change(0, char.CurrentHP, maxHP)
	if hp == char.CurrentHP {
		return nil
	}
	char = char.Clone()
	char.CurrentHP = hp
	if err := h.charService.Save(ctx, char); err != nil {
		return err
	}
	if conn := h.StageCharacterConn(charID); conn != nil {
		_ = conn.SendCallback("onUPP", map[string]interface{}{"hp": hp, "currentHp": hp})
	}
	return nil
}

func (h *Handler) activePet(ctx context.Context, charID int64) (*domainpet.Pet, error) {
	if h.petService == nil {
		return nil, nil
	}
	return h.petService.GetActivePetForRecovery(ctx, charID)
}

func (h *Handler) changePetHP(ctx context.Context, charID int64, change VitalsChange) error {
	pet, err := h.activePet(ctx, charID)
	if err != nil || pet == nil {
		return err
	}
	hp := change(pet.ID, pet.CurrentHP, pet.MaxHP)
	if hp == pet.CurrentHP {
		return nil
	}
	pet.CurrentHP = hp
	if err := h.petService.Save(ctx, pet); err != nil {
		return err
	}
	if conn := h.StageCharacterConn(charID); conn != nil {
		_ = conn.SendCallback("onUpdatePet", float64(pet.ID), "currentHp", strconv.Itoa(hp))
	}
	return nil
}
