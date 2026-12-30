// Runs the publishing step on copies of the client files with a made-up database answer: publish, publish again, put back.
package deploytool

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPublishClientData(t *testing.T) {
	root := t.TempDir()
	sources := []string{flashMainFile, flashTextFile, h5DataDir + "/index.xml", h5DataDir + "/title.xml", h5DataDir + "/title.xml.gz"}
	before := map[string][]byte{}
	for _, path := range sources {
		source := filepath.Join("..", "..", path)
		if _, err := os.Stat(source); err != nil {
			t.Skip(err)
		}
		if err := CopyFile(source, filepath.Join(root, path), 0o644); err != nil {
			t.Fatal(err)
		}
		before[path], _ = os.ReadFile(source)
	}
	overrides := "-- @override-start key=data.data_tbl_title:2 updated_at=x\nselect 1;\n-- @override-end\n" +
		"-- @override-start key=public.server_config:9 updated_at=x\n"
	if err := os.MkdirAll(filepath.Join(root, "supabase/seeds"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, overridesFile), []byte(overrides), 0o644); err != nil {
		t.Fatal(err)
	}
	var asked []string
	opts := DBBootstrapOptions{RepoRoot: root, Runner: func(_ context.Context, _ io.Reader, _ string, args ...string) (string, error) {
		asked = append(asked, args[len(args)-1])
		return `[{"id": 2, "n": "Danh Hiệu Thử", "buff_id": null}]`, nil
	}}
	res, err := PublishClientData(context.Background(), opts, time.Unix(0, 0))
	if err != nil || res.Flash != 1 || res.H5 != 1 || len(res.Files) != 3 {
		t.Fatalf("%+v %v", res, err)
	}
	if len(asked) != 1 || !strings.Contains(asked[0], "data.data_tbl_title r where r.id in (2)") {
		t.Fatalf("asked %q", asked)
	}
	xml, _ := os.ReadFile(filepath.Join(root, h5DataDir, "title.xml"))
	if !bytes.Contains(xml, []byte(`n="Danh Hiệu Thử"`)) {
		t.Error("H5 file has no new name")
	}
	again, err := PublishClientData(context.Background(), opts, time.Unix(60, 0))
	if err != nil || len(again.Files) != 0 {
		t.Fatalf("second run: %+v %v", again, err)
	}
	if _, err := RestoreClientData(root); err != nil {
		t.Fatal(err)
	}
	for path, want := range before {
		if got, _ := os.ReadFile(filepath.Join(root, path)); !bytes.Equal(got, want) {
			t.Errorf("%s was not put back", path)
		}
	}
	if _, err := RestoreClientData(root); err == nil {
		t.Error("nothing is left to put back")
	}
}
