package config

import (
	"os"
	"path/filepath"
	"encoding/json"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUsername string `json:"current_user_name"`
}

func (c Config) SetUser(user string) error {
	c.CurrentUsername = user

	bytes, err := json.Marshal(c)
	if err != nil {
		return err
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	fullPath := filepath.Join(homeDir, configFileName)

	err = os.WriteFile(fullPath, bytes, 0644)
	if err != nil {
		return err
	}

	return nil
}

func Read() (Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}
	fullPath := filepath.Join(homeDir, configFileName)

	fileContents, err := os.ReadFile(fullPath)
	if err != nil {
		return Config{}, err
	}

	var c Config
	err = json.Unmarshal(fileContents, &c)
	if err != nil {
		return Config{}, err
	}

	return c, nil
}
