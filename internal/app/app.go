package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/lexandev/femProject/internal/api"
	"github.com/lexandev/femProject/internal/middleware"
	"github.com/lexandev/femProject/internal/store"
	"github.com/lexandev/femProject/migrations"
)

type Application struct {
	Logger         *log.Logger
	WorkoutHandler *api.WorkoutHandler
	UserHandler    *api.UserHandler
	TokenHandler   *api.TokenHandler
	Middleware     middleware.UserMiddleware
	DB             *sql.DB
}

func NewApplication() (*Application, error) {
	// config our DB
	pgDB, err := store.Open()
	if err != nil {
		return nil, err
	}

	// passing *.sql embed files
	err = store.MigrationFS(pgDB, migrations.FS, ".")
	if err != nil {
		panic(err)
	}

	// config our new logger
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	// our stores will defined here 🤨
	workoutStore := store.NewPostgresWorkoutStore(pgDB)
	userStore := store.NewPostgresUserStore(pgDB)
	tokenStore := store.NewPostgresTokenStore(pgDB)

	// our handlers will defined here
	workoutHandler := api.NewWorkoutHandler(workoutStore, logger)
	userHandler := api.NewUserHandler(userStore, logger)
	tokenHandler := api.NewTokenHandler(tokenStore, userStore, logger)

	middlewareHandler := middleware.UserMiddleware{UserStore: userStore}

	// Application struct
	app := &Application{
		Logger: logger,
		// DB
		DB: pgDB,
		// Handlers
		WorkoutHandler: workoutHandler,
		UserHandler:    userHandler,
		TokenHandler:   tokenHandler,
		// Middleware
		Middleware: middlewareHandler,
	}

	return app, nil
}

func (a Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status is available \n")
}
