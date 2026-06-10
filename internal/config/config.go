package config

import (
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	App struct {
		Port        int    `env:"PORT" envDefault:"8080"`
		Environment string `env:"ENV" envDefault:"dev"`
	} `envPrefix:"APP_"`

	JWT struct {
		AccessSecret  string        `env:"ACCESS_SECRET"`
		AccessExpire  time.Duration `env:"ACCESS_EXPIRE" envDefault:"1h"`
		RefreshSecret string        `env:"REFRESH_SECRET"`
		RefreshExpire time.Duration `env:"REFRESH_EXPIRE" envDefault:"720h"`
	} `envPrefix:"JWT_"`

	Postgres struct {
		User     string `env:"USER"`
		Password string `env:"PASSWORD"`
		DBName   string `env:"DBNAME"`
		Host     string `env:"HOST"`
		Port     string `env:"PORT"`
		SSLMode  string `env:"SSLMODE"`
		URL      string `env:"URL"`
	} `envPrefix:"POSTGRES_"`
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil

}
