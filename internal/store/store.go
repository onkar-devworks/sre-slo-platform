// Package store provides a small, concurrency-safe in-memory product catalog.
package store

import (
	"errors"
	"sort"
	"sync"
)

// ErrNotFound is returned when a product does not exist.
var ErrNotFound = errors.New("product not found")

// ErrInvalid is returned when a product fails validation.
var ErrInvalid = errors.New("invalid product")

// Product is a catalog item.
type Product struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	PriceCents int64   `json:"price_cents"`
	Stock      int     `json:"stock"`
	Rating     float64 `json:"rating,omitempty"`
}

// Validate checks basic invariants.
func (p Product) Validate() error {
	if p.ID == "" || p.Name == "" || p.PriceCents < 0 || p.Stock < 0 {
		return ErrInvalid
	}
	return nil
}

// Store is an in-memory product store.
type Store struct {
	mu       sync.RWMutex
	products map[string]Product
}

// New returns a store seeded with the given products.
func New(seed ...Product) *Store {
	s := &Store{products: make(map[string]Product, len(seed))}
	for _, p := range seed {
		s.products[p.ID] = p
	}
	return s
}

// List returns all products sorted by ID.
func (s *Store) List() []Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Product, 0, len(s.products))
	for _, p := range s.products {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Get returns a product by ID.
func (s *Store) Get(id string) (Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.products[id]
	if !ok {
		return Product{}, ErrNotFound
	}
	return p, nil
}

// Put creates or replaces a product.
func (s *Store) Put(p Product) error {
	if err := p.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.products[p.ID] = p
	return nil
}

// Len returns the number of products.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.products)
}

// DefaultSeed is demo data loaded on startup.
func DefaultSeed() []Product {
	return []Product{
		{ID: "sku-001", Name: "Mechanical keyboard", PriceCents: 8999, Stock: 42, Rating: 4.6},
		{ID: "sku-002", Name: "USB-C dock", PriceCents: 12999, Stock: 17, Rating: 4.3},
		{ID: "sku-003", Name: "27in monitor", PriceCents: 27999, Stock: 8, Rating: 4.7},
		{ID: "sku-004", Name: "Noise-cancelling headset", PriceCents: 19999, Stock: 25, Rating: 4.5},
	}
}
