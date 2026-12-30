// Replaces the published example secrets of docker/.env. The example file is public, so a server that
// still carries its keys can be controlled by anyone who reaches the API gateway.
//
// A database keeps the POSTGRES_PASSWORD it was created with, so that value only changes while there is
// no database yet. The API keys and the admin secret are not stored in the database and can always change.
package deploytool

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var legacyAdminSecrets = map[string]bool{"": true, "admin": true}

var databaseBoundSecrets = map[string]bool{
	"POSTGRES_PASSWORD":   true,
	"VAULT_ENC_KEY":       true,
	"REALTIME_DB_ENC_KEY": true,
}

func HasDatabase(root string) bool {
	entries, err := os.ReadDir(filepath.Join(root, "docker", "volumes", "db", "data"))
	return err == nil && len(entries) > 0
}

func HardenEnv(root string) ([]string, error) {
	envPath := filepath.Join(root, "docker", ".env")
	examplePath := filepath.Join(root, "docker", ".env.example")
	env, err := ReadEnvMap(envPath)
	if err != nil {
		return nil, err
	}
	example, err := ReadEnvMap(examplePath)
	if err != nil {
		return nil, err
	}
	fresh, err := LegacySecrets()
	if err != nil {
		return nil, err
	}

	changes := map[string]string{}
	if legacyAdminSecrets[strings.TrimSpace(env["ADMIN_DASHBOARD_SECRET"])] {
		changes["ADMIN_DASHBOARD_SECRET"] = fresh["ADMIN_DASHBOARD_SECRET"]
	}
	if env["DISABLE_SIGNUP"] != "true" {
		changes["DISABLE_SIGNUP"] = "true"
	}

	published := func(key string) bool { return env[key] == "" || env[key] == example[key] }
	keepDatabaseSecrets := HasDatabase(root)
	signing := map[string]bool{"JWT_SECRET": true, "ANON_KEY": true, "SERVICE_ROLE_KEY": true, "ADMIN_DASHBOARD_SECRET": true}
	for key, value := range fresh {
		if signing[key] || !published(key) || (keepDatabaseSecrets && databaseBoundSecrets[key]) {
			continue
		}
		changes[key] = value
	}
	if published("JWT_SECRET") || published("ANON_KEY") || published("SERVICE_ROLE_KEY") {
		keys, err := AuthKeys(fresh["JWT_SECRET"])
		if err != nil {
			return nil, err
		}
		for _, key := range []string{"JWT_SECRET", "ANON_KEY", "SERVICE_ROLE_KEY"} {
			changes[key] = fresh[key]
		}
		for key, value := range keys {
			changes[key] = value
		}
	}
	if len(changes) == 0 {
		return nil, nil
	}
	if _, err := EnsureEnvFromExample(examplePath, envPath, changes); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(changes))
	for key := range changes {
		names = append(names, key)
	}
	sort.Strings(names)
	return names, os.Chmod(envPath, 0o600)
}
