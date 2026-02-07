package main

import (
	"database/sql"
	"errors"
)

const postgresCreateUsersTable = `CREATE TABLE IF NOT EXISTS users (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
	email TEXT UNIQUE NOT NULL,
	name TEXT NOT NULL,
	google_id TEXT UNIQUE,
	created_at TIMESTAMPTZ DEFAULT NOW(),
	updated_at TIMESTAMPTZ DEFAULT NOW()
);`

func initUsers() error {
	_, err := DB.Exec(postgresCreateUsersTable)
	return err
}

// EnsureUser finds a user by email or google_id, or creates one. Returns user ID.
func EnsureUser(email, name, googleID string) (string, error) {
	if email == "" {
		return "", errors.New("email required")
	}
	var id string
	if googleID != "" {
		err := DB.QueryRow("SELECT id::text FROM users WHERE google_id = $1", googleID).Scan(&id)
		if err == nil {
			_, _ = DB.Exec("UPDATE users SET name = $1, updated_at = NOW() WHERE id::text = $2", name, id)
			return id, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
	}
	err := DB.QueryRow("SELECT id::text FROM users WHERE email = $1", email).Scan(&id)
	if err == nil {
		if googleID != "" {
			_, _ = DB.Exec("UPDATE users SET google_id = $1, name = $2, updated_at = NOW() WHERE id::text = $3", googleID, name, id)
		}
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	err = DB.QueryRow("INSERT INTO users (email, name, google_id) VALUES ($1, $2, $3) RETURNING id::text", email, name, nullString(googleID)).Scan(&id)
	return id, err
}

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
