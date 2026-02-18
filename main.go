package main

import (
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"lewisdukelow.com/cbf-journal/dao"
	"lewisdukelow.com/cbf-journal/handlers/auth"
	"lewisdukelow.com/cbf-journal/handlers/entry"
	authmiddleware "lewisdukelow.com/cbf-journal/middleware"
	"log"
	"net/http"
	"os"
)

func main() {
	if err := godotenv.Load(); err != nil {
		panic(fmt.Sprintf("Error loading .env file: %v", err))
	}

	db, err := dao.NewDB(os.Getenv("DB_CONN"))
	if err != nil {
		panic(fmt.Sprintf("Error connecting to database: %v", err))
	}
	defer db.Close()

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Journal API 👋"))
	})

	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", errorHandler(auth.LoginUserHandler))
	})

	r.Route("/entry", func(r chi.Router) {
		r.Use(authmiddleware.AuthMiddleware)
		r.Post("/create", errorHandler(entry.CreateEntryHandler))
	})

	http.ListenAndServe(os.Getenv("PORT"), r)
}

func errorHandler(f func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			log.Println(err.Error())
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
