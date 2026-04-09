package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	IMAPHost      string `json:"imap_host"`
	IMAPPort      int    `json:"imap_port"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	SenderFilter  string `json:"sender_filter"`
	SubjectFilter string `json:"subject_filter"`
	OutputPath    string `json:"output_path"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var config Config

	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, err
	}

	return config, nil
}
