package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewConfig_EnvOverridesNestedKeys(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yml")
	content := []byte("env: local\nsecurity:\n  jwt:\n    key: file-value\n")
	if err := os.WriteFile(configPath, content, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	t.Setenv("API_NAV_SECURITY_JWT_KEY", "env-value")
	conf := NewConfig(configPath)
	if got := conf.GetString("security.jwt.key"); got != "env-value" {
		t.Fatalf("security.jwt.key = %q, want env override", got)
	}
}

func TestNewConfig_RejectsDefaultProdJWTKey(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yml")
	content := []byte("env: prod\nsecurity:\n  jwt:\n    key: " + insecureDefaultJWTKey + "\n")
	if err := os.WriteFile(configPath, content, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for insecure production jwt key")
		}
	}()

	NewConfig(configPath)
}
