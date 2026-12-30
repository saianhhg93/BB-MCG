// What the Flash client itself believes about every shop slot. The server compares its own slots with this list and sends only the
// differences. The list comes from the shipped client file: WRITE_SHOP_LIST=1 go test ./internal/clientdata writes it again when that file gets other slots.
package clientdata

import (
	"cmp"
	_ "embed"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const TableShopSlot = 51

type ShopSlot struct {
	ID, Sid, St, Type, ItemID, Quality, Money, Gold, Point, Amount, PType1, PNum1, Sale, Gt, R int64
}

//go:embed flash_shop_slots.txt
var flashShopSlots string

var FlashShopSlots = sync.OnceValue(func() map[int64]ShopSlot {
	slots := map[int64]ShopSlot{}
	for _, line := range strings.Split(strings.TrimSpace(flashShopSlots), "\n") {
		var s ShopSlot
		if _, err := fmt.Sscan(strings.ReplaceAll(line, "|", " "), s.fields()...); err != nil {
			panic(fmt.Sprintf("flash_shop_slots.txt: %q: %v", line, err))
		}
		slots[s.ID] = s
	}
	return slots
})

func (s *ShopSlot) fields() []any {
	return []any{&s.ID, &s.Sid, &s.St, &s.Type, &s.ItemID, &s.Quality, &s.Money, &s.Gold, &s.Point, &s.Amount, &s.PType1, &s.PNum1, &s.Sale, &s.Gt, &s.R}
}

func (f *Flash) ShopSlotList() (string, error) {
	rows := f.Rows(TableShopSlot)
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	var out strings.Builder
	for _, row := range rows {
		var cells []string
		for _, key := range strings.Fields("id sid st type itemId quality money gold point amount pType1 pNum1 sale gt r") {
			value, err := strconv.ParseFloat(cmp.Or(row.Values[key], "0"), 64)
			if err != nil {
				return "", fmt.Errorf("shop slot %d: %s=%q", row.ID, key, row.Values[key])
			}
			cells = append(cells, strconv.FormatInt(int64(math.Round(value)), 10))
		}
		out.WriteString(strings.Join(cells, "|") + "\n")
	}
	return out.String(), nil
}
