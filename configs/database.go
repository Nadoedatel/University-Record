package configs

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

func ConnectDB() (*sql.DB, error) {
	connStr := "postgres://postgres:postgres@localhost:5432/university-db?sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {

		panic(fmt.Sprintf("Не удалось подключиться: %s", err))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("db.Ping: %w", err)
	}

	fmt.Println("✅ Database connected successfully")
	return db, nil
}
