// Patches single item descriptions in the client data: ChFields.swf for Flash and item_template.xml for H5.
//
// Both clients read descriptions from their own files, not from the server, so a description changed in
// data.data_tbl_item_template must be changed here too. Add the change to the edits list and run the tool again.
// Running it twice changes nothing. A text that is neither old nor new stops the tool before anything is written.
//
// Usage: bin/patch_item_text.exe [-root .]
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

const (
	flashTextFile = "frontend/s/res/73d7c51b6d3b9dd6252ba98408212f90"
	h5ItemFile    = "frontend/h5/data/item_template.xml"
	h5IndexFile   = "frontend/h5/data/index.xml"
)

type phrase struct{ old, new string }

type textEdit struct {
	itemID  int
	anchor  string
	phrases []phrase
}

var edits = []textEdit{{
	itemID: 6995,
	anchor: "Mở túi nhận: Bảo Rương Hắc Diệu Thạch Tự Chọn *4",
	phrases: []phrase{
		{"Túi Pet Cánh Tím", "Túi Cánh Tím"},
		{"Túi Quà Thú Cưỡi Heo Nhỏ", "Túi Quà Thú Cưỡi Burin"},
	},
}}

func main() {
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	if err := run(*root); err != nil {
		log.Fatal(err)
	}
}

func run(root string) error {
	flashPath := filepath.Join(root, flashTextFile)
	itemPath := filepath.Join(root, h5ItemFile)
	indexPath := filepath.Join(root, h5IndexFile)

	swf, err := os.ReadFile(flashPath)
	if err != nil {
		return err
	}
	items, err := os.ReadFile(itemPath)
	if err != nil {
		return err
	}
	index, err := os.ReadFile(indexPath)
	if err != nil {
		return err
	}
	newSWF, err := patchSWF(swf, edits)
	if err != nil {
		return fmt.Errorf("flash: %w", err)
	}
	newItems, err := patchItemXML(items, edits)
	if err != nil {
		return fmt.Errorf("h5: %w", err)
	}
	newIndex, err := patchIndex(index, "item_template", newItems)
	if err != nil {
		return fmt.Errorf("h5 index: %w", err)
	}
	if err := os.WriteFile(flashPath, newSWF, 0o644); err != nil {
		return err
	}
	if err := writeWithGzip(itemPath, newItems); err != nil {
		return err
	}
	return writeWithGzip(indexPath, newIndex)
}
