// Open-sourced by BaoLT

// Standalone Windows GUI launcher for MCGame Flash Projector.
package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const defaultGameURL = "http://localhost:8888/s/sv/GameLoaders.swf?isExpand=true"

type Config struct {
	URL string `json:"url"`
}

func loadOrCreateConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, err
		}
		cfg := Config{URL: defaultGameURL}
		encoded, marshalErr := json.MarshalIndent(cfg, "", "  ")
		if marshalErr != nil {
			return Config{}, marshalErr
		}
		if writeErr := os.WriteFile(path, append(encoded, '\n'), 0o644); writeErr != nil {
			return Config{}, writeErr
		}
		return cfg, nil
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	if strings.TrimSpace(cfg.URL) == "" {
		cfg.URL = defaultGameURL
	}
	return cfg, nil
}

func findFlashPlayer(baseDir string) (string, error) {
	candidates := []string{
		filepath.Join(baseDir, "flashplayer", "flashplayer_32_sa.exe"),
		filepath.Join(baseDir, "flashplayer", "flashplayer_32_sa_debug.exe"),
		filepath.Join(baseDir, "..", "docs", "flashplayer", "flashplayer_32_sa.exe"),
		filepath.Join(baseDir, "..", "docs", "flashplayer", "flashplayer_32_sa_debug.exe"),
	}
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	return "", errors.New("flashplayer_32_sa.exe or flashplayer_32_sa_debug.exe not found in flashplayer/")
}

func main() {
	exePath, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}
	baseDir := filepath.Dir(exePath)
	cfg, err := loadOrCreateConfig(filepath.Join(baseDir, "launcher.json"))
	if err != nil {
		os.Exit(1)
	}
	playerPath, err := findFlashPlayer(baseDir)
	if err != nil {
		os.Exit(1)
	}
	cmd := exec.Command(playerPath, cfg.URL)
	cmd.Dir = baseDir
	if err := cmd.Start(); err != nil {
		os.Exit(1)
	}
}
