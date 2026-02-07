package main

import (
	"database/sql"
	"errors"
	"strings"
)

const mysqlCreateTable = `CREATE TABLE IF NOT EXISTS items (
	id VARCHAR(255) PRIMARY KEY,
	title TEXT NOT NULL,
	user_id VARCHAR(255) NOT NULL DEFAULT ''
);`

type mysqlStore struct {
	db *sql.DB
}

// NewMySQLStore returns a Store that persists items in MySQL.
func NewMySQLStore(db *sql.DB) (Store, error) {
	if _, err := db.Exec(mysqlCreateTable); err != nil {
		return nil, err
	}
	_, err := db.Exec("ALTER TABLE items ADD COLUMN user_id VARCHAR(255) NOT NULL DEFAULT ''")
	if err != nil && !strings.Contains(err.Error(), "Duplicate column") {
		return nil, err
	}
	return &mysqlStore{db: db}, nil
}

func (m *mysqlStore) ListItems(userID string) ([]Item, error) {
	var rows *sql.Rows
	var err error
	if userID != "" {
		rows, err = m.db.Query("SELECT id, title, user_id FROM items WHERE user_id = ? ORDER BY id", userID)
	} else {
		rows, err = m.db.Query("SELECT id, title, user_id FROM items ORDER BY id")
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

func (m *mysqlStore) GetItem(id, userID string) (Item, error) {
	var item Item
	var err error
	if userID != "" {
		err = m.db.QueryRow("SELECT id, title, user_id FROM items WHERE id = ? AND user_id = ?", id, userID).Scan(&item.ID, &item.Title, &item.UserID)
	} else {
		err = m.db.QueryRow("SELECT id, title, user_id FROM items WHERE id = ?", id).Scan(&item.ID, &item.Title, &item.UserID)
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Item{}, ErrNotFound
		}
		return Item{}, err
	}
	return item, nil
}

func (m *mysqlStore) CreateItem(item Item) error {
	_, err := m.db.Exec("INSERT INTO items (id, title, user_id) VALUES (?, ?, ?)", item.ID, item.Title, item.UserID)
	return err
}

func (m *mysqlStore) UpdateItem(id string, item Item) error {
	var res sql.Result
	var err error
	if item.UserID != "" {
		res, err = m.db.Exec("UPDATE items SET title = ? WHERE id = ? AND user_id = ?", item.Title, id, item.UserID)
	} else {
		res, err = m.db.Exec("UPDATE items SET title = ? WHERE id = ?", item.Title, id)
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

func (m *mysqlStore) DeleteItem(id, userID string) error {
	var res sql.Result
	var err error
	if userID != "" {
		res, err = m.db.Exec("DELETE FROM items WHERE id = ? AND user_id = ?", id, userID)
	} else {
		res, err = m.db.Exec("DELETE FROM items WHERE id = ?", id)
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
