// The example secrets are public: hardening must replace them, keep private values, and never change a
// password that an existing database was created with.
package deploytool

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const hardenExample = "JWT_SECRET=ex-jwt\nANON_KEY=ex-anon\nSERVICE_ROLE_KEY=ex-role\nPOSTGRES_PASSWORD=ex-pg\nVAULT_ENC_KEY=ex-vault\n" +
	"SECRET_KEY_BASE=ex-base\nADMIN_DASHBOARD_SECRET=admin\nDISABLE_SIGNUP=false\nSERVER_NAME=BB\n"

func hardenRoot(t *testing.T, env string, withDatabase bool) string {
	t.Helper()
	root := t.TempDir()
	dataDir := filepath.Join(root, "docker", "volumes", "db", "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(root, "docker", ".env.example"): hardenExample,
		filepath.Join(root, "docker", ".env"):         env,
	}
	if withDatabase {
		files[filepath.Join(dataDir, "PG_VERSION")] = "17"
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func hardenedEnv(t *testing.T, root string) map[string]string {
	t.Helper()
	if _, err := HardenEnv(root); err != nil {
		t.Fatal(err)
	}
	env, err := ReadEnvMap(filepath.Join(root, "docker", ".env"))
	if err != nil {
		t.Fatal(err)
	}
	return env
}

func TestHardenEnvReplacesPublishedSecrets(t *testing.T) {
	example := map[string]string{"JWT_SECRET": "ex-jwt", "ANON_KEY": "ex-anon", "SERVICE_ROLE_KEY": "ex-role", "SECRET_KEY_BASE": "ex-base", "ADMIN_DASHBOARD_SECRET": "admin"}
	for _, withDatabase := range []bool{true, false} {
		root := hardenRoot(t, hardenExample, withDatabase)
		env := hardenedEnv(t, root)
		for key, published := range example {
			if env[key] == "" || env[key] == published {
				t.Errorf("database=%v: %s still has the published value", withDatabase, key)
			}
		}
		if env["DISABLE_SIGNUP"] != "true" || env["SERVER_NAME"] != "BB" {
			t.Errorf("database=%v: signup=%q name=%q", withDatabase, env["DISABLE_SIGNUP"], env["SERVER_NAME"])
		}
		if kept := env["POSTGRES_PASSWORD"] == "ex-pg" && env["VAULT_ENC_KEY"] == "ex-vault"; kept != withDatabase {
			t.Errorf("database=%v: database secrets kept=%v", withDatabase, kept)
		}
		again, err := HardenEnv(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(again) != 0 {
			t.Errorf("database=%v: second run changed %v", withDatabase, again)
		}
	}
}

func TestHardenEnvKeepsPrivateSecrets(t *testing.T) {
	root := hardenRoot(t, hardenExample, true)
	hardenedEnv(t, root)
	before := hardenedEnv(t, root)
	if _, err := EnsureEnvFromExample("", filepath.Join(root, "docker", ".env"), map[string]string{"ADMIN_DASHBOARD_SECRET": "admin"}); err != nil {
		t.Fatal(err)
	}
	changed, err := HardenEnv(root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(changed, []string{"ADMIN_DASHBOARD_SECRET"}) {
		t.Fatalf("changed %v, want only the admin secret", changed)
	}
	after, _ := ReadEnvMap(filepath.Join(root, "docker", ".env"))
	if after["JWT_SECRET"] != before["JWT_SECRET"] || after["SERVICE_ROLE_KEY"] != before["SERVICE_ROLE_KEY"] {
		t.Fatal("private API keys must not change")
	}
}
