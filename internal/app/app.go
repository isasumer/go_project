package app

import (
	"database/sql"
	"fmt"
	"goProject/internal/api"
	"goProject/internal/migrations"
	"goProject/internal/store"
	"log"
	"net/http"
	"os"
)

type Application struct {
	Logger         *log.Logger
	WorkoutHandler *api.WorkoutHandler
	DB             *sql.DB
}

func NewApplication() (*Application, error) {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	pdDB, err := store.Open()
	if err != nil {
		panic(err)
	}

	err = store.MigrateFS(pdDB, migrations.FS, ".")
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}
	//our store will go here
	workoutStore := store.NewPostgresWorkoutStore(pdDB)
	//our handler will go here
	workoutHandler := api.NewWorkoutHandler(workoutStore)

	app := &Application{
		Logger:         logger,
		WorkoutHandler: workoutHandler,
		DB:             pdDB,
	}
	return app, nil
}

func (a *Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status: OK")
}
