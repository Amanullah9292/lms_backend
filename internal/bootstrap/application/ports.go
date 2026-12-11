package application

import (
	"context"

	"github.com/mac/fuuast_lms/internal/bootstrap/domain"
)

// DatabaseConfig contains infrastructure connection details.
// The target database name is fixed by the bootstrap executable.
type DatabaseConfig struct {
	Host                string
	Port                string
	Username            string
	Password            string
	MaintenanceDatabase string
	SSLMode             string
	Name                string
}

// DatabaseProvisioner checks and creates the target database.
type DatabaseProvisioner interface {
	DatabaseExists(
		ctx context.Context,
		config DatabaseConfig,
	) (bool, error)

	CreateDatabase(
		ctx context.Context,
		config DatabaseConfig,
	) error
}

// BootstrapStoreFactory opens a connection to the target database.
type BootstrapStoreFactory interface {
	Open(
		ctx context.Context,
		config DatabaseConfig,
	) (BootstrapStore, error)
}

// InitialInstallation contains immutable initial setup information.
type InitialInstallation struct {
	UniversityName         string
	SuperAdminID           domain.AdminID
	SuperAdminPasswordHash string
}

// BootstrapUpdates contains only fields that can be updated.
//
// SuperAdminID is deliberately excluded.
type BootstrapUpdates struct {
	UniversityName         *string
	SuperAdminPasswordHash *string
}

// BootstrapStore manages the installation state.
type BootstrapStore interface {
	// Returns false if the bootstrap schema or installation
	// has not yet been initialized.
	InspectInstallation(ctx context.Context) (bool, error)

	EnsureSchema(ctx context.Context) error

	// Performs the initial installation atomically.
	Initialize(
		ctx context.Context,
		installation InitialInstallation,
	) error

	// Applies only the explicitly supplied changes.
	ApplyUpdates(
		ctx context.Context,
		updates BootstrapUpdates,
	) error

	Close() error
}

// PasswordHasher abstracts password hashing.
type PasswordHasher interface {
	HashPassword(ctx context.Context, password string) (string, error)
}
