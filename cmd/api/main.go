package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	campushttp "github.com/mac/fuuast_lms/internal/modules/campus/adapters/http"
	campusapi "github.com/mac/fuuast_lms/internal/modules/campus/adapters/http/generated"
	campusmock "github.com/mac/fuuast_lms/internal/modules/campus/adapters/mock"
	campusapp "github.com/mac/fuuast_lms/internal/modules/campus/application"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func main() {
	// 1. Initialize mock infrastructure.
	campusRepository := campusmock.NewRepository()
	passwordHasher := campusmock.NewPasswordHasher()

	// 2. Initialize application service.
	campusService := campusapp.NewService(
		campusRepository,
		passwordHasher,
	)

	// 3. Initialize HTTP handler.
	campusHandler := campushttp.NewHandler(
		campusService,
	)

	// 4. Initialize Chi router.
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	// Health endpoint.
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(HealthResponse{
			Status: "ok",
		}); err != nil {
			log.Printf("Health response error: %v", err)
		}
	})

	// 5. Register generated Campus routes.
	apiHandler := campusapi.HandlerFromMux(
		campusHandler,
		router,
	)

	// 6. Start HTTP server.
	server := &http.Server{
		Addr:              ":8080",
		Handler:           apiHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("University LMS API starting")
	log.Println("Campus module: MOCK")
	log.Println("Registered: GET, POST /api/v1/campuses")
	log.Println("Registered: GET, PATCH /api/v1/campuses/{campusID}")
	log.Println("Listening on :8080")

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
