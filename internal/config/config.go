package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbURL string `json:"db_url"`
	User  string `json:"current_user_name"`
}

func Read() (Config, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return Config{}, fmt.Errorf("failed to get user home dir: %w", err)
	}

	fcontents, err := os.ReadFile(filepath.Join(dir, configFileName))
	if err != nil {
		return Config{}, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	err = json.NewDecoder(bytes.NewReader(fcontents)).Decode(&config)
	if err != nil {
		return Config{}, fmt.Errorf("failed to decode config file: %w", err)
	}

	return config, nil
}

func (c *Config) SetUser(user string) error {
	c.User = user

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get user home dir: %w", err)
	}

	file, err := os.OpenFile(filepath.Join(homeDir, configFileName), os.O_RDWR|os.O_TRUNC, 0644)

	err = json.NewEncoder(file).Encode(c)
	if err != nil {
		return fmt.Errorf("failed to encode config file: %w", err)
	}

	return nil
}
