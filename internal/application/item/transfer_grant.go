// Transferred item granting and slot restoration helpers that preserve exact type, color, star, enchant, durability, expiry, and stack properties.
package item

import (
	"context"
	"strconv"
	"strings"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type TransferredItemSpec struct {
	TemplateID      int
	ItemType        domainitem.ItemType
	StackCount      int
	IsBound         bool
	ColorCode       int
	HasStarLevel    bool
	StarLevel       int
	HasEnchantLevel bool
	EnchantLevel    int
	Durability      *int
	MaxDurability   *int
	Properties      map[string]interface{}
}

func (s *Service) GrantTransferredItem(ctx context.Context, charID int64, spec TransferredItemSpec) (*domainitem.Item, int, error) {
	colorCode := s.resolveItemColorCode(spec.TemplateID, spec.ItemType, spec.ColorCode)
	maxStack := s.resolveTransferredMaxStack(spec.TemplateID, spec.ItemType)
	remaining := spec.StackCount
	if remaining <= 0 {
		remaining = 1
	}

	var lastItem *domainitem.Item
	totalAdded := 0
	defer func() {
		if totalAdded > 0 && s.questService != nil {
			_, _ = s.questService.OnItemCollected(ctx, charID, spec.TemplateID, totalAdded)
		}
	}()

	if maxStack > 1 {
		var itemTpl *models.ItemTemplateTemplate
		if spec.ItemType != domainitem.ItemTypeEquipment && s.gameDataRec != nil {
			itemTpl = s.gameDataRec.GetItem(spec.TemplateID)
		}
		incomingExpiry := ResolveItemExpiryMs(&domainitem.Item{Properties: spec.Properties}, itemTpl)
		inventory, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeBag)
		if err != nil {
			return nil, totalAdded, err
		}
		for _, it := range inventory {
			if remaining <= 0 {
				break
			}
			if it.TemplateID != spec.TemplateID || it.ItemType != spec.ItemType || it.StackCount >= maxStack || it.IsBound != spec.IsBound || it.ColorCode != colorCode {
				continue
			}
			if ResolveItemExpiryMs(it, itemTpl) != incomingExpiry {
				continue
			}
			space := maxStack - it.StackCount
			addQty := remaining
			if addQty > space {
				addQty = space
			}
			it.StackCount += addQty
			if err := s.itemRepo.UpdateStack(ctx, it.ID, it.StackCount); err != nil {
				return lastItem, totalAdded, err
			}
			remaining -= addQty
			totalAdded += addQty
			lastItem = it
		}
	}

	maxBag := s.getMaxSlots(ctx, charID, domainitem.SlotTypeBag)
	for remaining > 0 {
		addQty := remaining
		if addQty > maxStack {
			addQty = maxStack
		}
		var created *domainitem.Item
		var createErr error
		for attempt := 0; attempt < 3; attempt++ {
			emptySlot, err := s.itemRepo.FindFirstEmptySlot(ctx, charID, domainitem.SlotTypeBag, maxBag)
			if err != nil {
				return lastItem, totalAdded, err
			}
			it := domainitem.NewItem(charID, spec.TemplateID, spec.ItemType, domainitem.SlotTypeBag, emptySlot)
			it.StackCount = addQty
			it.IsBound = spec.IsBound
			it.ColorCode = colorCode
			s.populateTransferredItem(it, spec)
			if err := s.itemRepo.Create(ctx, it); err != nil {
				if strings.Contains(err.Error(), "23505") || strings.Contains(err.Error(), "duplicate key") {
					s.logger.Warn("GrantTransferredItem: slot collision, retrying",
						zap.Int64("character_id", charID),
						zap.Int("slot_index", emptySlot),
						zap.Int("attempt", attempt+1))
					continue
				}
				createErr = err
				break
			}
			created = it
			createErr = nil
			break
		}
		if createErr != nil {
			return lastItem, totalAdded, createErr
		}
		if created == nil {
			return lastItem, totalAdded, pkgerrors.ErrInventoryFull
		}
		remaining -= addQty
		totalAdded += addQty
		lastItem = created
	}

	return lastItem, totalAdded, nil
}

