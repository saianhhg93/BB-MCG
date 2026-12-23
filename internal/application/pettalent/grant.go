// Stone grants from item bags: one stone of a page and level, either of a given prop line or a uniform draw.
package pettalent

import "context"

func (s *Service) GrantStone(ctx context.Context, charID int64, page, level, propType int) (string, map[string]interface{}, error) {
	defer s.lockCharacter(charID)()
	pool := s.pagePool(page, level)
	if propType > 0 {
		for _, rec := range pool {
			if int(rec.PropType) == propType {
				pool = pool[:0:0]
				pool = append(pool, rec)
				break
			}
		}
		if len(pool) != 1 || int(pool[0].PropType) != propType {
			return "", nil, ErrTalentNotFound
		}
	}
	if len(pool) == 0 {
		return "", nil, ErrTalentNotFound
	}
	stone := pool[s.randIntn(len(pool))]

	state, err := s.loadState(ctx, charID)
	if err != nil {
		return "", nil, err
	}
	d := newDelta()
	if err := s.addStone(state, d, int(stone.ID), 1); err != nil {
		return "", nil, err
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return "", nil, err
	}
	payload := d.toMap()
	for _, cell := range payload["a"].(map[string]interface{}) {
		cell.(map[string]interface{})["nn"] = 1
	}
	return stone.Name, payload, nil
}
