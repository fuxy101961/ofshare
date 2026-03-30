package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Admin    AdminConfig    `yaml:"admin"`
	Storage  StorageConfig  `yaml:"storage"`
	JWT      JWTConfig      `yaml:"jwt"`
	Database DatabaseConfig `yaml:"database"`
}

type ServerConfig struct {
	Host    string `yaml:"host"`
	Port    int    `yaml:"port"`
	BaseURL string `yaml:"base_url"`
}

type AdminConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type StorageConfig struct {
	UploadDir   string `yaml:"upload_dir"`
	MaxFileSize int64  `yaml:"max_file_size"`
}

type JWTConfig struct {
	Secret      string `yaml:"secret"`
	ExpireHours int    `yaml:"expire_hours"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

var C Config

func Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(data, &C); err != nil {
		return err
	}
	if C.Server.Port == 0 {
		C.Server.Port = 8080
	}
	if C.Storage.UploadDir == "" {
		C.Storage.UploadDir = "./uploads"
	}
	if C.Storage.MaxFileSize == 0 {
		C.Storage.MaxFileSize = 100 * 1024 * 1024
	}
	if C.JWT.ExpireHours == 0 {
		C.JWT.ExpireHours = 24
	}
	if C.Database.Path == "" {
		C.Database.Path = "./ofshare.db"
	}
	return nil
}
