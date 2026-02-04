package main

import (
	"database/sql"
	"errors"
)

const postgresCreateTable = `CREATE TABLE IF NOT EXISTS items (
	id VARCHAR(255) PRIMARY KEY,
	title TEXT NOT NULL
);`

type postgresStore struct {
	db *sql.DB
}

// NewPostgresStore returns a Store that persists items in PostgreSQL.
func NewPostgresStore(db *sql.DB) (Store, error) {
	if _, err := db.Exec(postgresCreateTable); err != nil {
		return nil, err
	}
	return &postgresStore{db: db}, nil
}

func (p *postgresStore) ListItems() ([]Item, error) {
	rows, err := p.db.Query("SELECT id, title FROM items ORDER BY id")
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

func (p *postgresStore) GetItem(id string) (Item, error) {
	var item Item
	err := p.db.QueryRow("SELECT id, title FROM items WHERE id = $1", id).Scan(&item.ID, &item.Title)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Item{}, ErrNotFound
		}
		return Item{}, err
	}
	return item, nil
}

func (p *postgresStore) CreateItem(item Item) error {
	_, err := p.db.Exec("INSERT INTO items (id, title) VALUES ($1, $2)", item.ID, item.Title)
	return err
}

func (p *postgresStore) UpdateItem(id string, item Item) error {
	res, err := p.db.Exec("UPDATE items SET title = $1 WHERE id = $2", item.Title, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *postgresStore) DeleteItem(id string) error {
	res, err := p.db.Exec("DELETE FROM items WHERE id = $1", id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
