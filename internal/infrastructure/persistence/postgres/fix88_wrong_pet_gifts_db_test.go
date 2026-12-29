// FIX_88 Part A real-DB guard: verifies wrong pet gift awards are fixed/removed,
// Platinum Egg 6983 has 7 guaranteed item rows, shop slot 2000745 is disabled, and creature 2074 is "Ma Nhãn".
package postgres

import (
	"context"
	"reflect"
	"testing"
)

func TestFix88A_RealDB_WrongPetAwardsCleanedAndShopDisabled(t *testing.T) {
	pool := openFix80ATestPool(t)
	ctx := context.Background()

	var badUseLv int
	err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM data.data_tbl_item_award a
		JOIN data.data_tbl_creature c ON c.id = a.award_id
		WHERE a.type = 12 AND (c.use_lv = 0 OR a.award_id IN (496, 531))`).Scan(&badUseLv)
	if err != nil {
		t.Fatalf("query bad use_lv/496/531: %v", err)
	}
	if badUseLv != 0 {
		t.Errorf("found %d type=12 awards pointing to use_lv=0 or 496/531, want 0", badUseLv)
	}

	var count797 int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM data.data_tbl_item_award WHERE award_id = 797`).Scan(&count797)
	if err != nil {
		t.Fatalf("query award_id=797: %v", err)
	}
	if count797 != 0 {
		t.Errorf("found %d award rows pointing to 797, want 0", count797)
	}

	checkSinglePet := func(itemID, wantAward, wantQuality int) {
		rows, qErr := pool.Query(ctx, `
			SELECT award_id::int, type::int, quality::int
			FROM data.data_tbl_item_award
			WHERE item_id = $1`, itemID)
		if qErr != nil {
			t.Fatalf("query item %d: %v", itemID, qErr)
		}
		defer rows.Close()
		n := 0
		for rows.Next() {
			n++
			var awardID, awardType, quality int
			if sErr := rows.Scan(&awardID, &awardType, &quality); sErr != nil {
				t.Fatalf("scan item %d: %v", itemID, sErr)
			}
			if awardType != 12 || awardID != wantAward || (wantQuality > 0 && quality != wantQuality) {
				t.Errorf("item %d got (type=%d award=%d quality=%d), want (12 %d %d)", itemID, awardType, awardID, quality, wantAward, wantQuality)
			}
		}
		if n != 1 {
			t.Errorf("item %d has %d award rows, want 1", itemID, n)
		}
	}
	checkSinglePet(1169, 367, 15)
	checkSinglePet(1444, 32, 19)
	checkSinglePet(1178, 367, 0)
	checkSinglePet(1806, 367, 0)

	var eggPets int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM data.data_tbl_item_award WHERE item_id = 6983 AND type = 12`).Scan(&eggPets); err != nil {
		t.Fatalf("query 6983 pets: %v", err)
	}
	if eggPets != 0 {
		t.Errorf("item 6983 still has %d type=12 rows, want 0", eggPets)
	}

	wantEgg := map[int]int{2335: 26, 4162: 1, 3836: 1, 4595: 2, 6769: 16, 653: 4, 6883: 1}
	gotEgg := make(map[int]int)
	eggRows, err := pool.Query(ctx, `
		SELECT id, award_id::int, type::int, count::int, coalesce(payload->>'guaranteed', '')
		FROM data.data_tbl_item_award
		WHERE item_id = 6983
		ORDER BY id`)
	if err != nil {
		t.Fatalf("query 6983 items: %v", err)
	}
	defer eggRows.Close()
	for eggRows.Next() {
		var id, awardID, awardType, count int
		var guaranteed string
		if sErr := eggRows.Scan(&id, &awardID, &awardType, &count, &guaranteed); sErr != nil {
			t.Fatalf("scan 6983 row: %v", sErr)
		}
		if id < 357001 || id > 357007 || awardType != 29 || guaranteed != "true" {
			t.Errorf("6983 row %d: type=%d guaranteed=%q unexpected", id, awardType, guaranteed)
		}
		gotEgg[awardID] += count
	}
	if !reflect.DeepEqual(gotEgg, wantEgg) {
		t.Errorf("6983 items = %v, want %v", gotEgg, wantEgg)
	}

	var slotItemID int
	var slotEnabled bool
	err = pool.QueryRow(ctx, `SELECT item_id::int, is_enabled FROM data.data_tbl_shop_slot WHERE id = 2000745`).Scan(&slotItemID, &slotEnabled)
	if err != nil {
		t.Fatalf("query shop slot 2000745: %v", err)
	}
	if slotItemID != 1540 || slotEnabled {
		t.Errorf("slot 2000745: item_id=%d is_enabled=%v, want 1540/false", slotItemID, slotEnabled)
	}

	var name2074 string
	if err := pool.QueryRow(ctx, `SELECT name FROM data.data_tbl_creature WHERE id = 2074`).Scan(&name2074); err != nil {
		t.Fatalf("query creature 2074: %v", err)
	}
	if name2074 != "Ma Nhãn" {
		t.Errorf("creature 2074 name = %q, want %q", name2074, "Ma Nhãn")
	}

	var badNames int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM data.data_tbl_creature WHERE name LIKE '%?%'`).Scan(&badNames); err != nil {
		t.Fatalf("query bad creature names: %v", err)
	}
	if badNames != 0 {
		t.Errorf("found %d creatures with '?' in name, want 0", badNames)
	}
}
