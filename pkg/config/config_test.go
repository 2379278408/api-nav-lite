package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestNewConfig_EnvOverridesNestedKeys(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.yml")
	content := []byte("env: local\nhttp:\n  port: 8000\ndata:\n  db:\n    user:\n      driver: sqlite\n      dsn: storage/api-nav.db\nsecurity:\n  jwt:\n    key: file-value\n  rate_limit:\n    login:\n      requests: 5\n      window_seconds: 60\n    public_write:\n      requests: 10\n      window_seconds: 60\n")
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
	content := []byte("env: prod\nhttp:\n  port: 8000\ndata:\n  db:\n    user:\n      driver: sqlite\n      dsn: storage/api-nav.db\nsecurity:\n  jwt:\n    key: " + insecureDefaultJWTKey + "\n  rate_limit:\n    login:\n      requests: 5\n      window_seconds: 60\n    public_write:\n      requests: 10\n      window_seconds: 60\n")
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

func TestValidateConfig_RejectsInvalidPort(t *testing.T) {
	conf := newValidTestConfig()
	conf.Set("http.port", 0)

	defer expectPanic(t, "invalid port")()
	validateConfig(conf)
}

func TestValidateConfig_RejectsUnsupportedDriver(t *testing.T) {
	conf := newValidTestConfig()
	conf.Set("data.db.user.driver", "oracle")

	defer expectPanic(t, "unsupported driver")()
	validateConfig(conf)
}

func TestValidateConfig_RejectsNonPositiveRateLimit(t *testing.T) {
	conf := newValidTestConfig()
	conf.Set("security.rate_limit.login.requests", 0)

	defer expectPanic(t, "invalid rate limit")()
	validateConfig(conf)
}

func newValidTestConfig() *viper.Viper {
	conf := viper.New()
	conf.Set("env", "local")
	conf.Set("security.jwt.key", "test-key")
	conf.Set("http.port", 8000)
	conf.Set("data.db.user.driver", "sqlite")
	conf.Set("data.db.user.dsn", "storage/api-nav.db")
	conf.Set("security.rate_limit.login.requests", 5)
	conf.Set("security.rate_limit.login.window_seconds", 60)
	conf.Set("security.rate_limit.public_write.requests", 20)
	conf.Set("security.rate_limit.public_write.window_seconds", 60)
	return conf
}

func expectPanic(t *testing.T, name string) func() {
	t.Helper()
	return func() {
		if recover() == nil {
			t.Fatalf("expected panic for %s", name)
		}
	}
}
