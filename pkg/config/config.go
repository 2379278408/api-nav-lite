package config

import (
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
	if jwtKey == "" {
		panic("security.jwt.key is required; set it in config or API_NAV_SECURITY_JWT_KEY")
	}
	if env == "prod" && jwtKey == insecureDefaultJWTKey {
		panic("production requires a unique security.jwt.key; set API_NAV_SECURITY_JWT_KEY")
	}
	if conf.GetBool("security.auth.require_https") && len(conf.GetStringSlice("security.auth.trusted_proxies")) == 0 {
		panic("security.auth.trusted_proxies is required when security.auth.require_https is enabled")
	}
}
