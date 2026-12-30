// The embedded list must say the same as the shipped Flash client. Set WRITE_SHOP_LIST=1 to write it again.
package clientdata

import (
	"os"
	"strings"
	"testing"
)

const mainFile = "../../frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027"

func openMain(t *testing.T) *Flash {
	t.Helper()
	raw, err := os.ReadFile(mainFile)
	if err != nil {
		t.Skip(err)
	}
	f, err := OpenFlash(raw)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestShopListMatchesTheClient(t *testing.T) {
	list, err := openMain(t).ShopSlotList()
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("WRITE_SHOP_LIST") != "" {
		if err := os.WriteFile("flash_shop_slots.txt", []byte(list), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if strings.ReplaceAll(flashShopSlots, "\r", "") != list {
		t.Fatal("flash_shop_slots.txt is not the list of the shipped client")
	}
	if slot := FlashShopSlots()[1]; slot.Sid != 2 || slot.ItemID != 1 || slot.Money != 40 || slot.Amount != -1 {
		t.Fatalf("slot 1 is %+v", slot)
	}
}
