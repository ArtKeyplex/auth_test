package user

import (
	"auth_test/configs"
	"auth_test/internal/service"
	"database/sql"
	"errors"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

type PostgresUserStore struct {
	db *sql.DB
}

func NewPostgresUserStore(db *sql.DB) *PostgresUserStore {
	return &PostgresUserStore{db: db}
}

func (ps *PostgresUserStore) Get(login string) (*service.User, error) {
	log.Info().Msg("starting get user by login")
	var user service.User
	var id int
	query := "SELECT * FROM users WHERE login = $1"
	err := ps.db.QueryRow(query, login).
		Scan(&id, &user.Login, &user.Password)
	if err != nil {
		log.Info().Err(err).Msg("error getting user by login")
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.ErrUserNotFound
		}
		// коннекшен не надо !!! метрики, health checker
		
		return nil, service.ErrInternal
	}
	log.Info().Msg("success getting user by login")
	return &user, nil
}

func (ps *PostgresUserStore) AddUser(db *sql.DB, login string, password string) (bool, error) {
	log.Info().Msg("adding user")
	query := `INSERT INTO users (login, password) VALUES ($1, $2)`
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	_, err = db.Exec(query, login, hashedPassword)
	if err != nil {
		log.Error().Err(err).Msg("error adding user")
		return false, service.ErrInternal
	}
	log.Info().Msg("successfully added user")
	return true, nil
}

func ConnectDb(cfg *configs.Config) (*sql.DB, error) {
	conn, err := sql.Open("pgx", cfg.DSN)
	if err != nil {
		return nil, service.ErrInternal
	}
	return conn, nil
}
