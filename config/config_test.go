package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sirupsen/logrus"
)

func TestLoadConfig_DefaultsWhenUnset(t *testing.T) {
	t.Setenv(EnvVar, "")
	cfg, err := LoadConfig(logrus.New())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Name != "go-code" || cfg.Port != ":8080" {
		t.Fatalf("unexpected default config: %+v", cfg)
	}
}

func TestLoadConfig_FromFile(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "cfg.json")
	if err := os.WriteFile(tmp, []byte(`{"name":"interview-api","mode":"release","port":":9090"}`), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	t.Setenv(EnvVar, tmp)

	cfg, err := LoadConfig(logrus.New())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Name != "interview-api" || cfg.Mode != "release" || cfg.Port != ":9090" {
		t.Fatalf("unexpected loaded config: %+v", cfg)
	}
}

func TestLoadConfig_MissingFileReturnsError(t *testing.T) {
	t.Setenv(EnvVar, filepath.Join(t.TempDir(), "does-not-exist.json"))
	if _, err := LoadConfig(logrus.New()); err == nil {
		t.Fatal("expected error for missing config file, got nil")
	}
}
