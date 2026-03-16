package main

import (
	"errors"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
	"lewisdukelow.com/cbf-journal/dao"
	"lewisdukelow.com/cbf-journal/handlers/auth"
	"lewisdukelow.com/cbf-journal/handlers/entry"
	"lewisdukelow.com/cbf-journal/handlers/story"
	authmiddleware "lewisdukelow.com/cbf-journal/middleware"
	"lewisdukelow.com/cbf-journal/utils"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(fmt.Sprintf("No .env file loaded: %v", err))
	}

	db, err := dao.NewDB(os.Getenv("DB_CONN"))
	if err != nil {
		panic(fmt.Sprintf("Error connecting to database: %v", err))
	}
	defer db.Close()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(authmiddleware.CORSMiddleware)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Journal API 👋"))
	})

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", errorHandler(auth.RegisterUserHandler))
		r.Post("/login", errorHandler(auth.LoginUserHandler))
		r.With(authmiddleware.AuthMiddleware).Get("/me", errorHandler(auth.MeHandler))
		r.With(authmiddleware.AuthMiddleware).Post("/logout", errorHandler(auth.LogoutHandler))
	})

	r.Route("/entry", func(r chi.Router) {
		r.Use(authmiddleware.AuthMiddleware)
		r.Post("/create", errorHandler(entry.CreateEntryHandler))
		r.Get("/list", errorHandler(entry.ListEntriesHandler))
		r.Get("/{id}", errorHandler(entry.GetEntryHandler))
	})

	r.Route("/story", func(r chi.Router) {
		r.Use(authmiddleware.AuthMiddleware)
		r.Post("/create", errorHandler(story.CreateStoryHandler))
		r.Get("/{id}", errorHandler(story.GetStoryHandler))
	})

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}

	log.Printf("Listening on %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal(fmt.Sprintf("Server stopped: %v", err))
	}
}

func errorHandler(f func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			var httpErr *utils.HTTPError
			if errors.As(err, &httpErr) {
				log.Println(httpErr.Error())
				http.Error(w, httpErr.Error(), httpErr.Status)
				return
			}

			log.Println(err.Error())
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
	}
}
