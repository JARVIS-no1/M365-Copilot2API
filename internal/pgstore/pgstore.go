package pgstore

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

const defaultTable = "m365_copilot2api_kv"

var (
	dbOnce sync.Once
	db     *sql.DB
	dbErr  error
)

func Enabled() bool { return strings.TrimSpace(os.Getenv("PGSTORE_DSN")) != "" }

func key(path string) string {
	if path == "" {
		return "default"
	}
	return filepath.ToSlash(path)
}

func tableName() string {
	name := strings.TrimSpace(os.Getenv("PGSTORE_TABLE"))
	if name == "" {
		return defaultTable
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			log.Printf("[pgstore] invalid PGSTORE_TABLE %q, using %s", name, defaultTable)
			return defaultTable
		}
	}
	return name
}

func open() (*sql.DB, error) {
	dbOnce.Do(func() {
		dsn := strings.TrimSpace(os.Getenv("PGSTORE_DSN"))
		if dsn == "" {
			dbErr = errors.New("PGSTORE_DSN is not set")
			return
		}
		db, dbErr = sql.Open("postgres", dsn)
		if dbErr != nil {
			return
		}
		db.SetMaxOpenConns(5)
		db.SetMaxIdleConns(2)
		db.SetConnMaxLifetime(30 * time.Minute)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if dbErr = db.PingContext(ctx); dbErr != nil {
			return
		}
		_, dbErr = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS `+tableName()+` (
namespace TEXT NOT NULL,
key TEXT NOT NULL,
value BYTEA NOT NULL,
updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
PRIMARY KEY (namespace, key)
)`)
	})
	return db, dbErr
}

func Read(namespace, path string) ([]byte, bool, error) {
	if !Enabled() {
		return nil, false, os.ErrNotExist
	}
	c, err := open()
	if err != nil {
		return nil, false, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var b []byte
	err = c.QueryRowContext(ctx, `SELECT value FROM `+tableName()+` WHERE namespace=$1 AND key=$2`, namespace, key(path)).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return b, true, nil
}

func Write(namespace, path string, b []byte) error {
	if !Enabled() {
		return os.ErrInvalid
	}
	c, err := open()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err = c.ExecContext(ctx, `INSERT INTO `+tableName()+` (namespace, key, value, updated_at) VALUES ($1,$2,$3,now()) ON CONFLICT (namespace, key) DO UPDATE SET value=EXCLUDED.value, updated_at=now()`, namespace, key(path), b)
	return err
}

func Append(namespace, path string, b []byte) error {
	if !Enabled() {
		return os.ErrInvalid
	}
	c, err := open()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err = c.ExecContext(ctx, `INSERT INTO `+tableName()+` (namespace, key, value, updated_at) VALUES ($1,$2,$3,now()) ON CONFLICT (namespace, key) DO UPDATE SET value=`+tableName()+`.value || EXCLUDED.value, updated_at=now()`, namespace, key(path), b)
	return err
}
