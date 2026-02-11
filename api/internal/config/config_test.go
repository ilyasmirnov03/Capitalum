package config

import (
	"testing"
)

type mapEnv map[string]string

func (m mapEnv) LookupEnv(key string) (string, bool) {
	v, ok := m[key]
	return v, ok
}

func TestLoad_RequiredMissing(t *testing.T) {
	_, err := Load(mapEnv{})
	if err == nil {
		t.Fatal("expected error when required env missing")
	}
}

func TestLoad_FromEnv(t *testing.T) {
	env := mapEnv{
		"POSTGRES_USER":     "u",
		"POSTGRES_PASSWORD": "p",
		"POSTGRES_DB":       "d",
	}
	cfg, err := Load(env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DB.User != "u" || cfg.DB.Password != "p" || cfg.DB.DBName != "d" {
		t.Errorf("cfg.DB: got user=%q pass=%q db=%q", cfg.DB.User, cfg.DB.Password, cfg.DB.DBName)
	}
	if cfg.DB.Host != "localhost" || cfg.DB.Port != 5432 {
		t.Errorf("defaults: got host=%q port=%d", cfg.DB.Host, cfg.DB.Port)
	}
}

func TestLoad_PortOverride(t *testing.T) {
	env := mapEnv{
		"POSTGRES_USER":     "u",
		"POSTGRES_PASSWORD": "p",
		"POSTGRES_DB":       "d",
		"POSTGRES_PORT":     "5433",
		"POSTGRES_SSLMODE":  "require",
	}
	cfg, err := Load(env)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DB.Port != 5433 || cfg.DB.SSLMode != "require" {
		t.Errorf("got port=%d sslmode=%q", cfg.DB.Port, cfg.DB.SSLMode)
	}
}
