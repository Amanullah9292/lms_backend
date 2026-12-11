package mock

import (
	"context"
	"log"
	"sync"

	"github.com/mac/fuuast_lms/internal/bootstrap/application"
)

type DatabaseProvisioner struct {
	mu        sync.Mutex
	databases map[string]struct{}
}

func NewDatabaseProvisioner() *DatabaseProvisioner {
	return &DatabaseProvisioner{
		databases: make(map[string]struct{}),
	}
}

func (m *DatabaseProvisioner) DatabaseExists(
	ctx context.Context,
	config application.DatabaseConfig,
) (bool, error) {

	if err := ctx.Err(); err != nil {
		return false, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	key := config.Host + ":" + config.Port + "/" + config.Name

	_, exists := m.databases[key]

	log.Printf("[MOCK] Database exists: %t", exists)

	return exists, nil
}

func (m *DatabaseProvisioner) CreateDatabase(
	ctx context.Context,
	config application.DatabaseConfig,
) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	key := config.Host + ":" + config.Port + "/" + config.Name

	if _, exists := m.databases[key]; exists {
		log.Printf("[MOCK] Database already exists: %s", config.Name)
		return nil
	}

	m.databases[key] = struct{}{}

	log.Printf("[MOCK] Database would be created: %s", config.Name)

	return nil
}
