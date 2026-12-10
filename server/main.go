package main

import (
	"fmt"
	"net/http"

	"github.com/m-bromo/go-initializr/config"
	"github.com/m-bromo/go-initializr/internal/generator"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	generatorHandler, err := generator.NewGeneratorHandler()
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /project", generatorHandler.GenerateProject)

	svr := http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler: mux,
	}

	if err := svr.ListenAndServe(); err != nil {
		panic(err)
	}
}
