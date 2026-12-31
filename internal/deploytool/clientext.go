// Puts our own code into both game clients, or takes it out: one more code tag in the Flash SWF, one script next to the H5 page.
// Nothing of the original code changes, so taking it out gives the original content back. Running it again changes nothing.
// The page names the script with a hash of its content, because players keep H5 scripts in their browser cache for days.
package deploytool

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"mcgame-server/internal/clientdata"
	clientext "mcgame-server/internal/clientdata/ext"
)

const (
	h5PageFile   = "frontend/h5/index.html"
	h5ScriptFile = "frontend/h5/mcg-ext.js"
)

var (
	h5ScriptLine = regexp.MustCompile(`<script src="\./mcg-ext\.js\?v=[0-9a-f]+"></script>\r?\n`)
	h5PageEnd    = []byte("  </body>")
)

func InstallClientExtension(root string) ([]string, error) {
	return setClientExtension(root, clientext.Flash, clientext.H5)
}

func RemoveClientExtension(root string) ([]string, error) {
	return setClientExtension(root, nil, nil)
}

func setClientExtension(root string, flash, script []byte) ([]string, error) {
	raw, err := os.ReadFile(filepath.Join(root, flashMainFile))
	if err != nil {
		return nil, err
	}
	nextFlash, err := withFlashExtension(raw, flash)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", flashMainFile, err)
	}
	page, err := os.ReadFile(filepath.Join(root, h5PageFile))
	if err != nil {
		return nil, err
	}
	nextPage, err := withPageScript(page, script)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", h5PageFile, err)
	}

	var changed []string
	if !bytes.Equal(raw, nextFlash) {
		if err := ReplaceFile(filepath.Join(root, flashMainFile), nextFlash); err != nil {
			return changed, err
		}
		changed = append(changed, flashMainFile)
	}
	if len(script) > 0 {
		if changed, err = replacePacked(root, h5ScriptFile, script, changed); err != nil {
			return changed, err
		}
	}
	if changed, err = replacePacked(root, h5PageFile, nextPage, changed); err != nil {
		return changed, err
	}
	if len(script) == 0 {
		for _, path := range []string{h5ScriptFile, h5ScriptFile + ".gz"} {
			if err := os.Remove(filepath.Join(root, path)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return changed, err
			}
		}
	}
	return changed, nil
}

func withFlashExtension(raw, code []byte) ([]byte, error) {
	file, err := clientdata.OpenFlash(raw)
	if err != nil {
		return nil, err
	}
	changed, err := file.SetExtension(code)
	if err != nil || !changed {
		return raw, err
	}
	return file.Bytes()
}

func withPageScript(page, script []byte) ([]byte, error) {
	page = h5ScriptLine.ReplaceAll(page, nil)
	if len(script) == 0 {
		return page, nil
	}
	if bytes.Count(page, h5PageEnd) != 1 {
		return nil, errors.New("trang H5 co cau truc khac")
	}
	sum := sha256.Sum256(script)
	line := `<script src="./mcg-ext.js?v=` + hex.EncodeToString(sum[:6]) + "\"></script>\n"
	return bytes.Replace(page, h5PageEnd, append([]byte(line), h5PageEnd...), 1), nil
}

func replacePacked(root, path string, content []byte, changed []string) ([]string, error) {
	full := filepath.Join(root, path)
	_, packedErr := os.Stat(full + ".gz")
	if current, err := os.ReadFile(full); err == nil && packedErr == nil && bytes.Equal(current, content) {
		return changed, nil
	}
	packed, err := gzipBytes(content)
	if err != nil {
		return changed, err
	}
	return append(changed, path), errors.Join(ReplaceFile(full, content), ReplaceFile(full+".gz", packed))
}
