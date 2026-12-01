package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/Hello256World/oms/product-service/internal/model"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

type ProductRepository interface {
	Create(ctx context.Context, name string, price float64, stock int) (model.Product, error)
	List(ctx context.Context) ([]model.Product, error)
	GetByID(ctx context.Context, id int) (model.Product, error)
	AdjustStock(ctx context.Context, id, delta int) (model.Product, error)
}

type MemoryRepository struct {
	mu       sync.RWMutex
	products []model.Product
	nextID   int
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		nextID: 1,
	}
}

func (r *MemoryRepository) Create(_ context.Context, name string, price float64, stock int) (model.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p := model.Product{ID: r.nextID, Name: name, Price: price, Stock: stock}
	r.nextID++
	r.products = append(r.products, p)
	return p, nil
}

func (r *MemoryRepository) List(_ context.Context) ([]model.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]model.Product, len(r.products))
	copy(out, r.products)
	return out, nil
}

func (r *MemoryRepository) GetByID(_ context.Context, id int) (model.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, p := range r.products {
		if p.ID == id {
			return p, nil
		}
	}
	return model.Product{}, ErrNotFound
}

func (r *MemoryRepository) AdjustStock(_ context.Context, id, delta int) (model.Product, error) {
	r.mu.Lock() // خواندن و نوشتن باید یک‌جا و تحت یک قفل باشد
	defer r.mu.Unlock()

	for i := range r.products {
		if r.products[i].ID != id {
			continue
		}
		if r.products[i].Stock+delta < 0 {
			return model.Product{}, ErrInsufficientStock
		}
		r.products[i].Stock += delta
		return r.products[i], nil
	}
	return model.Product{}, ErrNotFound
}