func (s *Service) RestoreItemAtSlot(ctx context.Context, charID int64, orig *domainitem.Item) error {
	if orig == nil {
		return nil
	}
	it := domainitem.NewItem(charID, orig.TemplateID, orig.ItemType, orig.SlotType, orig.SlotIndex)
	it.StackCount = orig.StackCount
	it.IsBound = orig.IsBound
	it.ColorCode = orig.ColorCode
	spec := TransferredItemSpec{
		TemplateID:      orig.TemplateID,
		ItemType:        orig.ItemType,
		StackCount:      orig.StackCount,
		IsBound:         orig.IsBound,
		ColorCode:       orig.ColorCode,
		HasStarLevel:    true,
		StarLevel:       orig.StarLevel,
		HasEnchantLevel: true,
		EnchantLevel:    orig.EnchantLevel,
		Durability:      orig.Durability,
		MaxDurability:   orig.MaxDurability,
		Properties:      orig.Properties,
	}
	s.populateTransferredItem(it, spec)
	return s.itemRepo.Create(ctx, it)
}

func (s *Service) resolveTransferredMaxStack(templateID int, itemType domainitem.ItemType) int {
	maxStack := 1
	if s.gameDataRec != nil {
		if itemType == domainitem.ItemTypeEquipment {
			if eq := s.gameDataRec.GetEquipment(templateID); eq != nil {
				maxStack = int(eq.StackMax)
				if eq.SingleFlag > 0 {
					maxStack = 1
				}
			}
		} else if tpl := s.gameDataRec.GetItem(templateID); tpl != nil {
			maxStack = int(tpl.StackMax)
			if tpl.SingleFlag > 0 {
				maxStack = 1
			}
		}
	}
	if maxStack <= 0 {
		maxStack = 1
	}
	return maxStack
}

func (s *Service) populateTransferredItem(it *domainitem.Item, spec TransferredItemSpec) {
	var equipTpl *models.EquiptTemplateTemplate
	if spec.ItemType == domainitem.ItemTypeEquipment && s.gameDataRec != nil {
		equipTpl = s.gameDataRec.GetEquipment(spec.TemplateID)
		if equipTpl != nil {
			s.populateEquipmentProperties(it, equipTpl)
		}
	} else if s.gameDataRec != nil {
		s.populateItemProperties(it, s.gameDataRec.GetItem(spec.TemplateID))
	}
	if it.Properties == nil {
		it.Properties = make(map[string]interface{})
	}
	cleanProps, _ := domainitem.ExtractTransferMeta(spec.Properties)
	for k, v := range cleanProps {
		it.Properties[k] = v
	}
	if spec.HasStarLevel {
		it.StarLevel = spec.StarLevel
		if spec.ItemType == domainitem.ItemTypeEquipment {
			it.Properties["upgradeNum"] = it.StarLevel
		}
	}
	if spec.HasEnchantLevel {
		it.EnchantLevel = spec.EnchantLevel
	}
	if spec.Durability != nil {
		d := *spec.Durability
		it.Durability = &d
		if spec.ItemType == domainitem.ItemTypeEquipment {
			it.Properties["endureLeft"] = strconv.Itoa(*it.Durability)
		}
	}
	if spec.MaxDurability != nil {
		md := *spec.MaxDurability
		it.MaxDurability = &md
		if spec.ItemType == domainitem.ItemTypeEquipment {
			it.Properties["endureMax"] = strconv.Itoa(*it.MaxDurability)
		}
	}
	isWing := equipTpl != nil && int(equipTpl.Kind) == 13
	if spec.ItemType == domainitem.ItemTypeEquipment && !isWing && it.ColorCode > 0 {
		it.Properties["color"] = strconv.Itoa(domainitem.EquipmentDisplayColorFromColorCode(it.ColorCode))
	}
}
