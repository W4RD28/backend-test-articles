package config

import (
	"strconv"
)

type JWTConfig struct {
	Secret        string
	Issuer        string
	ExpireMinutes int
}

func LoadJWTConfig() JWTConfig {
	expireMinutes, _ := strconv.Atoi(getEnv("JWT_EXPIRE_MINUTES", "60"))

	return JWTConfig{
		Secret:        getEnv("JWT_SECRET", "changeme"),
		Issuer:        getEnv("JWT_ISSUER", "myapp"),
		ExpireMinutes: expireMinutes,
	}
}
