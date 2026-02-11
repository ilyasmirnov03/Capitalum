package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type DB struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func (c DB) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.DBName, c.SSLMode,
	)
}

type Config struct {
	DB DB
}

type EnvReader interface {
	LookupEnv(key string) (string, bool)
}

type osEnv struct{}

func (osEnv) LookupEnv(key string) (string, bool) { return os.LookupEnv(key) }

func Load(env EnvReader) (*Config, error) {
	if env == nil {
		// Load .env in local environment so config can be driven by a .env file
		_ = godotenv.Load(".env")
		env = osEnv{}
	}
	port := 5432
	if p, ok := env.LookupEnv("POSTGRES_PORT"); ok && p != "" {
		if n, err := strconv.Atoi(p); err == nil {
			port = n
		}
	}
	sslMode := "disable"
	if s, ok := env.LookupEnv("POSTGRES_SSLMODE"); ok && s != "" {
		sslMode = s
	}
	cfg := &Config{
		DB: DB{
			Host:     getEnv(env, "POSTGRES_HOST", "localhost"),
			Port:     port,
			User:     getEnv(env, "POSTGRES_USER", ""),
			Password: getEnv(env, "POSTGRES_PASSWORD", ""),
			DBName:   getEnv(env, "POSTGRES_DB", ""),
			SSLMode:  sslMode,
		},
	}
	if cfg.DB.User == "" || cfg.DB.Password == "" || cfg.DB.DBName == "" {
		return nil, fmt.Errorf("POSTGRES_USER, POSTGRES_PASSWORD, and POSTGRES_DB are required")
	}
	return cfg, nil
}

func getEnv(env EnvReader, key, def string) string {
	if v, ok := env.LookupEnv(key); ok {
		return v
	}
	return def
}
