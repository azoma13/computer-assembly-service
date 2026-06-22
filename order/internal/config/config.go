package config

import (
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type (
	Config struct {
		APP      `yaml:"app"`
		HTTP     `yaml:"http"`
		Postgres `yaml:"postgres"`
		Logger   `yaml:"logger"`
		GRPC     `yaml:"grpc"`
	}

	APP struct {
		Name    string `yaml:"name" env-required:"true" env:"APP_NAME"`
		Version string `yaml:"version" env-required:"true" env:"APP_VERSION"`
	}

	HTTP struct {
		Host        string        `yaml:"host" env-default:"localhost" env:"HTTP_SERVER_HOST"`
		Port        string        `yaml:"port" env-default:"8080" env:"HTTP_SERVER_PORT"`
		Timeout     time.Duration `yaml:"timeout" env-default:"4s" env:"HTTP_SERVER_TIMEOUT"`
		IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"60s" env:"HTTP_SERVER_IDLE_TIMEOUT"`
	}

	Postgres struct {
		Host     string `yaml:"host" env-required:"true" env-default:"localhost" env:"POSTGRES_HOST"`
		Port     int    `yaml:"port" env-required:"true" env-default:"5432" env:"POSTGRES_PORT"`
		Username string `yaml:"username" env-required:"true" env-default:"postgres" env:"POSTGRES_USER"`
		Password string `yaml:"password" env-required:"true" env-default:"root" env:"POSTGRES_PASSWORD"`
		DBName   string `yaml:"db_name" env-required:"true" env:"POSTGRES_DB"`

		URL string
	}

	GRPC struct {
		ComponentAddr string `yaml:"component_addr" env-required:"true" env-default:"localhost:50051" env:"GRPC_COMPONENT_ADDR"`
		PaymentAddr   string `yaml:"payment_addr" env-required:"true" env-default:"localhost:50052" env:"GRPC_PAYMENT_ADDR"`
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

	cfg.Postgres.URL = fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Username,
		cfg.Password,
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.DBName,
	)

	return &cfg, nil
}
