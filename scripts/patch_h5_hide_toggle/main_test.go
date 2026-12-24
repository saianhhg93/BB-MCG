// Unit tests for FIX_53 H5 hide-toggle bundle patcher.
package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestApplyHideTogglePatchesIdempotentAndStrict(t *testing.T) {
	sample := []byte(`{'setDressHide':0x1f4,'setWingHide':0x1f4};'value':x});},function(){});}},{'key':'reset'`)
	once, changed, err := applyHideTogglePatches(sample)
	if err != nil || !changed {
		t.Fatalf("first patch failed: changed=%v err=%v", changed, err)
	}
	twice, changed2, err := applyHideTogglePatches(once)
	if err != nil || changed2 || !bytes.Equal(once, twice) {
		t.Fatalf("second patch not idempotent: changed=%v err=%v", changed2, err)
	}
	if _, _, err := applyHideTogglePatches([]byte("missing")); err == nil {
		t.Fatal("expected error on missing patch target")
	}
	dup := append(bytes.Clone(sample), sample...)
	if _, _, err := applyHideTogglePatches(dup); err == nil {
		t.Fatal("expected error on duplicate patch target")
	}
}

func TestCommittedH5BundlePatchedAndGzipMatches(t *testing.T) {
	jsPath := filepath.Join("..", "..", filepath.FromSlash(h5MainBundleRel))
	js, err := os.ReadFile(jsPath)
	if err != nil {
		t.Skipf("bundle missing: %v", err)
	}
	_, changed, err := applyHideTogglePatches(js)
	if err != nil {
		t.Fatalf("applyHideTogglePatches: %v", err)
	}
	if changed {
		t.Fatal("committed bundle is not yet patched")
	}
	gz, err := os.ReadFile(jsPath + ".gz")
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	raw, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, js) {
		t.Fatal("gzip contents differ from js file")
	}
}
