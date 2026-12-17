// Verification tests confirming zero remaining onlinecompat or stub RPCs and zero duplicate registrations across all handlers.
package onlinecompat

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestOnlineCompatAndStubEmpty(t *testing.T) {
	dispatcher := rtmp.NewRPCDispatcher(zap.NewNop())
	NewHandler(zap.NewNop()).RegisterHandlers(dispatcher)
	reReg := regexp.MustCompile(`(?:dispatcher|d)\.Register\("([^"]+)"`)
	for _, target := range []string{"handler.go", filepath.Join("..", "stub", "handler.go")} {
		b, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("read %s: %v", target, err)
		}
		if matches := reReg.FindAllStringSubmatch(string(b), -1); len(matches) != 0 {
			t.Fatalf("expected 0 Register calls in %s, got %d", target, len(matches))
		}
	}
}

func TestNoDuplicateRPCRegistrationsAcrossHandlers(t *testing.T) {
	seen := map[string]string{}
	handlersRoot := ".."
	reReg := regexp.MustCompile(`(?:(?:dispatcher|d)\.Register|\bregister)\("([^"]+)"`)

	err := filepath.WalkDir(handlersRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		b, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		for _, m := range reReg.FindAllStringSubmatch(string(b), -1) {
			if prev, exists := seen[m[1]]; exists {
				t.Errorf("duplicate RPC registration %q in %s and %s", m[1], prev, path)
			}
			seen[m[1]] = path
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
