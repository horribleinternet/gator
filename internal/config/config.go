package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func getConfigFilePath(fileName string) (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, fileName), nil
}

func openFile(filename string) (*os.File, error) {
	configPath, err := getConfigFilePath(filename)
	if err != nil {
		return nil, err
	}
	return os.Open(configPath)
}

func createFile(filename string) (*os.File, error) {
	configPath, err := getConfigFilePath(filename)
	if err != nil {
		return nil, err
	}
	return os.Create(configPath)
}

func Read() (Config, error) {
	file, err := openFile(configFileName)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	var config Config
	decoder := json.NewDecoder(file)
	if err = decoder.Decode(&config); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (c Config) SetUser(user string) error {
	c.CurrentUserName = user
	file, err := createFile(configFileName)
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	return encoder.Encode(c)
}
