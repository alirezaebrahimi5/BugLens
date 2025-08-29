package errorsvc

import "github.com/go-chi/chi/v5"

func ErrorsMux() *chi.Mux {
	mux := chi.NewRouter()

	return mux
}
