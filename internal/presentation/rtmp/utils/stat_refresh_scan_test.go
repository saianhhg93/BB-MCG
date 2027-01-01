// Static scan guard ensuring handlers emit onInitViewProp only through utils/stat_refresh.go.
package utils

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHandlersDoNotEmitRawOnInitViewProp(t *testing.T) {
	handlersRoot := filepath.Join("..", "handlers")
	allowlist := map[string]string{
		filepath.ToSlash(filepath.Join("scene", "movement.go")): "scene entry flow sends initial view props directly",
	}

	var violations []string
	err := filepath.WalkDir(handlersRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(handlersRoot, path)
		if relErr != nil {
			return relErr
		}
		relSlash := filepath.ToSlash(rel)
		if _, allowed := allowlist[relSlash]; allowed {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(data), `"onInitViewProp"`) {
			violations = append(violations, relSlash)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk handlers: %v", err)
	}
	if len(violations) > 0 {
		t.Fatalf("handlers emitting raw onInitViewProp outside allowlist: %v", violations)
	}
}
