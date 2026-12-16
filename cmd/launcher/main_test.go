// Open-sourced by BaoLT

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOrCreateConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "launcher.json")

	cfg, err := loadOrCreateConfig(cfgPath)
	if err != nil {
		t.Fatalf("loadOrCreateConfig create failed: %v", err)
	}
	if cfg.URL != defaultGameURL {
		t.Fatalf("expected default URL %q, got %q", defaultGameURL, cfg.URL)
	}
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected launcher.json to be created: %v", err)
	}

	custom := `{"url":"http://1.2.3.4:8888/s/sv/GameLoaders.swf?isExpand=true"}`
	if err := os.WriteFile(cfgPath, []byte(custom), 0o644); err != nil {
		t.Fatalf("write custom config failed: %v", err)
	}
	cfg2, err := loadOrCreateConfig(cfgPath)
	if err != nil {
		t.Fatalf("loadOrCreateConfig read failed: %v", err)
	}
	if cfg2.URL != "http://1.2.3.4:8888/s/sv/GameLoaders.swf?isExpand=true" {
		t.Fatalf("unexpected custom URL: %q", cfg2.URL)
	}
}

func TestFindFlashPlayerPriority(t *testing.T) {
	dir := t.TempDir()
	fpDir := filepath.Join(dir, "flashplayer")
	if err := os.MkdirAll(fpDir, 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}

	if _, err := findFlashPlayer(dir); err == nil {
		t.Fatalf("expected error when no flash player binary exists")
	}

	debugExe := filepath.Join(fpDir, "flashplayer_32_sa_debug.exe")
	if err := os.WriteFile(debugExe, []byte("stub"), 0o644); err != nil {
		t.Fatalf("write debug exe failed: %v", err)
	}
	got, err := findFlashPlayer(dir)
	if err != nil || got != debugExe {
		t.Fatalf("expected %q, got %q (err=%v)", debugExe, got, err)
	}

	releaseExe := filepath.Join(fpDir, "flashplayer_32_sa.exe")
	if err := os.WriteFile(releaseExe, []byte("stub"), 0o644); err != nil {
		t.Fatalf("write release exe failed: %v", err)
	}
	got, err = findFlashPlayer(dir)
	if err != nil || got != releaseExe {
		t.Fatalf("expected release %q priority, got %q (err=%v)", releaseExe, got, err)
	}
}

func TestFindFlashPlayerRepoDocsFallback(t *testing.T) {
	root := t.TempDir()
	binDir := filepath.Join(root, "bin")
	docsFPDir := filepath.Join(root, "docs", "flashplayer")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("mkdir bin failed: %v", err)
	}
	if err := os.MkdirAll(docsFPDir, 0o755); err != nil {
		t.Fatalf("mkdir docs/flashplayer failed: %v", err)
	}

	debugExe := filepath.Join(docsFPDir, "flashplayer_32_sa_debug.exe")
	if err := os.WriteFile(debugExe, []byte("stub"), 0o644); err != nil {
		t.Fatalf("write docs debug exe failed: %v", err)
	}

	got, err := findFlashPlayer(binDir)
	if err != nil || got != debugExe {
		t.Fatalf("expected fallback %q, got %q (err=%v)", debugExe, got, err)
	}
}
