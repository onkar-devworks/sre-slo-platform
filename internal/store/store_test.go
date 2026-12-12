package store

import (
	"errors"
	"sync"
	"testing"
)

func TestPutGetList(t *testing.T) {
	s := New(DefaultSeed()...)
	if got := s.Len(); got != 4 {
		t.Fatalf("Len = %d, want 4", got)
	}
	if err := s.Put(Product{ID: "sku-000", Name: "Cable", PriceCents: 999, Stock: 3}); err != nil {
		t.Fatal(err)
	}
	p, err := s.Get("sku-000")
	if err != nil || p.Name != "Cable" {
		t.Fatalf("Get = %+v, %v", p, err)
	}
	if first := s.List()[0].ID; first != "sku-000" {
		t.Fatalf("List not sorted, first = %s", first)
	}
}

func TestErrors(t *testing.T) {
	s := New()
	if _, err := s.Get("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	for _, p := range []Product{
		{ID: "", Name: "x"},
		{ID: "a", Name: ""},
		{ID: "a", Name: "x", PriceCents: -1},
		{ID: "a", Name: "x", Stock: -1},
	} {
		if err := s.Put(p); !errors.Is(err, ErrInvalid) {
			t.Errorf("Put(%+v) = %v, want ErrInvalid", p, err)
		}
	}
}

func TestConcurrentAccess(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _ = s.Put(Product{ID: "a", Name: "x"}) }()
		go func() { defer wg.Done(); _ = s.List() }()
	}
	wg.Wait()
}
