package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/mac/fuuast_lms/internal/bootstrap/adapters/mock"
	"github.com/mac/fuuast_lms/internal/bootstrap/application"
)

const databaseName = "fuuast_lms"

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

	adminID := flag.String(
		"admin-id",
		"",
		"Initial Super Admin ID (first installation only)",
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
		*adminID == "" &&
		*password == "" {
		log.Println("No bootstrap arguments supplied.")
		log.Println("Nothing to do. Exiting.")
		return
	}

	config := application.Config{
		Database: application.DatabaseConfig{
			Host:                envOr("DB_HOST", "db"),
			Port:                envOr("DB_PORT", "5432"),
			Username:            envOr("DB_USER", "university_app"),
			Password:            os.Getenv("DB_PASSWORD"),
			MaintenanceDatabase: envOr("DB_MAINTENANCE_DATABASE", "postgres"),
			SSLMode:             envOr("DB_SSLMODE", "disable"),
			Name:                databaseName,
		},
		UniversityName:     *university,
		SuperAdminID:       *adminID,
		SuperAdminPassword: *password,
	}

	service := application.NewService(
		mock.NewDatabaseProvisioner(),
		mock.NewStoreFactory(),
		mock.NewPasswordHasher(),
	)

	result, err := service.Run(context.Background(), config)
	if err != nil {
		log.Fatalf("Bootstrap failed: %v", err)
	}

	log.Println("--------------------------------")
	log.Println("BOOTSTRAP COMPLETED - MOCK MODE")
	log.Println("--------------------------------")

	log.Printf("Database: %s", result.DatabaseName)
	log.Printf("Initial installation: %t", result.Initialized)
	log.Printf("University updated: %t", result.UniversityNameUpdated)
	log.Printf("Password updated: %t", result.PasswordUpdated)

	log.Println("No persistent database changes were made.")
}
