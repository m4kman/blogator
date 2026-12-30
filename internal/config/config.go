package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const (
	configFileName = ".gatorconfig.json"
)

func (c *Config) SetUser(user string) error {
	configFilePath := getConfigFilePath()

	c.CurrentUserName = user

	data, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("error parsing user. error: %w", err)
	}

	err = os.WriteFile(configFilePath, data, 0o644)
	if err != nil {
		return fmt.Errorf("error writing user to config. error: %w", err)
	}

	return nil
}

func Read() (Config, error) {
	configFilePath := getConfigFilePath()

	data, err := os.ReadFile(configFilePath)
	if err != nil {
		return Config{}, fmt.Errorf("error reading config. error: %w", err)
	}

	var config Config

	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, fmt.Errorf("error parsing config. error: %w", err)
	}

	return config, nil
}

func getConfigFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("error reading home directory. error: %w", err)
	}

	configFilePath := home + "/" + configFileName

	return configFilePath
}
