package config

import (
	"fmt"
	"os"
	"time"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	App struct {
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
	} `yaml:"app"`
	Log struct {
		Level string `yaml:"level"`
	} `yaml:"log"`
	Database struct {
		Host         string        `yaml:"host"`
		Port         string        `yaml:"port"`
		User         string        `yaml:"user"`
		Password     string        `yaml:"password"`
		DatabaseName string        `yaml:"database_name"`
		MaxConns     int32         `yaml:"max_conns"`
		MinConns     int32         `yaml:"min_conns"`
		MaxIdleConns time.Duration `yaml:"max_idle_conns"`
		MaxLifeTime  time.Duration `yaml:"max_life_time"`
	} `yaml:"database"`
	Http struct {
		Port         string        `yaml:"port"`
		IdleTimeout  time.Duration `yaml:"idle_timeout"`
		ReadTimeout  time.Duration `yaml:"read_timeout"`
		WriteTimeout time.Duration `yaml:"write_timeout"`
	} `yaml:"http"`
	JWT struct {
		Secret     string        `yaml:"secret"`
		ExpAccess  time.Duration `yaml:"expAccess"`
		ExpRefresh time.Duration `yaml:"expRefresh"`
	} `yaml:"jwt"`
	SHA256 struct {
		Salt string `yaml:"salt"`
	} `yaml:"sha-256"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config

	if err := yaml.Load(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return &cfg, nil
}
