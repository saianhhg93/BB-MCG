// Helper functions for auction row enrichment, item type resolution, fee calculation, and property restoration.
package auction

import (
	domainauction "mcgame-server/internal/domain/auction"
	domainitem "mcgame-server/internal/domain/item"
)

func (s *Service) enrichRow(a *domainauction.Auction) *ListedRow {
	_, meta := domainitem.ExtractTransferMeta(a.ItemProperties)
	row := &ListedRow{
		Auction:  a,
		ItemName: "",
		ItemKind: 1,
		ItemType: 28,
	}
	isWing := false
	if meta.HasItemType {
		row.IsEquipment = meta.ItemType == domainitem.ItemTypeEquipment
	}
	if s.gameData != nil {
		if meta.HasItemType {
			if row.IsEquipment {
				if eq := s.gameData.GetEquipment(a.TemplateID); eq != nil {
					row.ItemName = eq.Name
					row.ItemKind = int(eq.Kind)
					row.ItemType = int(eq.Type)
					row.ReqLevel = int(eq.ReqLevel)
					row.ColorCode = int(eq.ColorCode)
					if row.ColorCode <= 0 {
						row.ColorCode = int(eq.Color)
					}
					isWing = int(eq.Kind) == 13
				}
			} else if tpl := s.gameData.GetItem(a.TemplateID); tpl != nil {
				row.ItemName = tpl.Name
				row.ItemKind = int(tpl.Kind)
				row.ItemType = int(tpl.Type)
				row.ReqLevel = int(tpl.ReqLevel)
				row.ColorCode = int(tpl.Color)
			}
		} else if tpl := s.gameData.GetItem(a.TemplateID); tpl != nil {
			row.ItemName = tpl.Name
			row.ItemKind = int(tpl.Kind)
			row.ItemType = int(tpl.Type)
			row.ReqLevel = int(tpl.ReqLevel)
			row.ColorCode = int(tpl.Color)
		} else if eq := s.gameData.GetEquipment(a.TemplateID); eq != nil {
			row.IsEquipment = true
			row.ItemName = eq.Name
			row.ItemKind = int(eq.Kind)
			row.ItemType = int(eq.Type)
			row.ReqLevel = int(eq.ReqLevel)
			row.ColorCode = int(eq.ColorCode)
			if row.ColorCode <= 0 {
				row.ColorCode = int(eq.Color)
			}
			isWing = int(eq.Kind) == 13
		}
	}
	if meta.HasColorCode {
		row.ColorCode = meta.ColorCode
	}
	if row.IsEquipment {
		if isWing {
			wc := row.ColorCode
			if wc < 0 {
				wc = 0
			}
			if wc > 4 {
				wc = 4
			}
			row.DisplayColor = wc
		} else {
			row.DisplayColor = domainitem.EquipmentDisplayColorFromColorCode(row.ColorCode)
		}
	} else {
		row.DisplayColor = row.ColorCode
	}
	return row
}

func (s *Service) resolveItemType(templateID int) domainitem.ItemType {
	if s.gameData != nil {
		if tpl := s.gameData.GetItem(templateID); tpl != nil {
			switch int(tpl.Type) {
			case 1:
				return domainitem.ItemTypeConsumable
			case 2:
				return domainitem.ItemTypeEquipment
			case 3:
				return domainitem.ItemTypeMaterial
			case 4:
				return domainitem.ItemTypeQuest
			}
		}
		if eq := s.gameData.GetEquipment(templateID); eq != nil {
			return domainitem.ItemTypeEquipment
		}
	}
	return domainitem.ItemTypeMaterial
}

func computeListingFee(currType int, startPrice, buyoutPrice int64, durationHrs int) int64 {
	if currType == domainauction.AuctionTypeExchange {
		return int64(durationHrs) * 10
	}
	avg := (startPrice + buyoutPrice) / 2
	fee := avg / 100
	if currType == domainauction.AuctionTypeGold {
		fee = avg * 5
	}
	return fee + int64(durationHrs)*10
}

func extractRestoredProps(src map[string]interface{}) (map[string]interface{}, int) {
	if len(src) == 0 {
		return nil, 0
	}
	out := make(map[string]interface{})
	colorCode := 0
	for k, v := range src {
		if k == "wants" {
			continue
		}
		if k == "colorCode" {
			switch c := v.(type) {
			case float64:
				colorCode = int(c)
			case int:
				colorCode = c
			case int64:
				colorCode = int(c)
			}
			continue
		}
		out[k] = v
	}
	return out, colorCode
}
