package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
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
	mux.HandleFunc("POST /project", func(w http.ResponseWriter, r *http.Request) {
		var synErr *jsontext.SyntacticError
		var semErr *json.SemanticError

		if err := generatorHandler.GenerateProject(w, r); err != nil {
			if errors.As(err, &synErr) || errors.As(err, &semErr) {
				slog.Warn("An client error has ocurred", "error", err.Error())
				http.Error(w, "Failed to parse request", http.StatusBadRequest)
				return
			}

			slog.Error("An unexpected error has ocurred", "error", err.Error())
			http.Error(w, "An unexpected error has ocurred", http.StatusInternalServerError)
		}
	})

	svr := http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler: mux,
	}

	if err := svr.ListenAndServe(); err != nil {
		panic(err)
	}
}
