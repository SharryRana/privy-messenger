package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/privatemessenger/backend/internal/config"
	"github.com/redis/go-redis/v9"
)

type dependencies struct {
	db    *pgxpool.Pool
	redis *redis.Client
}

func initDependencies(cfg *config.Config, logger *slog.Logger) (*dependencies, error) {
	db, err := connectPostgres(cfg, logger)
	if err != nil {
		return nil, err
	}

	rdb, err := connectRedis(cfg, logger)
	if err != nil {
		db.Close()
		return nil, err
	}

	return &dependencies{db: db, redis: rdb}, nil
}

func connectPostgres(cfg *config.Config, logger *slog.Logger) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.Database.URL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}

	poolCfg.MaxConns = cfg.Database.MaxConns
	poolCfg.MinConns = cfg.Database.MinConns

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Database.ConnectTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create db pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	logger.Info("connected to PostgreSQL",
		"max_conns", cfg.Database.MaxConns,
		"min_conns", cfg.Database.MinConns,
	)
	return pool, nil
}

func connectRedis(cfg *config.Config, logger *slog.Logger) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	logger.Info("connected to Redis", "addr", cfg.Redis.Addr)
	return rdb, nil
}

func closeDependencies(d *dependencies, logger *slog.Logger) {
	if d.redis != nil {
		if err := d.redis.Close(); err != nil {
			logger.Error("redis close error", "error", err)
		}
	}
	if d.db != nil {
		d.db.Close()
	}
}
