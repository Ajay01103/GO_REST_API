package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Ajay01103/goAPI/internals/api"
	"github.com/Ajay01103/goAPI/internals/middleware"
	"github.com/Ajay01103/goAPI/internals/store"
	"github.com/Ajay01103/goAPI/migrations"
)

type Application struct {
	Logger *log.Logger
	UserHandler    *api.UserHandler
	WorkoutHandler *api.WorkoutHandler
	Middleware     middleware.UserMiddleware
	DB *sql.DB
}

func NewApplication() (*Application, error) {
	pgDB, err := store.Open()

	if err != nil {
		return nil, err
	}

	err = store.MigrateFS(pgDB, migrations.FS, ".")

	if err != nil {
		panic(err)
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	// our store will go here
	userStore := store.NewPostgresUserStore(pgDB)
	workoutStore := store.NewPostgresWorkoutStore(pgDB)

	// handlers will go here
	userHandler := api.NewUserHandler(userStore, logger)
	workoutHandler := api.NewWorkoutHandler(workoutStore, logger)
	middlewareHandler := middleware.UserMiddleware{UserStore: userStore}

	app := &Application{
		Logger: logger,
		UserHandler:    userHandler,
		WorkoutHandler: workoutHandler,
		Middleware:     middlewareHandler,
		DB: pgDB,
	}

	return app, nil
}

func (a *Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status is available")
}