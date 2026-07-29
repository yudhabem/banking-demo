package repository

import (
	"context"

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
