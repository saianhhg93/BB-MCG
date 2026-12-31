// Installs and removes the client extension on copies of the real client files, alone and mixed with a data publish.
package deploytool

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	clientext "mcgame-server/internal/clientdata/ext"
)

func clientFile(t *testing.T, root, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func cleanClient(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, path := range []string{flashMainFile, h5PageFile} {
		source := filepath.Join("..", "..", path)
		if _, err := os.Stat(source); err != nil {
			t.Skip(err)
		}
		if err := CopyFile(source, filepath.Join(root, path), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := RemoveClientExtension(root); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestClientExtensionInstallAndRemove(t *testing.T) {
	root := cleanClient(t)
	flash, page := clientFile(t, root, flashMainFile), clientFile(t, root, h5PageFile)
	if files, err := InstallClientExtension(root); err != nil || len(files) != 3 {
		t.Fatalf("install: %v %v", files, err)
	}
	if bytes.Equal(clientFile(t, root, flashMainFile), flash) || bytes.Count(clientFile(t, root, h5PageFile), []byte("mcg-ext.js?v=")) != 1 {
		t.Fatal("not installed")
	}
	packed, err := gzip.NewReader(bytes.NewReader(clientFile(t, root, h5ScriptFile+".gz")))
	if err != nil {
		t.Fatal(err)
	}
	if script, _ := io.ReadAll(packed); !bytes.Equal(script, clientext.H5) {
		t.Error("the packed script differs")
	}
	if files, err := InstallClientExtension(root); err != nil || len(files) != 0 {
		t.Fatalf("second run: %v %v", files, err)
	}
	if _, err := RemoveClientExtension(root); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(clientFile(t, root, flashMainFile), flash) || !bytes.Equal(clientFile(t, root, h5PageFile), page) {
		t.Error("the original files did not come back")
	}
	if _, err := os.Stat(filepath.Join(root, h5ScriptFile)); err == nil {
		t.Error("the H5 script is still there")
	}
}

func TestNewExtensionDoesNotBlockRestore(t *testing.T) {
	root := cleanClient(t)
	flash := clientFile(t, root, flashMainFile)
	published, err := withFlashExtension(flash, append(bytes.Clone(clientext.Flash), 0))
	if err != nil {
		t.Fatal(err)
	}
	if err := writeClientFiles(root, map[string][]byte{flashMainFile: published}, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallClientExtension(root); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreClientData(root); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(clientFile(t, root, flashMainFile), flash) {
		t.Error("the file was not put back")
	}
}
