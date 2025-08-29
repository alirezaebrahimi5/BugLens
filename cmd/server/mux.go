package main

import (
	"BugLens/internal/application/errorsvc"
	"github.com/go-chi/chi/v5"
)

func NewMux() *chi.Mux {
	cmux := chi.NewMux()

	errorsMux := errorsvc.ErrorsMux()
	cmux.Mount("api/errors", errorsMux)

	return cmux
}
