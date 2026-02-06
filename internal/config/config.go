package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	DbUrl           string `json:"dbUrl"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() (Config, error) {
	homeDir, homeDirError := os.UserHomeDir()

	if homeDirError != nil {
		return Config{}, homeDirError
	}

	jsonFile, err := os.Open(homeDir + "/.gatorconfig.json")

	if err != nil {
		fmt.Println(err)
		return Config{}, err
	}

	defer jsonFile.Close()

	var config Config

	decoder := json.NewDecoder(jsonFile)

	err = decoder.Decode(&config)

	if err != nil {
		return Config{}, err
	}

	return config, nil
}

func (config *Config) SetUser(username string) error {
	homeDir, homeDirError := os.UserHomeDir()

	if homeDirError != nil {
		return homeDirError
	}

	config.CurrentUserName = username

	jsonString, err := json.Marshal(config)

	if err != nil {
		return err
	}

	fullGatorPath := homeDir + "/.gatorconfig.json"

	writeErr := os.WriteFile(fullGatorPath, jsonString, 0644)

	if writeErr != nil {
		return writeErr
	}

	return nil
}
