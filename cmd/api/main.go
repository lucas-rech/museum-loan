package main

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	artifactcontroller "github.com/lucas-rech/museum-loan/internal/artifact/controllers"
	loancontroller "github.com/lucas-rech/museum-loan/internal/loan/controllers"
	usercontroller "github.com/lucas-rech/museum-loan/internal/user/controllers"
)

func main() {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	userController := usercontroller.NewUserController()
	artifactController := artifactcontroller.NewArtifactController()
	loanController := loancontroller.NewLoanController()

	userController.RegisterRoutes(r)
	artifactController.RegisterRoutes(r)
	loanController.RegisterRoutes(r)

	s := http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  5 * time.Minute,
		WriteTimeout: 5 * time.Minute,
		IdleTimeout:  10 * time.Minute,
	}

	if err := s.ListenAndServe(); err != nil {
		panic(err)
	}
}
