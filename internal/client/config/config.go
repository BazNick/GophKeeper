// Package config предоставляет управление конфигурацией для клиента GophKeeper.
// Обрабатывает загрузку и сохранение конфигурации и учетных данных клиента.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config содержит конфигурацию клиента
type Config struct {
	ServerAddress string `json:"server_address"`
	Token         string `json:"token,omitempty"`
	UserID        string `json:"user_id,omitempty"`
}

const (
	configDirName  = ".gophkeeper"
	configFileName = "config.json"
)

// Load загружает конфигурацию клиента из файла конфигурации
func Load() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return &Config{
			ServerAddress: "localhost:50051",
		}, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

// Save сохраняет конфигурацию клиента в файл конфигурации
func (c *Config) Save() error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	return filepath.Join(homeDir, configDirName, configFileName), nil
}

func (c *Config) IsAuthenticated() bool {
	return c.Token != "" && c.UserID != ""
}
