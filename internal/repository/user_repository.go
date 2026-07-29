package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yudhabem/banking-demo/internal/model"
)

type UserRepository struct {
	DB *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (r *UserRepository) FindAll() ([]model.User, error) {

	rows, err := r.DB.Query(
		context.Background(),
		`SELECT
			id,
			username,
			fullname,
			email,
			created_at
		FROM users`,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []model.User

	for rows.Next() {

		var u model.User

		err := rows.Scan(
			&u.ID,
			&u.Username,
			&u.Fullname,
			&u.Email,
			&u.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	return users, nil
}
