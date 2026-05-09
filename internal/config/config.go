package config

import (
	"flag"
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
	// Check CLI flag or env var (already handled by Cobra)
	configFlag := flag.String("config", "", "path to config file")
	flag.Parse()
	if *configFlag != "" {
		return *configFlag
	}

	// Home directory
	if home, err := os.UserHomeDir(); err == nil {
		path := filepath.Join(home, ".config", "anyway", "config.yaml")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	// Current directory
	if _, err := os.Stat("config.yaml"); err == nil {
		return "config.yaml"
	}

	// System config
	if _, err := os.Stat("/etc/anyway/config.yaml"); err == nil {
		return "/etc/anyway/config.yaml"
	}

	// Fallback
	return "config.yaml"
}
