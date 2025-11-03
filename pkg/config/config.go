package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config представляет конфигурацию SSH и путей
type Config struct {
	SSHHost     string `json:"ssh-host,omitempty" yaml:"ssh-host,omitempty"`
	SSHPort     string `json:"ssh-port,omitempty" yaml:"ssh-port,omitempty"`
	SSHUser     string `json:"ssh-user,omitempty" yaml:"ssh-user,omitempty"`
	SSHPassword string `json:"ssh-password,omitempty" yaml:"ssh-password,omitempty"`
	SSHKey      string `json:"ssh-key,omitempty" yaml:"ssh-key,omitempty"`
	RemoteDir   string `json:"remote-dir,omitempty" yaml:"remote-dir,omitempty"`
	LocalDir    string `json:"local-dir,omitempty" yaml:"local-dir,omitempty"`
}

// Load загружает конфигурацию из файла
func Load(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	ext := strings.ToLower(filepath.Ext(configPath))

	switch ext {
	case ".json":
		if err := json.Unmarshal(data, &config); err != nil {
			return nil, fmt.Errorf("failed to parse JSON config: %w", err)
		}
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &config); err != nil {
			return nil, fmt.Errorf("failed to parse YAML config: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported config file format: %s", ext)
	}

	return &config, nil
}

// LoadFromDefaultPaths пытается загрузить конфигурацию из стандартных путей (только JSON)
func LoadFromDefaultPaths() (*Config, error) {
	// Проверяем в текущей директории и домашней директории (только JSON)
	paths := []string{
		"./pm.config.json",
		"./config/pm.config.json",
		"~/.pm/config.json",
	}

	// Разворачиваем ~ в домашнюю директорию
	homeDir, err := os.UserHomeDir()
	if err == nil {
		for i, path := range paths {
			if strings.HasPrefix(path, "~/") {
				paths[i] = filepath.Join(homeDir, path[2:])
			}
		}
	}

	for _, path := range paths {
		if config, err := Load(path); err == nil {
			return config, nil
		}
	}

	return nil, fmt.Errorf("config file not found in default paths")
}

// Merge объединяет две конфигурации, значения из other имеют приоритет
func (c *Config) Merge(other *Config) {
	if other == nil {
		return
	}

	if other.SSHHost != "" {
		c.SSHHost = other.SSHHost
	}
	if other.SSHPort != "" {
		c.SSHPort = other.SSHPort
	}
	if other.SSHUser != "" {
		c.SSHUser = other.SSHUser
	}
	if other.SSHPassword != "" {
		c.SSHPassword = other.SSHPassword
	}
	if other.SSHKey != "" {
		c.SSHKey = other.SSHKey
	}
	if other.RemoteDir != "" {
		c.RemoteDir = other.RemoteDir
	}
	if other.LocalDir != "" {
		c.LocalDir = other.LocalDir
	}
}

// Defaults устанавливает значения по умолчанию
func (c *Config) Defaults() {
	if c.SSHPort == "" {
		c.SSHPort = "22"
	}
	if c.RemoteDir == "" {
		c.RemoteDir = "/tmp/packages"
	}
	if c.LocalDir == "" {
		c.LocalDir = "./packages"
	}
}
