package config

import (
	"log"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Sources map[string]map[string]interface{} `yaml:"sources"`
}

func Load() Config {
	path := getConfigPath()
	conf, err := readConfig(path)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	return conf
}

func readConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func getConfigPath() string {
	// Current directory (default)
	if _, err := os.Stat("config.yaml"); err == nil {
		return "config.yaml"
	}

	// Home directory
	if home, err := os.UserHomeDir(); err == nil {
		path := filepath.Join(home, ".config", "anyway", "config.yaml")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	// System config
	if _, err := os.Stat("/etc/anyway/config.yaml"); err == nil {
		return "/etc/anyway/config.yaml"
	}

	// Fallback
	return "config.yaml"
}
