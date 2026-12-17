// Helpers for reading and updating docker/.env files cleanly across deploy CLIs.
package deploytool

import (
	"os"
	"path/filepath"
	"strings"
)

func ReadEnvMap(envPath string) (map[string]string, error) {
	raw, err := os.ReadFile(envPath)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string)
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		idx := strings.IndexByte(trimmed, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:idx])
		val := strings.TrimSpace(trimmed[idx+1:])
		out[key] = val
	}
	return out, nil
}

func EnsureEnvFromExample(examplePath, envPath string, overrides map[string]string) (bool, error) {
	created := false
	srcPath := envPath
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		srcPath = examplePath
		created = true
	}

	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return false, err
	}

	if len(overrides) == 0 && !created {
		return false, nil
	}

	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	seen := make(map[string]bool, len(overrides))
	outLines := make([]string, 0, len(lines)+len(overrides))

	for _, line := range lines {
		replaced := false
		for k, v := range overrides {
			if strings.HasPrefix(line, k+"=") {
				outLines = append(outLines, k+"="+v)
				seen[k] = true
				replaced = true
				break
			}
		}
		if !replaced {
			outLines = append(outLines, line)
		}
	}

	for k, v := range overrides {
		if !seen[k] {
			outLines = append(outLines, k+"="+v)
		}
	}

	if err := os.MkdirAll(filepath.Dir(envPath), 0o755); err != nil {
		return false, err
	}
	content := strings.TrimRight(strings.Join(outLines, "\n"), "\n") + "\n"
	return created, os.WriteFile(envPath, []byte(content), 0o644)
}
