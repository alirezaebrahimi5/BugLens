package config

import (
	"errors"
	"github.com/goccy/go-yaml"
	"log"
	"os"
)

// Load Loading the config
func Load(configPath string) (*Config, error) {
	// open config file
	file, err := os.Open(configPath)
	if err != nil {
		return nil, errors.Join(err, errors.New("failed to open config file "+configPath))
	}

	defer func() {
		if err := file.Close(); err != nil {
			log.Fatal(err)
		}
	}()

	// get file stat to get file size
	fi, err := file.Stat()
	if err != nil {
		return nil, err
	}

	byteBuffer := make([]byte, fi.Size())
	_, err = file.Read(byteBuffer)
	if err != nil {
		return nil, err
	}

	// load the yaml file into the configs struct
	config := new(Config)
	err = yaml.Unmarshal(byteBuffer, config)
	if err != nil {
		return nil, err
	}

	return config, nil
}
