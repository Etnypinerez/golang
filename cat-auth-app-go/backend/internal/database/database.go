// Package database abre la conexión SQLite (Go puro) y crea las tablas iniciales.
package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

const createUsersTableSQL = `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	first_name TEXT NOT NULL,
	last_name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	hashed_password TEXT NOT NULL,
	is_active INTEGER NOT NULL DEFAULT 1,
	created_at DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
`

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("error abriendo SQLite: %w", err)
	}
	// SQLite trabaja mejor con una sola conexión de escritura para evitar bloqueos.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("error conectando a SQLite: %w", err)
	}

	if _, err := db.Exec(createUsersTableSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("error inicializando tablas: %w", err)
	}

	return db, nil
}
