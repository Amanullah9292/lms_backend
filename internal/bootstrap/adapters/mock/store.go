package mock

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/mac/fuuast_lms/internal/bootstrap/application"
	"github.com/mac/fuuast_lms/internal/bootstrap/domain"
)

type StoreFactory struct {
	store *Store
}

type Store struct {
	mu sync.Mutex

	schemaReady    bool
	initialized    bool
	universityName string

	superAdminID domain.AdminID
	passwordHash string
}

func NewStoreFactory() *StoreFactory {
	return &StoreFactory{
		store: &Store{},
	}
}

func (f *StoreFactory) Open(
	ctx context.Context,
	config application.DatabaseConfig,
) (application.BootstrapStore, error) {

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	log.Printf("[MOCK] Opening database: %s", config.Name)

	return f.store, nil
}

func (s *Store) InspectInstallation(
	ctx context.Context,
) (bool, error) {

	if err := ctx.Err(); err != nil {
		return false, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	return s.initialized, nil
}

func (s *Store) EnsureSchema(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.schemaReady {
		return nil
	}

	s.schemaReady = true

	log.Println("[MOCK] Bootstrap schema would be created")

	return nil
}

func (s *Store) Initialize(
	ctx context.Context,
	installation application.InitialInstallation,
) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.schemaReady {
		return fmt.Errorf("bootstrap schema is not ready")
	}

	if s.initialized {
		return fmt.Errorf("installation already initialized")
	}

	s.universityName = installation.UniversityName
	s.superAdminID = installation.SuperAdminID
	s.passwordHash = installation.SuperAdminPasswordHash
	s.initialized = true

	log.Println("[MOCK] Initial university configuration saved")
	log.Printf("[MOCK] Super Admin created: %s", s.superAdminID)

	return nil
}

func (s *Store) ApplyUpdates(
	ctx context.Context,
	updates application.BootstrapUpdates,
) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.initialized {
		return fmt.Errorf("installation has not been initialized")
	}

	if updates.UniversityName != nil {
		s.universityName = *updates.UniversityName
		log.Println("[MOCK] University name updated")
	}

	if updates.SuperAdminPasswordHash != nil {
		s.passwordHash = *updates.SuperAdminPasswordHash
		log.Println("[MOCK] Super Admin password updated")
	}

	// Super Admin ID is intentionally never modified.

	return nil
}

func (s *Store) Close() error {
	log.Println("[MOCK] Bootstrap store closed")
	return nil
}
