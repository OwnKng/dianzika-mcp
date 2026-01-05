package main

import (
	"flag"
	"fmt"
	"time"

	"net/http"

	"github.com/ownkng/dianzika/internal/api"
)

func main() {
	var port int
	flag.IntVar(&port, "port", 4321, "server port")
	flag.Parse()

	app, err := api.NewApiHandler()

	if err != nil {
		panic(err)
	}

	r := api.CreateRoutes(app)

	app.Logger.Printf("We are running on port %d\n", port)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      r,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	err = server.ListenAndServe()

	if err != nil {
		app.Logger.Fatal(err)
	}

}
