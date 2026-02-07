package main

import (
	"database/sql"
	"errors"
)

const postgresCreateTable = `CREATE TABLE IF NOT EXISTS items (
	id VARCHAR(255) PRIMARY KEY,
	title TEXT NOT NULL,
	user_id VARCHAR(255) NOT NULL DEFAULT ''
);`

// Ensure items has user_id (for tables created before user-scoped CRUD was added).
const postgresAlterAddUserID = `ALTER TABLE items ADD COLUMN IF NOT EXISTS user_id VARCHAR(255) NOT NULL DEFAULT '';`

type postgresStore struct {
	db *sql.DB
}

// NewPostgresStore returns a Store that persists items in PostgreSQL.
func NewPostgresStore(db *sql.DB) (Store, error) {
	if _, err := db.Exec(postgresCreateTable); err != nil {
		return nil, err
	}
	if _, err := db.Exec(postgresAlterAddUserID); err != nil {
		return nil, err
	}
	return &postgresStore{db: db}, nil
}

func (p *postgresStore) ListItems(userID string) ([]Item, error) {
	var rows *sql.Rows
	var err error
	if userID != "" {
		rows, err = p.db.Query("SELECT id, title, user_id FROM items WHERE user_id = $1 ORDER BY id", userID)
	} else {
		rows, err = p.db.Query("SELECT id, title, user_id FROM items ORDER BY id")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Item
	for rows.Next() {
		var item Item
		if err := rows.Scan(&item.ID, &item.Title, &item.UserID); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (p *postgresStore) GetItem(id, userID string) (Item, error) {
	var item Item
	var err error
	if userID != "" {
		err = p.db.QueryRow("SELECT id, title, user_id FROM items WHERE id = $1 AND user_id = $2", id, userID).Scan(&item.ID, &item.Title, &item.UserID)
	} else {
		err = p.db.QueryRow("SELECT id, title, user_id FROM items WHERE id = $1", id).Scan(&item.ID, &item.Title, &item.UserID)
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Item{}, ErrNotFound
		}
		return Item{}, err
	}
	return item, nil
}

func (p *postgresStore) CreateItem(item Item) error {
	_, err := p.db.Exec("INSERT INTO items (id, title, user_id) VALUES ($1, $2, $3)", item.ID, item.Title, item.UserID)
	return err
}

func (p *postgresStore) UpdateItem(id string, item Item) error {
	var res sql.Result
	var err error
	if item.UserID != "" {
		res, err = p.db.Exec("UPDATE items SET title = $1 WHERE id = $2 AND user_id = $3", item.Title, id, item.UserID)
	} else {
		res, err = p.db.Exec("UPDATE items SET title = $1 WHERE id = $2", item.Title, id)
	}
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *postgresStore) DeleteItem(id, userID string) error {
	var res sql.Result
	var err error
	if userID != "" {
		res, err = p.db.Exec("DELETE FROM items WHERE id = $1 AND user_id = $2", id, userID)
	} else {
		res, err = p.db.Exec("DELETE FROM items WHERE id = $1", id)
	}
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
