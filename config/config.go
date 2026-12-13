package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
)

const EnvVar = "APP_CONFIG"

// DefaultConfig returns sensible defaults when no external config file is set.
func DefaultConfig() *AppConfig {
	return &AppConfig{
		Name: "go-code",
		Mode: "debug",
		Port: ":8080",
	}
}

func loadFileFromEnv(fileName string, env *AppConfig) error {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return fmt.Errorf("read config file %q: %w", fileName, err)
	}
	if err := json.Unmarshal(data, env); err != nil {
		return fmt.Errorf("unmarshal config file %q: %w", fileName, err)
	}
	return nil
}

// LoadConfig loads configuration from the path in APP_CONFIG (if set),
// falling back to DefaultConfig when no config file is specified.
func LoadConfig(logger *logrus.Logger) (*AppConfig, error) {
	cfg := DefaultConfig()
	configPath := os.Getenv(EnvVar)
	if configPath == "" {
		if logger != nil {
			logger.Infof("%s not set; using default configuration", EnvVar)
		}
		return cfg, nil
	}
	if err := loadFileFromEnv(configPath, cfg); err != nil {
		return nil, err
	}
	if cfg.Port == "" {
		cfg.Port = ":8080"
	}
	return cfg, nil
}
