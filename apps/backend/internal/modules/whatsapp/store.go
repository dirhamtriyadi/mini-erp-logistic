package whatsapp

import (
	"context"
	"database/sql"
	"errors"
	_ "github.com/jackc/pgx/v5/stdlib"
	"go.mau.fi/whatsmeow/store/sqlstore"
)

func openStore(dsn string) (*sql.DB, *sqlstore.Container, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, nil, err
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	return db, sqlstore.NewWithDB(db, "postgres", nil), nil
}

// Session schema is owned by the pinned Whatsmeow version, upgraded only by cmd/api migrate.
func Migrate(ctx context.Context, dsn string) error {
	db, store, err := openStore(dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err = conn.ExecContext(ctx, "SELECT pg_advisory_lock(417804)"); err != nil {
		return err
	}
	defer conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock(417804)")
	return store.Upgrade(ctx)
}

func acquireOwner(ctx context.Context, db *sql.DB) (*sql.Conn, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	var acquired bool
	err = conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock(417805)").Scan(&acquired)
	if err != nil || !acquired {
		conn.Close()
		return nil, errors.New("WhatsApp session is owned by another API process or the database is unavailable")
	}
	return conn, nil
}
