package internal

import (
	"auth_test/configs"
	"auth_test/internal/handlers/login"
	"auth_test/internal/handlers/verify"
	"auth_test/internal/middleware/logging"
	"auth_test/internal/middleware/timeout"
	"auth_test/internal/service"
	"github.com/rs/zerolog"
	"net/http"
	"strconv"
)

type App struct {
	LoginHandler  http.Handler
	VerifyHandler http.Handler
	Cfg           *configs.Config
}

func NewApp(userService service.UserService, cfg *configs.Config) App {
	verifyHandler := &verify.VerifyHandler{
		UserService: userService,
	}
	loginHandler := &login.LoginHandler{
		UserService: userService,
	}

	startApp := App{loginHandler, verifyHandler, cfg}
	return startApp
}

func NewServer(baseLogger zerolog.Logger, app *App) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/login", timeout.TimeoutMiddleware(app.LoginHandler, app.Cfg.RequestTimeout).ServeHTTP)
	mux.HandleFunc("/verify", timeout.TimeoutMiddleware(app.VerifyHandler, app.Cfg.RequestTimeout).ServeHTTP)

	handler := logging.Logging(baseLogger)(mux)

	srv := &http.Server{
		Addr:         ":" + strconv.Itoa(app.Cfg.Port), // порт, на котором слушаем
		Handler:      handler,                          // наш mux с маршрутами
		ReadTimeout:  app.Cfg.ReadTimeout,
		WriteTimeout: app.Cfg.WriteTimeout,
		IdleTimeout:  app.Cfg.IdleTimeout,
	}
	return srv
}
