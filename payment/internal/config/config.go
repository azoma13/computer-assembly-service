package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type (
	Config struct {
		APP    `yaml:"app"`
		GRPC   `yaml:"grpc"`
		Logger `yaml:"logger"`
	}

	APP struct {
		Name    string `yaml:"name" env-required:"true" env:"APP_NAME"`
		Version string `yaml:"version" env-required:"true" env:"APP_VERSION"`
	}

	GRPC struct {
		Host string `yaml:"host" env-required:"true" env:"GRPC_HOST"`
		Port string `yaml:"port" env-required:"true" env:"GRPC_PORT"`
		Addr string `yaml:"addr" env-required:"true" env:"GRPC_ADDR"`
	}

	Logger struct {
		Env      string `yaml:"env" env-required:"true" env:"LOGGER_ENV"`
		Level    string `yaml:"level" env-required:"true" env:"LOGGER_LEVEL"`
		FilePath string `yaml:"file_path" env-required:"true" env:"LOGGER_FILE_PATH"`
	}
)

func New(configPath string) (*Config, error) {
	cfg := Config{}

	err := godotenv.Load()
	if err != nil {
		return &Config{}, fmt.Errorf("unable to load .env file: %s", err)
	}

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		return &Config{}, fmt.Errorf("error read config file: %w", err)
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return &Config{}, fmt.Errorf("cannot read env: %s", err)
	}

	return &cfg, nil
}
