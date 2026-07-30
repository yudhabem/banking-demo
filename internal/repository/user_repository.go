package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yudhabem/banking-demo/internal/model"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

// FindAll returns all users.
func (r *UserRepository) FindAll() ([]model.User, error) {

	rows, err := r.db.Query(
		context.Background(),
		`
		SELECT
			id,
			name,
			username,
			email,
			role,
			status,
			created_at
		FROM users
		ORDER BY created_at
		`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User

	for rows.Next() {

		var user model.User

		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Username,
			&user.Email,
			&user.Role,
			&user.Status,
			&user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// FindByID returns a user by ID.
func (r *UserRepository) FindByID(id string) (*model.User, error) {

	var user model.User

	err := r.db.QueryRow(
		context.Background(),
		`
		SELECT
			id,
			name,
			username,
			email,
			password,
			role,
			status,
			created_at
		FROM users
		WHERE id = $1
		`,
		id,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.Role,
		&user.Status,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// FindByUsername returns a user by username.
func (r *UserRepository) FindByUsername(username string) (*model.User, error) {

	var user model.User

	err := r.db.QueryRow(
		context.Background(),
		`
		SELECT
			id,
			name,
			username,
			email,
			password,
			role,
			status,
			created_at
		FROM users
		WHERE username = $1
		`,
		username,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.Role,
		&user.Status,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// ExistsByUsername checks whether username already exists.
func (r *UserRepository) ExistsByUsername(username string) (bool, error) {

	var exists bool

	err := r.db.QueryRow(
		context.Background(),
		`
		SELECT EXISTS(
			SELECT 1
			FROM users
			WHERE username = $1
		)
		`,
		username,
	).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

// ExistsByEmail checks whether email already exists.
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {

	var exists bool

	err := r.db.QueryRow(
		context.Background(),
		`
		SELECT EXISTS(
			SELECT 1
			FROM users
			WHERE email = $1
		)
		`,
		email,
	).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

// Create inserts a new user.
func (r *UserRepository) Create(user *model.User) error {

	return r.CreateTx(r.db, user)
}

// CreateTx inserts a user using transaction.
func (r *UserRepository) CreateTx(
	db interface {
		QueryRow(context.Context, string, ...any) pgx.Row
	},
	user *model.User,
) error {

	err := db.QueryRow(
		context.Background(),
		`
		INSERT INTO users
		(
			name,
			username,
			email,
			password,
			role,
			status
		)
		VALUES
		(
			$1,
			$2,
			$3,
			$4,
			$5,
			$6
		)
		RETURNING
			id,
			created_at
		`,
		user.Name,
		user.Username,
		user.Email,
		user.Password,
		user.Role,
		user.Status,
	).Scan(
		&user.ID,
		&user.CreatedAt,
	)

	return err
}
