// Stone grants from item bags: one stone of a level, either of a given prop or a uniform draw over the props.
package petstone

import (
	"context"
	"sort"
)

func (s *Service) GrantStone(ctx context.Context, charID int64, level, propType int) (string, []interface{}, error) {
	defer s.lockCharacter(charID)()
	if s.gameData == nil {
		return "", nil, ErrStoneNotFound
	}
	ids := make([]int, 0)
	for _, tpl := range s.gameData.GetAllPetStones() {
		if tpl == nil || int(tpl.Level) != level || (propType > 0 && int(tpl.PropType) != propType) {
			continue
		}
		ids = append(ids, int(tpl.ID))
	}
	sort.Ints(ids)
	giid := s.pick(ids)
	tpl := s.gameData.GetPetStone(giid)
	if tpl == nil {
		return "", nil, ErrStoneNotFound
	}
	bag, err := s.loadBag(ctx, charID)
	if err != nil {
		return "", nil, err
	}
	bag.addStone(giid, 1, 0)
	if err := s.saveBag(ctx, charID, bag); err != nil {
		return "", nil, err
	}
	return tpl.Name, bag.toArray(), nil
}
