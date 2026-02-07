package main

import "sync"

type memoryStore struct {
	mu    sync.RWMutex
	items map[string]Item
}

// NewMemoryStore returns an in-memory Store implementation.
func NewMemoryStore() Store {
	return &memoryStore{items: make(map[string]Item)}
}

func (m *memoryStore) ListItems(userID string) ([]Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]Item, 0, len(m.items))
	for _, v := range m.items {
		if userID != "" && v.UserID != userID {
			continue
		}
		list = append(list, v)
	}
	return list, nil
}

func (m *memoryStore) GetItem(id, userID string) (Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.items[id]
	if !ok {
		return Item{}, ErrNotFound
	}
	if userID != "" && item.UserID != userID {
		return Item{}, ErrNotFound
	}
	return item, nil
}

func (m *memoryStore) CreateItem(item Item) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.ID] = item
	return nil
}

func (m *memoryStore) UpdateItem(id string, item Item) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.items[id]
	if !ok {
		return ErrNotFound
	}
	if item.UserID != "" && existing.UserID != item.UserID {
		return ErrNotFound
	}
	item.ID = id
	m.items[id] = item
	return nil
}

func (m *memoryStore) DeleteItem(id, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok {
		return ErrNotFound
	}
	if userID != "" && item.UserID != userID {
		return ErrNotFound
	}
	delete(m.items, id)
	return nil
}
