package postgres

import (
	"context"
	"crypto/tls"
	"embed"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/LennonKP/catioros/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, dsn string, localOnly bool) (*Store, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, errors.New("DATABASE_URL inválida")
	}
	if err := validateDatabaseHost(config.ConnConfig.Host, config.ConnConfig.TLSConfig, localOnly); err != nil {
		return nil, err
	}
	for _, fallback := range config.ConnConfig.Fallbacks {
		if err := validateDatabaseHost(fallback.Host, fallback.TLSConfig, localOnly); err != nil {
			return nil, err
		}
	}
	config.MaxConns = 4
	config.MinConns = 0
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectar ao PostgreSQL: %w", err)
	}
	return &Store{pool: pool}, nil
}

func validateDatabaseHost(host string, tlsConfig *tls.Config, localOnly bool) error {
	if host == "localhost" || strings.HasPrefix(host, "/") || net.ParseIP(host).IsLoopback() {
		return nil
	}
	if localOnly {
		return errors.New("DEV_LOGIN_EMAIL exige um PostgreSQL local")
	}
	if tlsConfig == nil || tlsConfig.InsecureSkipVerify {
		return errors.New("DATABASE_URL deve usar sslmode=verify-full para um PostgreSQL remoto")
	}
	return nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) Migrate(ctx context.Context) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(51681342)`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY)`); err != nil {
			return err
		}
		entries, err := migrations.ReadDir("migrations")
		if err != nil {
			return err
		}
		for _, entry := range entries {
			var applied bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name=$1)`, entry.Name()).Scan(&applied); err != nil {
				return err
			}
			if applied {
				continue
			}
			script, err := migrations.ReadFile("migrations/" + entry.Name())
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(script), pgx.QueryExecModeSimpleProtocol); err != nil {
				return fmt.Errorf("%s: %w", entry.Name(), err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(name) VALUES($1)`, entry.Name()); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) BootstrapAdmin(ctx context.Context, email string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO members(email,role) VALUES($1,'admin') ON CONFLICT(email) DO NOTHING`, strings.ToLower(strings.TrimSpace(email)))
	return err
}

func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var dbError *pgconn.PgError
	if errors.As(err, &dbError) {
		switch dbError.Code {
		case "23505":
			return domain.ErrConflict
		case "22P02", "23503":
			return domain.ErrInvalid
		}
	}
	return err
}
