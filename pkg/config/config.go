package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/pkg/errors"
	"github.com/spf13/viper"
)

const insecureDefaultJWTKey = "QQYnRFerJTSEcrfB89fw8prOaObmrch8"

func NewConfig(p string) *viper.Viper {
	conf := viper.New()
	conf.SetEnvPrefix("API_NAV")
	conf.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	conf.AutomaticEnv()

	envConf := os.Getenv("APP_CONF")
	if envConf != "" {
		p = envConf
	}

	if _, err := os.Stat(p); os.IsNotExist(err) {
		panic(errors.Errorf("config file not found: %s", p))
	}

	conf.SetConfigFile(p)

	if err := conf.ReadInConfig(); err != nil {
		panic(errors.Errorf("failed to read config file: %s", err))
	}

	validateConfig(conf)

	return conf
}

func validateConfig(conf *viper.Viper) {
	env := strings.TrimSpace(conf.GetString("env"))
	jwtKey := strings.TrimSpace(conf.GetString("security.jwt.key"))
	dbDriver := strings.TrimSpace(conf.GetString("data.db.user.driver"))
	dsn := strings.TrimSpace(conf.GetString("data.db.user.dsn"))
	if jwtKey == "" {
		panic("security.jwt.key is required; set it in config or API_NAV_SECURITY_JWT_KEY")
	}
	if env == "prod" && jwtKey == insecureDefaultJWTKey {
		panic("production requires a unique security.jwt.key; set API_NAV_SECURITY_JWT_KEY")
	}
	if conf.GetBool("security.auth.require_https") && len(conf.GetStringSlice("security.auth.trusted_proxies")) == 0 {
		panic("security.auth.trusted_proxies is required when security.auth.require_https is enabled")
	}
	if port := conf.GetInt("http.port"); port < 1 || port > 65535 {
		panic(fmt.Sprintf("http.port must be between 1 and 65535, got %d", port))
	}
	if dbDriver == "" {
		panic("data.db.user.driver is required")
	}
	switch dbDriver {
	case "mysql", "postgres", "sqlite":
	default:
		panic(fmt.Sprintf("data.db.user.driver %q is not supported", dbDriver))
	}
	if dsn == "" {
		panic("data.db.user.dsn is required")
	}
	validateRateLimit(conf, "security.rate_limit.login")
	validateRateLimit(conf, "security.rate_limit.public_write")
}

func validateRateLimit(conf *viper.Viper, key string) {
	requests := conf.GetInt(key + ".requests")
	if requests < 1 {
		panic(fmt.Sprintf("%s.requests must be greater than 0", key))
	}
	windowSeconds := conf.GetInt(key + ".window_seconds")
	if windowSeconds < 1 {
		panic(fmt.Sprintf("%s.window_seconds must be greater than 0", key))
	}
}
