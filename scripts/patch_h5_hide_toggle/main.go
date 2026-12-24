// Patches the three FIX_53 hide-toggle lines in frontend/h5/assets/main/index.0323f.js and regenerates its .gz file.
package main

import (
	"bytes"
	"compress/gzip"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const h5MainBundleRel = "frontend/h5/assets/main/index.0323f.js"

type bundlePatch struct {
	oldText string
	newText string
}

var hideTogglePatches = []bundlePatch{
	{
		oldText: `'setDressHide':0x1f4`,
		newText: `'setDressHide':0x96`,
	},
	{
		oldText: `'setWingHide':0x1f4`,
		newText: `'setWingHide':0x96`,
	},
	{
		oldText: `'value':x});},function(){});}},{'key':'reset'`,
		newText: `'value':x});},function(){v['apply']({'type':'tick','box':p,'on':!q});});}},{'key':'reset'`,
	},
}

func applyHideTogglePatches(content []byte) ([]byte, bool, error) {
	text := string(content)
	changed := false
	for i, p := range hideTogglePatches {
		oldCount := strings.Count(text, p.oldText)
		newCount := strings.Count(text, p.newText)
		if oldCount == 0 && newCount == 1 {
			continue
		}
		if oldCount != 1 {
			return nil, false, fmt.Errorf("patch %d: found old=%d new=%d, want old=1 or (old=0 and new=1)", i+1, oldCount, newCount)
		}
		text = strings.Replace(text, p.oldText, p.newText, 1)
		changed = true
	}
	return []byte(text), changed, nil
}

func gzipBest(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func run(root string) error {
	jsPath := filepath.Join(root, filepath.FromSlash(h5MainBundleRel))
	gzPath := jsPath + ".gz"
	orig, err := os.ReadFile(jsPath)
	if err != nil {
		return err
	}
	next, changed, err := applyHideTogglePatches(orig)
	if err != nil {
		return err
	}
	if !changed {
		return nil
	}
	packed, err := gzipBest(next)
	if err != nil {
		return err
	}
	if err := os.WriteFile(jsPath, next, 0o644); err != nil {
		return err
	}
	return os.WriteFile(gzPath, packed, 0o644)
}

func main() {
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	if err := run(*root); err != nil {
		log.Fatal(err)
	}
}
