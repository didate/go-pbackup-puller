package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Host       string   `yaml:"host"`
	Port       int      `yaml:"port"`
	User       string   `yaml:"user"`
	KeyPath    string   `yaml:"key_path"`
	RemotePath string   `yaml:"remote_path"`
	LocalPath  string   `yaml:"local_path"`
	Keep       int      `yaml:"keep"`
	Interval   int      `yaml:"interval"`
	Files      []string `yaml:"files"`
}

func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[2:])
	}
	return path
}

func LoadConfig() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("cannot determine home directory: %w", err)
	}

	configPath := filepath.Join(home, ".config", "go-backup", "config.yaml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read config %s: %w", configPath, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("cannot parse config: %w", err)
	}

	if cfg.Host == "" {
		return nil, fmt.Errorf("host is required in config")
	}
	if cfg.Port == 0 {
		cfg.Port = 22
	}
	if cfg.User == "" {
		return nil, fmt.Errorf("user is required in config")
	}
	if cfg.KeyPath == "" {
		cfg.KeyPath = "~/.ssh/id_rsa"
	}
	if cfg.RemotePath == "" {
		return nil, fmt.Errorf("remote_path is required in config")
	}
	if cfg.LocalPath == "" {
		return nil, fmt.Errorf("local_path is required in config")
	}
	if cfg.Keep == 0 {
		cfg.Keep = 7
	}
	if cfg.Interval == 0 {
		cfg.Interval = 7
	}

	cfg.KeyPath = expandPath(cfg.KeyPath)
	cfg.LocalPath = expandPath(cfg.LocalPath)

	return &cfg, nil
}
