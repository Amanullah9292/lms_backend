package application

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/mac/fuuast_lms/internal/bootstrap/domain"
)

type Config struct {
	Database           DatabaseConfig
	UniversityName     string
	SuperAdminID       string
	SuperAdminPassword string
}

type Result struct {
	DatabaseName          string
	Initialized           bool
	UniversityNameUpdated bool
	PasswordUpdated       bool
	Noop                  bool
}

type Service struct {
	databaseProvisioner DatabaseProvisioner
	storeFactory        BootstrapStoreFactory
	passwordHasher      PasswordHasher
}

func NewService(
	databaseProvisioner DatabaseProvisioner,
	storeFactory BootstrapStoreFactory,
	passwordHasher PasswordHasher,
) *Service {
	return &Service{
		databaseProvisioner: databaseProvisioner,
		storeFactory:        storeFactory,
		passwordHasher:      passwordHasher,
	}
}

func (s *Service) Run(
	ctx context.Context,
	config Config,
) (result Result, err error) {

	if s.databaseProvisioner == nil ||
		s.storeFactory == nil ||
		s.passwordHasher == nil {
		return result, fmt.Errorf("bootstrap dependencies are not configured")
	}

	config.UniversityName = strings.TrimSpace(config.UniversityName)
	config.SuperAdminID = strings.TrimSpace(config.SuperAdminID)

	// No input means no operation.
	if config.UniversityName == "" &&
		config.SuperAdminID == "" &&
		config.SuperAdminPassword == "" {
		result.Noop = true
		return result, nil
	}

	config.Database.Name = strings.TrimSpace(config.Database.Name)

	if err := domain.ValidateDatabaseName(config.Database.Name); err != nil {
		return result, err
	}

	if strings.TrimSpace(config.Database.Host) == "" ||
		strings.TrimSpace(config.Database.Port) == "" ||
		strings.TrimSpace(config.Database.Username) == "" ||
		strings.TrimSpace(config.Database.MaintenanceDatabase) == "" {
		return result, fmt.Errorf("database connection configuration is incomplete")
	}

	result.DatabaseName = config.Database.Name

	// 1. Check whether the target database exists.
	exists, err := s.databaseProvisioner.DatabaseExists(
		ctx,
		config.Database,
	)
	if err != nil {
		return result, fmt.Errorf("check database existence: %w", err)
	}

	// 2. An absent database requires all initial installation details.
	// Validate and hash before creating anything.
	var initial InitialInstallation

	if !exists {
		initial, err = s.prepareInitialInstallation(ctx, config)
		if err != nil {
			return result, err
		}

		if err := s.databaseProvisioner.CreateDatabase(
			ctx,
			config.Database,
		); err != nil {
			return result, fmt.Errorf("create database: %w", err)
		}
	}

	// 3. Open the target database.
	store, err := s.storeFactory.Open(ctx, config.Database)
	if err != nil {
		return result, fmt.Errorf("open bootstrap store: %w", err)
	}

	defer func() {
		if closeErr := store.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close bootstrap store: %w", closeErr)
		}
	}()

	// 4. Inspect actual installation state.
	initialized, err := store.InspectInstallation(ctx)
	if err != nil {
		return result, fmt.Errorf("inspect installation: %w", err)
	}

	// 5. First-time installation.
	if !initialized {
		// If the database already existed, validate now.
		if exists {
			initial, err = s.prepareInitialInstallation(ctx, config)
			if err != nil {
				return result, err
			}
		}

		if err := store.EnsureSchema(ctx); err != nil {
			return result, fmt.Errorf("ensure bootstrap schema: %w", err)
		}

		if err := store.Initialize(ctx, initial); err != nil {
			return result, fmt.Errorf("initialize university: %w", err)
		}

		result.Initialized = true
		result.UniversityNameUpdated = true
		result.PasswordUpdated = true

		return result, nil
	}

	// 6. Existing installations cannot change the initial admin ID.
	if config.SuperAdminID != "" {
		return result, fmt.Errorf(
			"super admin ID is immutable after installation; omit --admin-id",
		)
	}

	// 7. Prepare only explicitly requested updates.
	var updates BootstrapUpdates

	if config.UniversityName != "" {
		updates.UniversityName = &config.UniversityName
	}

	if config.SuperAdminPassword != "" {
		passwordHash, err := s.hashPassword(
			ctx,
			config.SuperAdminPassword,
		)
		if err != nil {
			return result, err
		}

		updates.SuperAdminPasswordHash = &passwordHash
	}

	if updates.UniversityName == nil &&
		updates.SuperAdminPasswordHash == nil {
		return result, nil
	}

	// 8. Apply updates without changing the admin ID.
	if err := store.ApplyUpdates(ctx, updates); err != nil {
		return result, fmt.Errorf("apply bootstrap updates: %w", err)
	}

	result.UniversityNameUpdated = updates.UniversityName != nil
	result.PasswordUpdated = updates.SuperAdminPasswordHash != nil

	return result, nil
}

func (s *Service) prepareInitialInstallation(
	ctx context.Context,
	config Config,
) (InitialInstallation, error) {

	if config.UniversityName == "" {
		return InitialInstallation{}, fmt.Errorf(
			"--university is required for initial installation",
		)
	}

	adminID, err := domain.ParseAdminID(config.SuperAdminID)
	if err != nil {
		return InitialInstallation{}, fmt.Errorf(
			"invalid --admin-id: %w",
			err,
		)
	}

	if config.SuperAdminPassword == "" {
		return InitialInstallation{}, fmt.Errorf(
			"--password is required for initial installation",
		)
	}

	passwordHash, err := s.hashPassword(
		ctx,
		config.SuperAdminPassword,
	)
	if err != nil {
		return InitialInstallation{}, err
	}

	return InitialInstallation{
		UniversityName:         config.UniversityName,
		SuperAdminID:           adminID,
		SuperAdminPasswordHash: passwordHash,
	}, nil
}

func (s *Service) hashPassword(
	ctx context.Context,
	password string,
) (string, error) {

	if utf8.RuneCountInString(password) < 12 {
		return "", fmt.Errorf(
			"password must contain at least 12 characters",
		)
	}

	hash, err := s.passwordHasher.HashPassword(ctx, password)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	if hash == "" {
		return "", fmt.Errorf("password hasher returned an empty hash")
	}

	return hash, nil
}
