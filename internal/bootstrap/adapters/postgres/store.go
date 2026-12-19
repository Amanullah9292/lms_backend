package postgres

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/mac/fuuast_lms/internal/bootstrap/application"
)

const (
	defaultMigrationsDir = "db/migrations"
	superAdminBcryptCost = 12
)

func connString(cfg application.DatabaseConfig, dbName string) string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.Username, cfg.Password),
		Host:   fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Path:   "/" + dbName,
	}
	q := u.Query()
	if cfg.SSLMode != "" {
		q.Set("sslmode", cfg.SSLMode)
	} else {
		q.Set("sslmode", "disable")
	}
	u.RawQuery = q.Encode()
	return u.String()
}

type Provisioner struct{}

func NewProvisioner() *Provisioner { return &Provisioner{} }

func (p *Provisioner) DatabaseExists(ctx context.Context, cfg application.DatabaseConfig) (bool, error) {
	pool, err := pgxpool.New(ctx, connString(cfg, cfg.MaintenanceDatabase))
	if err != nil {
		return false, err
	}
	defer pool.Close()

	var exists bool
	err = pool.QueryRow(
		ctx,
		`SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`,
		cfg.Name,
	).Scan(&exists)
	return exists, err
}

func (p *Provisioner) CreateDatabase(ctx context.Context, cfg application.DatabaseConfig) error {
	pool, err := pgxpool.New(ctx, connString(cfg, cfg.MaintenanceDatabase))
	if err != nil {
		return err
	}
	defer pool.Close()

	// Database name is already validated by domain.ValidateDatabaseName before this call.
	_, err = pool.Exec(ctx, fmt.Sprintf(`CREATE DATABASE %q`, cfg.Name))
	return err
}

type StoreFactory struct {
	migrationsDir string
}

func NewStoreFactory(migrationsDir ...string) *StoreFactory {
	dir := defaultMigrationsDir
	if len(migrationsDir) > 0 && strings.TrimSpace(migrationsDir[0]) != "" {
		dir = strings.TrimSpace(migrationsDir[0])
	}
	return &StoreFactory{migrationsDir: dir}
}

func (f *StoreFactory) Open(ctx context.Context, cfg application.DatabaseConfig) (application.BootstrapStore, error) {
	pool, err := pgxpool.New(ctx, connString(cfg, cfg.Name))
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{
		pool:          pool,
		migrationsDir: f.migrationsDir,
	}, nil
}

type Store struct {
	pool          *pgxpool.Pool
	migrationsDir string
}

func (s *Store) Close() error {
	s.pool.Close()
	return nil
}

func (s *Store) EnsureSchema(ctx context.Context) error {
	entries, err := os.ReadDir(s.migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations directory %q: %w", s.migrationsDir, err)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename   text        PRIMARY KEY,
			applied_at timestamptz NOT NULL DEFAULT now()
		)
	`)
	if err != nil {
		return err
	}

	for _, name := range files {
		var already bool
		if err := tx.QueryRow(
			ctx,
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE filename = $1)`,
			name,
		).Scan(&already); err != nil {
			return err
		}
		if already {
			continue
		}

		sqlBytes, err := os.ReadFile(filepath.Join(s.migrationsDir, name))
		if err != nil {
			return fmt.Errorf("read migration file %s: %w", name, err)
		}

		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}

		if _, err := tx.Exec(
			ctx,
			`INSERT INTO schema_migrations (filename) VALUES ($1)`,
			name,
		); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *Store) InspectInstallation(ctx context.Context) (bool, error) {
	var hasTables bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = 'university'
		)
	`).Scan(&hasTables)
	if err != nil || !hasTables {
		return false, err
	}

	var count int
	err = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM university`).Scan(&count)
	return count > 0, err
}

func (s *Store) Initialize(ctx context.Context, inst application.InitialInstallation) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO university (singleton, name)
		VALUES (true, $1)
	`, inst.UniversityName)
	if err != nil {
		return fmt.Errorf("insert university: %w", err)
	}

	email := strings.ToLower(strings.TrimSpace(inst.SuperAdminEmail))
	if email == "" {
		return fmt.Errorf("super admin email is required")
	}

	// Auto-generate a UUID for the Super Admin user ID (never derived from email).
	userID := uuid.New()

	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, status, full_name)
		VALUES ($1, $2, $3, 'active', 'Super Admin')
	`, userID, email, inst.SuperAdminPasswordHash)
	if err != nil {
		return fmt.Errorf("insert super admin user: %w", err)
	}

	assignmentID := uuid.New()
	_, err = tx.Exec(ctx, `
		INSERT INTO role_assignments (id, user_id, role_id, scope_kind, campus_code, assigned_by)
		VALUES ($1, $2, 'super_admin', 'university', NULL, NULL)
	`, assignmentID, userID)
	if err != nil {
		return fmt.Errorf("insert super_admin role: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO role_assignment_log (action, assignment_id, user_id, role_id, scope_kind, campus_code, actor_id, actor_label)
		VALUES ('assign', $1, $2, 'super_admin', 'university', NULL, NULL, 'bootstrap')
	`, assignmentID, userID)
	if err != nil {
		return fmt.Errorf("insert role_assignment_log: %w", err)
	}

	return tx.Commit(ctx)
}

func (s *Store) ApplyUpdates(ctx context.Context, updates application.BootstrapUpdates) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if updates.UniversityName != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE university SET name = $1, updated_at = now() WHERE singleton = true
		`, *updates.UniversityName); err != nil {
			return err
		}
	}

	if updates.SuperAdminEmail != nil {
		email := strings.ToLower(strings.TrimSpace(*updates.SuperAdminEmail))
		if _, err := tx.Exec(ctx, `
			UPDATE users SET email = $1
			WHERE id IN (
				SELECT user_id FROM role_assignments WHERE role_id = 'super_admin' AND scope_kind = 'university'
			)
		`, email); err != nil {
			return err
		}
	}

	if updates.SuperAdminPasswordHash != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE users SET password_hash = $1
			WHERE id IN (
				SELECT user_id FROM role_assignments WHERE role_id = 'super_admin' AND scope_kind = 'university'
			)
		`, *updates.SuperAdminPasswordHash); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

type BcryptHasher struct {
	cost int
}

func NewBcryptHasher() *BcryptHasher {
	return &BcryptHasher{cost: superAdminBcryptCost}
}

func (h *BcryptHasher) HashPassword(_ context.Context, password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
