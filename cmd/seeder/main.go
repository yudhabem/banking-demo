package main

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/yudhabem/banking-demo/internal/auth"
	"github.com/yudhabem/banking-demo/internal/config"
	"github.com/yudhabem/banking-demo/internal/database"
)

func main() {

	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()

	// ===========================
	// Admin
	// ===========================
	createUser(ctx, db,
		"Administrator",
		"admin",
		"admin@mail.com",
		"ADMIN",
		1000000000,
	)

	// ===========================
	// Demo Users
	// ===========================
	for i := 1; i <= 100; i++ {

		username := fmt.Sprintf("user%03d", i)
		name := fmt.Sprintf("User %03d", i)
		email := fmt.Sprintf("%s@mail.com", username)

		createUser(
			ctx,
			db,
			name,
			username,
			email,
			"USER",
			1000000,
		)
	}

	fmt.Println("Seeder completed.")
}

func createUser(
	ctx context.Context,
	db DatabaseExecutor,
	name string,
	username string,
	email string,
	role string,
	balance int64,
) {

	password, err := auth.HashPassword("user123")
	if err != nil {
		log.Fatal(err)
	}

	userID := uuid.NewString()

	accountNumber := generateAccountNumber()

	_, err = db.Exec(ctx, `
		INSERT INTO users
		(id,username,password,name,email,role,status)
		VALUES
		($1,$2,$3,$4,$5,$6,'ACTIVE')
	`,
		userID,
		username,
		password,
		name,
		email,
		role,
	)

	if err != nil {
		log.Println(err)
		return
	}

	_, err = db.Exec(ctx, `
		INSERT INTO accounts
		(
			id,
			user_id,
			account_number,
			account_name,
			account_type,
			currency,
			balance,
			status
		)
		VALUES
		(
			$1,$2,$3,$4,
			'SAVING',
			'IDR',
			$5,
			'ACTIVE'
		)
	`,
		uuid.NewString(),
		userID,
		accountNumber,
		name,
		balance,
	)

	if err != nil {
		log.Println(err)
	}
}

func generateAccountNumber() string {
	return fmt.Sprintf("100%09d", uuid.New().ID())
}

type DatabaseExecutor interface {
        Exec(
                ctx context.Context,
                sql string,
                arguments ...any,
        ) (pgconn.CommandTag, error)
}
