package main

import (
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

const mysqlCreateUsersTable = `CREATE TABLE IF NOT EXISTS users (
	id VARCHAR(36) PRIMARY KEY,
	email VARCHAR(255) UNIQUE NOT NULL,
	name TEXT NOT NULL,
	google_id VARCHAR(255) UNIQUE,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);`

func initUsers() error {
	_, err := DB.Exec(mysqlCreateUsersTable)
	return err
}

// EnsureUser finds a user by email or google_id, or creates one. Returns user ID.
func EnsureUser(email, name, googleID string) (string, error) {
	if email == "" {
		return "", errors.New("email required")
	}
	var id string
	if googleID != "" {
		err := DB.QueryRow("SELECT id FROM users WHERE google_id = ?", googleID).Scan(&id)
		if err == nil {
			_, _ = DB.Exec("UPDATE users SET name = ? WHERE id = ?", name, id)
			return id, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
	}
	err := DB.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&id)
	if err == nil {
		if googleID != "" {
			_, _ = DB.Exec("UPDATE users SET google_id = ?, name = ? WHERE id = ?", googleID, name, id)
		}
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	id = uuid.New().String()
	_, err = DB.Exec("INSERT INTO users (id, email, name, google_id) VALUES (?, ?, ?, ?)", id, email, name, nullString(googleID))
	return id, err
}

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
