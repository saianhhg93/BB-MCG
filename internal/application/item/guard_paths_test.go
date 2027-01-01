// Lists every function that deletes an item of a character. A new one fails this test until it asks Guarded, or is listed with the reason why not.
package item_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

var deletePaths = map[string]string{
	"item/expiry.go:UseOrConsumePreferredItem":        "guarded",
	"item/expiry_purge.go:PurgeExpiredEquipped":       "hard-deletes expired equipped gear per K6 after re-reading and verifying real expiry",
	"item/gift_grant.go:RollbackGrantedStacks":        "takes back giftcode items when redemption fails mid-grant",
	"item/ledger.go:Take":                             "guarded",
	"item/ledger.go:Undo":                             "takes back a product that was just made",
	"item/potion.go:FullRecoverByItem":                "only consumables",
	"item/service.go:ConsumeItemByID":                 "guarded",
	"item/service.go:ConsumeItemStackByID":            "guarded",
	"item/service.go:ConsumeItemByTemplateIDs":        "guarded",
	"item/service.go:ConsumeCarriedItemsByTemplate":   "guarded in findCarriedItemsByTemplate",
	"item/service.go:DropItem":                        "guarded",
	"item/service.go:ConsumeItemByTemplateID":         "guarded",
	"item/service.go:ConsumeItemStack":                "guarded",
	"item/service.go:ConsumeItemsByTemplateID":        "guarded",
	"item/service.go:DeleteItemByTemplateAndSlotType": "only the quest bag, which holds no gear",
	"item/service.go:MoveItem":                        "merges stacks, gear does not stack",
	"item/service.go:MoveItemPartial":                 "moves the item",
	"item/service.go:mergeBagSortItems":               "merges stacks, gear does not stack",
	"item/service.go:UseItem":                         "gear is put on, not used up",
	"item/service.go:UseItemOnTarget":                 "guarded",
	"item/use_multi.go:UseMultiItem":                  "only consumables",
	"pet/expiry_purge.go:PurgeExpiredPetEquipment":    "hard-deletes expired equipped pet gear per K6 after re-reading and verifying real expiry",
	"pet/material.go:consumeBagStack":                 "guarded",
	"pet/skill_books.go:consumePetSkillBookItem":      "guarded in the caller",
	"pet/skill_delete.go:consumePetSkillDeleteItem":   "guarded",
	"trade/service.go:deleteOriginalItemsChecked":     "guarded in resolveTradeItems",
	"trade/service.go:rollbackCreatedItems":           "takes back a copy that was just made",
	"wing/fusion.go:fuse":                             "guarded in validateSubWings",
	"wing/operation.go:take":                          "guarded",
}

func TestEveryItemDeletionIsKnown(t *testing.T) {
	found := map[string]bool{}
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.SelectorExpr)
				if !ok || call.Sel.Name != "Delete" {
					return true
				}
				if owner, ok := call.X.(*ast.SelectorExpr); ok && owner.Sel.Name == "itemRepo" {
					rel, _ := filepath.Rel("..", path)
					found[filepath.ToSlash(rel)+":"+fn.Name.Name] = true
				}
				return true
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for path := range found {
		if deletePaths[path] == "" {
			t.Errorf("%s deletes an item: ask Guarded first, then list it here", path)
		}
	}
	for path := range deletePaths {
		if !found[path] {
			t.Errorf("%s no longer deletes items, drop it from the list", path)
		}
	}
}
