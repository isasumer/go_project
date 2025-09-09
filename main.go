package main

import (
	"flag"
	"fmt"
	"goProject/internal/app"
	"goProject/internal/routes"
	"net/http"
	"time"
)

func main() {

	var port int

	flag.IntVar(&port, "port", 8081, "gı backend server port")
	flag.Parse()

	app, err := app.NewApplication()

	if err != nil {
		panic(err)
	}

	defer app.DB.Close()
	r := routes.SetupRoutes(app)
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      r,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	app.Logger.Printf("Server is running on port %d", port)
	err = server.ListenAndServe()
	// os.Getenv("PORT")
	if err != nil {
		app.Logger.Println("Error starting server", err)
	}
}

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status: OK")
}
