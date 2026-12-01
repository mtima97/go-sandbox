package config

import (
	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Cfg struct {
	AppPort        string   `env:"APP_PORT" envDefault:":8080"`
	AllowedOrigins []string `env:"ALLOWED_ORIGINS"`
	DataSourceName string   `env:"DATA_SOURCE_NAME,required"`
}

func Load() (Cfg, error) {
	_ = godotenv.Load()

	var cfg Cfg

	if err := env.Parse(&cfg); err != nil {
		return Cfg{}, err
	}

	return cfg, nil
}
