package config

import (
	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	App struct {
		Port        int    `env:"PORT" envDefault:"8080"`
		Environment string `env:"ENV" envDefault:"dev"`
	} `envPrefix:"APP_"`
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil

}
