package config

import "os"

type Config struct {
	Port        string
	DBPath      string
	FrontendDir string
	Seed        bool
}

func Load() Config {
	return Config{
		Port:        getenv("PORT", "8080"),
		DBPath:      getenv("DB_PATH", "biblioteca.db"),
		FrontendDir: getenvAllowEmpty("FRONTEND_DIR", "../frontend"),
		Seed:        getenv("SEED", "true") != "false",
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvAllowEmpty(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}
