package config

type DBConfig struct {
	URL string
}

func LoadDBConfig() DBConfig {
	return DBConfig{
		URL: getEnv("DATABASE_URL", ""),
	}
}
