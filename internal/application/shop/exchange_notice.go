// The name and kind a client prints when a credit exchange succeeds. Without them it prints "0".
package shop

func (s *shopService) exchangeNotice(itemTableType, itemID int) (string, int) {
	if s.gameDataRec == nil {
		return "", 0
	}
	if itemTableType == 19 {
		if tpl := s.gameDataRec.GetEquipment(itemID); tpl != nil {
			return tpl.Name, int(tpl.Kind)
		}
		return "", 0
	}
	if tpl := s.gameDataRec.GetItem(itemID); tpl != nil {
		return tpl.Name, int(tpl.Kind)
	}
	return "", 0
}
