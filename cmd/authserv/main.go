package main

import (
	"auth_test/configs"
	"auth_test/internal"
	"auth_test/internal/service"
	user "auth_test/internal/store"
	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog"
	"os"
)

func main() {
	// ctx := context.Background()

	log := zerolog.New(os.Stdout).With().Timestamp().Logger()

	// Загружаем конфиг
	config, err := configs.LoadConfig("viper")
	if err != nil {
		log.Fatal().Msg("failed to load config")
		return
	}
	log.Info().Msg("config loaded")

	conn, err := sql.Open("pgx", config.DSN)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	log.Info().Msg("connected to database")

	// отдельный файл
	if err = goose.Up(conn, "./migrations"); err != nil {
		log.Fatal().Err(err).Msg("failed to migrate database")
	}

	defer func(conn *sql.DB) {
		if err = conn.Close(); err != nil {
			log.Fatal().Err(err).Msg("failed to close connection")
		}
	}(conn)

	newStore := user.NewPostgresUserStore(conn)

	userService := service.NewUserService(newStore, []byte(config.JwtSecret))

	app := internal.NewApp(userService, config)

	srv := internal.NewServer(log, &app)

	log.Info().Str("PORT", srv.Addr).Msg("starting server")
	if err = srv.ListenAndServe(); err != nil {
		log.Fatal().Err(err).Msg("server stopped")
	}
}
