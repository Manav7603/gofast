package main

// Item is a sample model for CRUD. Replace with your own model and DB usage.
// UserID is set when auth is enabled so items are scoped per user.
type Item struct {
	ID     string `json:"id" bson:"id"`
	Title  string `json:"title" bson:"title"`
	UserID string `json:"user_id,omitempty" bson:"user_id,omitempty"`
}

// Store abstracts item persistence (in-memory or database).
// userID is the current user from auth; use "" when no auth (list all, no ownership check).
type Store interface {
	ListItems(userID string) ([]Item, error)
	GetItem(id, userID string) (Item, error)
	CreateItem(item Item) error
	UpdateItem(id string, item Item) error
	DeleteItem(id, userID string) error
}

// store is the global store used by CRUD handlers.
var store Store
