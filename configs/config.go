package configs

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog/log"
	"time"
)

type Config struct {
	AppName        string        `envconfig:"APP_NAME"`
	JwtSecret      string        `envconfig:"JWT_SECRET"`
	Port           int           `envconfig:"PORT"`
	DSN            string        `envconfig:"DSN"`
	ReadTimeout    time.Duration `envconfig:"HTTP_READ_TIMEOUT"`
	WriteTimeout   time.Duration `envconfig:"HTTP_WRITE_TIMEOUT"`
	IdleTimeout    time.Duration `envconfig:"HTTP_IDLE_TIMEOUT"`
	RequestTimeout time.Duration `envconfig:"HTTP_REQUEST_TIMEOUT"`
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Error().Err(err).Msg("Error loading .env file")
	}
	var cfg Config

	// Считываем данные из .env файла в переменные
	if err := envconfig.Process("", &cfg); err != nil {
		log.Error().Err(err).Msg("Error reading .env file into config")
		return nil, err
	}

	return &cfg, nil
}
