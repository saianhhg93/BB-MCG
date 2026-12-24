// Patches item descriptions and mount names in the client data of Flash and H5.
//
// Both clients read these texts from their own files, not from the server, so a text changed in the data schema must
// be changed here too. Add the change to phrases or mountNames and run the tool again.
//
//   - ChFields.swf (Flash) and item_template.xml (H5) hold the descriptions; every phrase is replaced everywhere.
//   - The main Flash file and mount_dress.xml (H5) hold the mount names.
//   - The main Flash file, skill.xml and buff.xml (H5) hold the marks of enhanced pet skills, see marks.go.
//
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
	flashMainFile = "frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027"
	h5ItemFile    = "frontend/h5/data/item_template.xml"
	h5MountFile   = "frontend/h5/data/mount_dress.xml"
	h5SkillFile   = "frontend/h5/data/skill.xml"
	h5BuffFile    = "frontend/h5/data/buff.xml"
	h5IndexFile   = "frontend/h5/data/index.xml"
)

type phrase struct{ old, new string }

type mountName struct {
	id       int
	old, new string
}

var phrases = []phrase{
	{"Túi Quà Pet Cánh Tím", "Túi Cánh Tím"},
	{"Túi Pet Cánh Tím", "Túi Cánh Tím"},
	{"Túi Quà Thú Cưỡi Heo Nhỏ", "Túi Quà Thú Cưỡi Burin"},
}

var mountNames = []mountName{{6, "Bông Gòn", "Ma Tinh Chi Vương"}}

type clientFile struct {
	name  string
	patch func([]byte) ([]byte, error)
	gzip  bool
}

func clientFiles(tables map[string][]byte) []clientFile {
	keep := func(table string, patch func([]byte) ([]byte, error)) func([]byte) ([]byte, error) {
		return func(content []byte) ([]byte, error) {
			next, err := patch(content)
			tables[table] = next
			return next, err
		}
	}
	return []clientFile{
		{flashTextFile, patchTextSWF, false},
		{flashMainFile, patchMainSWF, false},
		{h5ItemFile, keep("item_template", patchItemXML), true},
		{h5MountFile, keep("mount_dress", patchMountXML), true},
		{h5SkillFile, keep("skill", patchMarkXML), true},
		{h5BuffFile, keep("buff", patchMarkXML), true},
		{h5IndexFile, func(content []byte) ([]byte, error) { return patchIndex(content, tables) }, true},
	}
}

func main() {
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	if err := run(*root); err != nil {
		log.Fatal(err)
	}
}

func run(root string) error {
	files := clientFiles(make(map[string][]byte))
	results := make([][]byte, len(files))
	for i, file := range files {
		content, err := os.ReadFile(filepath.Join(root, file.name))
		if err != nil {
			return err
		}
		if results[i], err = file.patch(content); err != nil {
			return fmt.Errorf("%s: %w", file.name, err)
		}
	}
	for i, file := range files {
		if err := writeChanged(filepath.Join(root, file.name), results[i], file.gzip); err != nil {
			return err
		}
	}
	return nil
}
