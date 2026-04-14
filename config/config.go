package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	IMAPHost       string `json:"imap_host"`
	IMAPPort       int    `json:"imap_port"`
	Username       string `json:"username"`
	Password       string `json:"password"`
	SenderFilter   string `json:"sender_filter"`
	SubjectFilter  string `json:"subject_filter"`
	OutputPath     string `json:"output_path"`
	OracleUser     string `json:"oracle_user"`
	OraclePassword string `json:"oracle_password"`
	OracleHost     string `json:"oracle_host"`
	OraclePort     string `json:"oracle_port"`
	OracleService  string `json:"oracle_service"`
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
