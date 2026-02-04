package main

// Item is a sample model for CRUD. Replace with your own model and DB usage.
type Item struct {
	ID    string `json:"id" bson:"id"`
	Title string `json:"title" bson:"title"`
}

// Store abstracts item persistence (in-memory or database).
type Store interface {
	ListItems() ([]Item, error)
	GetItem(id string) (Item, error)
	CreateItem(item Item) error
	UpdateItem(id string, item Item) error
	DeleteItem(id string) error
}

// store is the global store used by CRUD handlers.
var store Store
