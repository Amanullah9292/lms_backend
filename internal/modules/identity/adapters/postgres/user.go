package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
)

var _ application.UserRepository = (*Store)(nil)

// Create inserts a new user and its profile attributes into the merged users table.
func (s *Store) Create(ctx context.Context, user domain.User) error {
	email := strings.ToLower(strings.TrimSpace(user.Email))
	status := string(user.Status)
	if status == "" {
		status = string(domain.UserActive)
	}

	var id any
	if strings.TrimSpace(string(user.ID)) != "" {
		id = string(user.ID)
	} else {
		id = uuid.NewString()
	}

	_, err := s.pool.Exec(ctx, `
		INSERT INTO users (
			id, email, password_hash, status,
			full_name, father_name, cnic, birth_date, gender, phone, address
		)
		VALUES (
			$1, $2, $3, $4,
			$5, NULLIF($6, ''), NULLIF($7, ''), $8, NULLIF($9, ''), NULLIF($10, ''), NULLIF($11, '')
		)
	`,
		id,
		email,
		user.PasswordHash,
		status,
		strings.TrimSpace(user.FullName),
		strings.TrimSpace(user.FatherName),
		strings.TrimSpace(user.CNIC),
		user.DateOfBirth,
		strings.TrimSpace(user.Gender),
		strings.TrimSpace(user.Phone),
		strings.TrimSpace(user.Address),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrEmailTaken
		}
		return err
	}
	return nil
}

// GetByEmail fetches a user by normalized email.
func (s *Store) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	norm := strings.ToLower(strings.TrimSpace(email))

	var (
		u          domain.User
		idStr      string
		statusStr  string
		fatherName sql.NullString
		cnic       sql.NullString
		birthDate  sql.NullTime
		gender     sql.NullString
		phone      sql.NullString
		address    sql.NullString
	)

	err := s.pool.QueryRow(ctx, `
		SELECT
			id::text, email, password_hash, status,
			full_name, father_name, cnic, birth_date, gender, phone, address
		FROM users
		WHERE email = $1
	`, norm).Scan(
		&idStr, &u.Email, &u.PasswordHash, &statusStr,
		&u.FullName, &fatherName, &cnic, &birthDate, &gender, &phone, &address,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, err
	}

	u.ID = domain.UserID(idStr)
	u.Status = domain.UserStatus(statusStr)
	u.FatherName = fatherName.String
	u.CNIC = cnic.String
	if birthDate.Valid {
		d := birthDate.Time.UTC()
		u.DateOfBirth = &d
	}
	u.Gender = gender.String
	u.Phone = phone.String
	u.Address = address.String

	return u, nil
}

// GetByID fetches a user by ID from the merged users table.
func (s *Store) GetByID(ctx context.Context, id domain.UserID) (domain.User, error) {
	var (
		u          domain.User
		idStr      string
		statusStr  string
		fatherName sql.NullString
		cnic       sql.NullString
		birthDate  sql.NullTime
		gender     sql.NullString
		phone      sql.NullString
		address    sql.NullString
	)

	err := s.pool.QueryRow(ctx, `
		SELECT
			id::text, email, password_hash, status,
			full_name, father_name, cnic, birth_date, gender, phone, address
		FROM users
		WHERE id = $1
	`, string(id)).Scan(
		&idStr, &u.Email, &u.PasswordHash, &statusStr,
		&u.FullName, &fatherName, &cnic, &birthDate, &gender, &phone, &address,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, err
	}

	u.ID = domain.UserID(idStr)
	u.Status = domain.UserStatus(statusStr)
	u.FatherName = fatherName.String
	u.CNIC = cnic.String
	if birthDate.Valid {
		d := birthDate.Time.UTC()
		u.DateOfBirth = &d
	}
	u.Gender = gender.String
	u.Phone = phone.String
	u.Address = address.String

	return u, nil
}

// UpdateProfile updates users directly if the user has no role assignments,
// or queues a request in profile_update_requests if they hold a role.
func (s *Store) UpdateProfile(
	ctx context.Context,
	id domain.UserID,
	patch domain.ProfileUpdate,
	at time.Time,
) (domain.User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.User{}, err
	}
	defer tx.Rollback(ctx)

	current, err := s.GetByID(ctx, id)
	if err != nil {
		return domain.User{}, err
	}

	var hasRole bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM role_assignments WHERE user_id = $1)
	`, string(id)).Scan(&hasRole); err != nil {
		return domain.User{}, err
	}

	if hasRole {
		_, err = tx.Exec(ctx, `
			INSERT INTO profile_update_requests (
				user_id, full_name, father_name, cnic, birth_date, gender, phone, address, requested_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`,
			string(id),
			patch.FullName,
			patch.FatherName,
			patch.CNIC,
			patch.DateOfBirth,
			patch.Gender,
			patch.Phone,
			patch.Address,
			at.UTC(),
		)
		if err != nil {
			return domain.User{}, err
		}

		if err := tx.Commit(ctx); err != nil {
			return domain.User{}, err
		}
		return current, nil
	}

	next := current
	if patch.FullName != nil {
		next.FullName = strings.TrimSpace(*patch.FullName)
	}
	if patch.FatherName != nil {
		next.FatherName = strings.TrimSpace(*patch.FatherName)
	}
	if patch.CNIC != nil {
		next.CNIC = strings.TrimSpace(*patch.CNIC)
	}
	if patch.DateOfBirth != nil {
		d := patch.DateOfBirth.UTC()
		next.DateOfBirth = &d
	}
	if patch.Gender != nil {
		next.Gender = strings.TrimSpace(*patch.Gender)
	}
	if patch.Phone != nil {
		next.Phone = strings.TrimSpace(*patch.Phone)
	}
	if patch.Address != nil {
		next.Address = strings.TrimSpace(*patch.Address)
	}

	_, err = tx.Exec(ctx, `
		UPDATE users
		SET
			full_name   = $2,
			father_name = NULLIF($3, ''),
			cnic        = NULLIF($4, ''),
			birth_date  = $5,
			gender      = NULLIF($6, ''),
			phone       = NULLIF($7, ''),
			address     = NULLIF($8, '')
		WHERE id = $1
	`,
		string(id),
		next.FullName,
		next.FatherName,
		next.CNIC,
		next.DateOfBirth,
		next.Gender,
		next.Phone,
		next.Address,
	)
	if err != nil {
		return domain.User{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.User{}, err
	}
	return next, nil
}

// DeleteUser removes a user row by ID.
func (s *Store) DeleteUser(ctx context.Context, id domain.UserID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, string(id))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}
