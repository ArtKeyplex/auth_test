package configs

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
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

func LoadConfig(packageName string) (*Config, error) {
	var cfg Config

	if err := godotenv.Load(); err != nil {
		log.Fatal().Err(err).Msg("Error loading .env file")
	}

	switch packageName {

	case "viper":
		// Создаем viper инстанс
		v := viper.New()
		// Далее указываем дефолтные значения
		v.SetDefault("PORT", 8080)

		// Загружаем конфигурационный файл (в нашем случае его нет)
		// v.SetConfigName("config")
		// v.SetConfigType("yaml")
		// v.AddConfigPath(".")

		// И читаем из него значения
		// if err := v.ReadInConfig(); err != nil {
		//     log.Fatal()

		// Переопределяем значения переменными окружения
		v.AutomaticEnv()

		// Записываем наши значения
		cfg.AppName = v.GetString("APP_NAME")
		cfg.JwtSecret = v.GetString("JWT_SECRET")
		cfg.Port = v.GetInt("PORT")
		cfg.DSN = v.GetString("DSN")
		cfg.ReadTimeout = v.GetDuration("HTTP_READ_TIMEOUT")
		cfg.WriteTimeout = v.GetDuration("HTTP_WRITE_TIMEOUT")
		cfg.IdleTimeout = v.GetDuration("HTTP_IDLE_TIMEOUT")
		cfg.RequestTimeout = v.GetDuration("HTTP_REQUEST_TIMEOUT")

	default:
		if err := envconfig.Process("", &cfg); err != nil {
			log.Fatal().Err(err).Msg("Error reading .env file into config")
			return nil, err
		}
	}
	return &cfg, nil
}
