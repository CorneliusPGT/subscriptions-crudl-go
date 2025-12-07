package storage

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	Pool *pgxpool.Pool
}

func New(ctx context.Context) (*Storage, error) {
	dsn := os.Getenv("DB_DSN")
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения pgx к БД: %w", err)
	}
	err = pool.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось пингануть БД: %w", err)
	}
	fmt.Println("Успешное подключениек бд с помощью pgx")
	return &Storage{Pool: pool}, nil

}

func (s *Storage) Close() {
	if s.Pool != nil {
		s.Pool.Close()
	}
}
