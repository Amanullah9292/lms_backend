package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/mac/fuuast_lms/internal/bootstrap/adapters/postgres"
	"github.com/mac/fuuast_lms/internal/bootstrap/application"
)

const (
	databaseName         = "fuuast_lms"
	defaultMigrationsDir = "migrations"
)

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func main() {
	// Runtime installation arguments.
	university := flag.String(
		"university",
		"",
		"University name",
	)

	email := flag.String(
		"email",
		"",
		"Initial Super Admin email",
	)

	password := flag.String(
		"password",
		"",
		"Super Admin password",
	)

	flag.Parse()

	if flag.NArg() > 0 {
		log.Fatal("unexpected positional arguments")
	}

	// Exit immediately when no options are provided.
	if *university == "" &&
		*email == "" &&
		*password == "" {
		log.Println("No bootstrap arguments supplied.")
		log.Println("Nothing to do. Exiting.")
		return
	}

	config := application.Config{
		Database: application.DatabaseConfig{
			Host:                envOr("DB_HOST", "localhost"),
			Port:                envOr("DB_PORT", "5432"),
			Username:            envOr("DB_USER", "university_app"),
			Password:            os.Getenv("DB_PASSWORD"),
			MaintenanceDatabase: envOr("DB_MAINTENANCE_DATABASE", "postgres"),
			SSLMode:             envOr("DB_SSLMODE", "disable"),
			Name:                envOr("DB_NAME", databaseName),
		},
		UniversityName:     *university,
		SuperAdminEmail:    *email,
		SuperAdminPassword: *password,
	}

	service := application.NewService(
		postgres.NewProvisioner(),
		postgres.NewStoreFactory(envOr("MIGRATIONS_DIR", defaultMigrationsDir)),
		postgres.NewBcryptHasher(),
	)

	result, err := service.Run(context.Background(), config)
	if err != nil {
		log.Fatalf("Bootstrap failed: %v", err)
	}

	log.Println("--------------------------------")
	log.Println("BOOTSTRAP COMPLETED")
	log.Println("--------------------------------")

	log.Printf("Database: %s", result.DatabaseName)
	log.Printf("Initial installation: %t", result.Initialized)
	log.Printf("University updated: %t", result.UniversityNameUpdated)
	log.Printf("Password updated")
}
