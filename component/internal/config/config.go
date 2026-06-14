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
		Mongo  `yaml:"mongo"`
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

	Mongo struct {
		URI string `yaml:"uri" env-required:"true" env:"MONGO_URI"`

		Username string `yaml:"username" env-required:"true" env:"MONGO_USERNAME"`
		Password string `yaml:"password" env-required:"true" env:"MONGO_PASSWORD"`
		Host     string `yaml:"host" env-required:"true" env:"MONGO_HOST"`
		Port     string `yaml:"port" env-required:"true" env:"MONGO_PORT"`
		DB       string `yaml:"db" env-required:"true" env:"MONGO_DB"`

		MaxPollSize uint64 `yaml:"max_pool_size" env-required:"true" env:"MONGO_MAX_POOL_SIZE"`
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
