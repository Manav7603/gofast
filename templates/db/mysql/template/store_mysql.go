package main

import (
	"database/sql"
	"errors"
)

const mysqlCreateTable = `CREATE TABLE IF NOT EXISTS items (
	id VARCHAR(255) PRIMARY KEY,
	title TEXT NOT NULL
);`

type mysqlStore struct {
	db *sql.DB
}

// NewMySQLStore returns a Store that persists items in MySQL.
func NewMySQLStore(db *sql.DB) (Store, error) {
	if _, err := db.Exec(mysqlCreateTable); err != nil {
		return nil, err
	}
	return &mysqlStore{db: db}, nil
}

func (m *mysqlStore) ListItems() ([]Item, error) {
	rows, err := m.db.Query("SELECT id, title FROM items ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Item
	for rows.Next() {
		var item Item
		if err := rows.Scan(&item.ID, &item.Title); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (m *mysqlStore) GetItem(id string) (Item, error) {
	var item Item
	err := m.db.QueryRow("SELECT id, title FROM items WHERE id = ?", id).Scan(&item.ID, &item.Title)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Item{}, ErrNotFound
		}
		return Item{}, err
	}
	return item, nil
}

func (m *mysqlStore) CreateItem(item Item) error {
	_, err := m.db.Exec("INSERT INTO items (id, title) VALUES (?, ?)", item.ID, item.Title)
	return err
}

func (m *mysqlStore) UpdateItem(id string, item Item) error {
	res, err := m.db.Exec("UPDATE items SET title = ? WHERE id = ?", item.Title, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (m *mysqlStore) DeleteItem(id string) error {
	res, err := m.db.Exec("DELETE FROM items WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
