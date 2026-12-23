// Index of TBL_ITEM_AWARD rows by box. The table holds more than 50.000 rows, and the choose-one panel answers
// with a line number, so the rows of a box are kept together and always in id order. Callers hold the cache lock.
package gamedata

import (
	"sort"

	"mcgame-server/internal/gamedata/models"
)

func (c *Cache) putItemAward(row *models.ItemAwardTemplate) {
	id := row.GetID()
	if old := c.itemAwards[id]; old != nil {
		c.removeItemAwardFromIndex(old)
	}
	c.itemAwards[id] = row
	boxID := int(row.ItemID)
	rows := c.itemAwardsByItem[boxID]
	at := sort.Search(len(rows), func(i int) bool { return rows[i].ID > row.ID })
	rows = append(rows, nil)
	copy(rows[at+1:], rows[at:])
	rows[at] = row
	c.itemAwardsByItem[boxID] = rows
}

func (c *Cache) removeItemAwardFromIndex(old *models.ItemAwardTemplate) {
	boxID := int(old.ItemID)
	rows := c.itemAwardsByItem[boxID]
	for i, row := range rows {
		if row == old {
			c.itemAwardsByItem[boxID] = append(rows[:i:i], rows[i+1:]...)
			return
		}
	}
}

func (c *Cache) GetItemAwardsByItemID(itemID int) []*models.ItemAwardTemplate {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append(make([]*models.ItemAwardTemplate, 0, len(c.itemAwardsByItem[itemID])), c.itemAwardsByItem[itemID]...)
}
